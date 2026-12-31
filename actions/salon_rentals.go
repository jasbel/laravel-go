package actions

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonRentalOrder es la reserva de un alquiler.
type SalonRentalOrder struct {
	Name   string
	Phone  string
	Pickup string
	Due    string
	Lines  []SalonRentalChoice
	Notes  *string
}

// SalonRentalChoice es una pieza elegida. Sin precio, va el del catálogo.
type SalonRentalChoice struct {
	ItemID   int64
	Quantity int64
	Price    *numeric.Decimal
}

// ReserveSalonRental aparta las piezas entre dos fechas, sin comprometer una
// unidad que ya está prometida esos días.
func ReserveSalonRental(ctx context.Context, order SalonRentalOrder) (models.SalonRental, error) {
	var rental models.SalonRental

	name := strings.TrimSpace(order.Name)
	if name == "" {
		return rental, rules.Fail("name", "Escribe el nombre de la clienta.")
	}
	phone := models.NormalizePhone(order.Phone)
	if len(phone) != 8 {
		return rental, rules.Fail("phone", "Escribe un WhatsApp de ocho dígitos, como 70712345.")
	}
	if !models.IsSalonDate(order.Pickup) || order.Pickup < models.SalonToday(ctx) {
		return rental, rules.Fail("pickup_date", "Elige hoy o un día que venga.")
	}
	if !models.IsSalonDate(order.Due) || order.Due < order.Pickup {
		return rental, rules.Fail("due_date", "La devolución no puede ser antes de la entrega.")
	}
	if len(order.Lines) == 0 {
		return rental, rules.Fail("lines", "Elige qué se va a alquilar.")
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		lines := make([]models.SalonRentalLine, 0, len(order.Lines))
		total := numeric.Decimal{}
		wanted := map[int64]int64{}
		for _, choice := range order.Lines {
			item, err := model.Query[models.SalonRentalItem]().WhereEq("id", choice.ItemID).LockForUpdate().First(ctx)
			if db.IsNotFound(err) || (err == nil && !item.Active) {
				return rules.Fail("lines", "Elige algo del catálogo.")
			}
			if err != nil {
				return err
			}
			if choice.Quantity < 1 {
				return rules.Fail("lines", "La cantidad de "+item.Name+" tiene que ser al menos 1.")
			}
			price := item.Price.Mul(numeric.FromInt(choice.Quantity))
			if choice.Price != nil {
				price = *choice.Price
			}
			if price.Sign() < 0 {
				return rules.Fail("lines", "El precio no puede ser negativo.")
			}

			wanted[item.ID] += choice.Quantity
			taken, err := salonRentalTaken(ctx, item.ID, order.Pickup, order.Due)
			if err != nil {
				return err
			}
			if taken+wanted[item.ID] > item.Units {
				return rules.Fail("lines", item.Name+" no está libre en esas fechas.")
			}

			total = total.Add(price)
			lines = append(lines, models.SalonRentalLine{
				ItemID:   &item.ID,
				ItemName: item.Name,
				Quantity: choice.Quantity,
				Price:    models.Bolivianos(price),
			})
		}

		client, err := salonClientFor(ctx, name, phone, models.SalonSourceWalkIn)
		if err != nil {
			return err
		}
		rental = models.SalonRental{
			ClientID:    &client.ID,
			ClientName:  name,
			ClientPhone: phone,
			PickupDate:  order.Pickup,
			DueDate:     order.Due,
			Status:      models.SalonRentalReserved,
			Total:       models.Bolivianos(total),
			Notes:       trimOptional(order.Notes),
			CreatedByID: salonActor(ctx),
		}
		if err := model.Create(ctx, &rental); err != nil {
			return err
		}
		for i := range lines {
			lines[i].RentalID = rental.ID
		}

		return model.InsertMany(ctx, lines)
	})

	return rental, err
}

// salonRentalTaken cuenta las unidades de una pieza comprometidas en algún día
// del rango. Lo entregado y atrasado sigue ocupado hasta hoy.
func salonRentalTaken(ctx context.Context, itemID int64, from, to string) (int64, error) {
	open, err := model.Query[models.SalonRental]().
		WhereIn("status", []string{models.SalonRentalReserved, models.SalonRentalDelivered}).
		WhereLe("pickup_date", to).
		With("lines").
		Get(ctx)
	if err != nil {
		return 0, err
	}

	today := models.SalonToday(ctx)
	var taken int64
	for _, rental := range open {
		end := rental.DueDate
		if rental.Late(today) {
			end = today
		}
		if end < from {
			continue
		}
		for _, line := range rental.Lines {
			if line.ItemID != nil && *line.ItemID == itemID {
				taken += line.Quantity
			}
		}
	}

	return taken, nil
}

// SalonRentalMoney es plata que entra o sale por un alquiler.
type SalonRentalMoney struct {
	Amount numeric.Decimal
	Method string
	Note   *string
}

// PaySalonRental anota un pago del alquiler en la caja de hoy.
func PaySalonRental(ctx context.Context, rental *models.SalonRental, payment SalonRentalMoney) error {
	return withSalonRental(ctx, rental, func(ctx context.Context) error {
		return paySalonRent(ctx, rental, payment)
	})
}

// DeliverSalonRental entrega las piezas. En el mismo paso se puede cobrar el
// alquiler y recibir la garantía.
func DeliverSalonRental(ctx context.Context, rental *models.SalonRental, rent, deposit SalonRentalMoney) error {
	return withSalonRental(ctx, rental, func(ctx context.Context) error {
		if rental.Status != models.SalonRentalReserved {
			return web.Errorf(http.StatusConflict, "El alquiler %s no está reservado.", rental.Code())
		}
		if err := checkSalonRentalOnShelf(ctx, rental.ID); err != nil {
			return err
		}
		if rent.Amount.Sign() != 0 {
			if err := paySalonRent(ctx, rental, rent); err != nil {
				return err
			}
		}

		amount := models.Bolivianos(deposit.Amount)
		if amount.Sign() < 0 {
			return rules.Fail("deposit_amount", "La garantía no puede ser negativa.")
		}
		if amount.Sign() > 0 {
			if !isSalonMethod(deposit.Method) {
				return rules.Fail("deposit_method", "Elige cómo dejó la garantía.")
			}
			if err := recordSalonRentalPayment(ctx, rental.ID, models.SalonRentalDepositIn, amount, deposit); err != nil {
				return err
			}
		}

		return model.Update(ctx, rental, db.Values{
			"status":           models.SalonRentalDelivered,
			"delivered_date":   models.SalonToday(ctx),
			"deposit_received": amount,
		})
	})
}

// checkSalonRentalOnShelf evita entregar una unidad que otra clienta todavía no
// devolvió.
func checkSalonRentalOnShelf(ctx context.Context, rentalID int64) error {
	lines, err := model.Query[models.SalonRentalLine]().WhereEq("rental_id", rentalID).Get(ctx)
	if err != nil {
		return err
	}
	out, err := model.Query[models.SalonRental]().WhereEq("status", models.SalonRentalDelivered).With("lines").Get(ctx)
	if err != nil {
		return err
	}
	gone := map[int64]int64{}
	for _, other := range out {
		for _, line := range other.Lines {
			if line.ItemID != nil {
				gone[*line.ItemID] += line.Quantity
			}
		}
	}

	for _, line := range lines {
		if line.ItemID == nil {
			continue
		}
		item, err := model.Find[models.SalonRentalItem](ctx, *line.ItemID)
		if err != nil {
			return err
		}
		gone[item.ID] += line.Quantity
		if gone[item.ID] > item.Units {
			return rules.Fail("delivery", item.Name+" todavía no volvió de otro alquiler.")
		}
	}

	return nil
}

// SalonRentalReturn es la devolución: cuánto de la garantía se queda el salón y
// cómo devuelve el resto.
type SalonRentalReturn struct {
	Retained numeric.Decimal
	Reason   *string
	Method   string
}

func ReturnSalonRental(ctx context.Context, rental *models.SalonRental, back SalonRentalReturn) error {
	return withSalonRental(ctx, rental, func(ctx context.Context) error {
		if rental.Status != models.SalonRentalDelivered {
			return web.Errorf(http.StatusConflict, "El alquiler %s no está entregado.", rental.Code())
		}
		retained := models.Bolivianos(back.Retained)
		if retained.Sign() < 0 || retained.Cmp(rental.DepositReceived) > 0 {
			return rules.Fail("retained", "Se puede retener de 0 a "+models.Bolivianos(rental.DepositReceived).String()+" Bs.")
		}
		reason := trimOptional(back.Reason)
		if retained.Sign() > 0 && (reason == nil || utf8.RuneCountInString(*reason) < 5) {
			return rules.Fail("reason", "Escribe por qué se retiene.")
		}

		returned := models.Bolivianos(rental.DepositReceived.Sub(retained))
		if returned.Sign() > 0 {
			if !isSalonOutflow(back.Method) {
				return rules.Fail("method", "Elige cómo se le devolvió la garantía.")
			}
			if err := recordSalonRentalPayment(ctx, rental.ID, models.SalonRentalDepositOut, returned, SalonRentalMoney{Method: back.Method}); err != nil {
				return err
			}
		} else if err := staleSalonDay(ctx); err != nil {
			// Sin plata que mover, lo retenido igual cambia el balance del día.
			return err
		}

		return model.Update(ctx, rental, db.Values{
			"status":           models.SalonRentalReturned,
			"returned_date":    models.SalonToday(ctx),
			"deposit_returned": returned,
			"retained_amount":  retained,
			"retained_reason":  reason,
		})
	})
}

// CancelSalonRental libera las piezas de una reserva que no se entregó.
func CancelSalonRental(ctx context.Context, rental *models.SalonRental) error {
	return withSalonRental(ctx, rental, func(ctx context.Context) error {
		if rental.Status != models.SalonRentalReserved {
			return web.Errorf(http.StatusConflict, "Solo se cancela un alquiler que no se entregó.")
		}

		return model.Update(ctx, rental, db.Values{"status": models.SalonRentalCancelled})
	})
}

// RefundSalonRental devuelve plata de un alquiler cancelado.
func RefundSalonRental(ctx context.Context, rental *models.SalonRental, refund SalonRentalMoney) error {
	return withSalonRental(ctx, rental, func(ctx context.Context) error {
		if rental.Status != models.SalonRentalCancelled {
			return web.Errorf(http.StatusConflict, "Solo se devuelve plata de un alquiler cancelado.")
		}
		amount := models.Bolivianos(refund.Amount)
		if amount.Sign() <= 0 {
			return rules.Fail("amount", "Escribe cuánto se le devuelve.")
		}
		if amount.Cmp(rental.Refundable()) > 0 {
			return rules.Fail("amount", "Solo quedan "+models.Bolivianos(rental.Refundable()).String()+" Bs por devolver.")
		}
		if !isSalonOutflow(refund.Method) {
			return rules.Fail("method", "Elige cómo se le devolvió.")
		}
		if note := trimOptional(refund.Note); note == nil || utf8.RuneCountInString(*note) < 5 {
			return rules.Fail("note", "Escribe por qué se le devuelve.")
		}
		if err := recordSalonRentalPayment(ctx, rental.ID, models.SalonRentalRefund, amount, refund); err != nil {
			return err
		}

		return model.Update(ctx, rental, db.Values{"refunded_amount": models.Bolivianos(rental.RefundedAmount.Add(amount))})
	})
}

// withSalonRental relee el alquiler dentro de una transacción para no cobrar,
// entregar ni devolver dos veces.
func withSalonRental(ctx context.Context, rental *models.SalonRental, work func(context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := model.Query[models.SalonRental]().WhereEq("id", rental.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		*rental = fresh

		return work(ctx)
	})
}

func paySalonRent(ctx context.Context, rental *models.SalonRental, payment SalonRentalMoney) error {
	if rental.Status == models.SalonRentalCancelled {
		return web.Errorf(http.StatusConflict, "El alquiler %s está cancelado.", rental.Code())
	}
	amount := models.Bolivianos(payment.Amount)
	if amount.Sign() <= 0 {
		return rules.Fail("amount", "El pago tiene que ser mayor a cero.")
	}
	if amount.Cmp(rental.Balance()) > 0 {
		return rules.Fail("amount", "Al alquiler le faltan "+models.Bolivianos(rental.Balance()).String()+" Bs.")
	}
	if !isSalonMethod(payment.Method) {
		return rules.Fail("method", "Elige cómo pagó la clienta.")
	}
	if err := recordSalonRentalPayment(ctx, rental.ID, models.SalonRentalRent, amount, payment); err != nil {
		return err
	}

	return model.Update(ctx, rental, db.Values{"paid_amount": models.Bolivianos(rental.PaidAmount.Add(amount))})
}

func recordSalonRentalPayment(ctx context.Context, rentalID int64, kind string, amount numeric.Decimal, payment SalonRentalMoney) error {
	if err := model.Create(ctx, &models.SalonRentalPayment{
		RentalID:    rentalID,
		Kind:        kind,
		Amount:      amount,
		Method:      payment.Method,
		Note:        trimOptional(payment.Note),
		PaidDate:    models.SalonToday(ctx),
		CreatedByID: salonActor(ctx),
	}); err != nil {
		return err
	}

	return staleSalonDay(ctx)
}

// staleSalonDay avisa que el cierre de hoy, si ya estaba hecho, quedó viejo.
func staleSalonDay(ctx context.Context) error {
	_, err := model.Query[models.SalonCashClosure]().
		WhereEq("closure_date", models.SalonToday(ctx)).
		Update(ctx, db.Values{"stale_at": date.Now(ctx)})

	return err
}
