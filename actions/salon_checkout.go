package actions

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonCheckoutItem es un servicio como queda al cobrar: la administradora puede
// confirmar los que estaban, agregar uno extra, reasignar la especialista o cambiar
// el porcentaje de comisión de esa línea.
type SalonCheckoutItem struct {
	ServiceID int64
	StylistID int64
	// Price vacío se queda con el precio de lista del servicio.
	Price *numeric.Decimal
	// CommissionRate vacío usa lo acordado con la especialista por el servicio,
	// después lo del servicio y al final su ficha.
	CommissionRate *numeric.Decimal
	// CommissionAmount paga bolivianos fijos en vez de porcentaje; en una modelo
	// vacío es el monto de los ajustes.
	CommissionAmount *numeric.Decimal
	IsModel          bool
	// Assistants se llevan una parte del precio: la principal se queda el resto.
	Assistants []SalonAssistant
}

// SalonAssistant es quien ayudó en un servicio y qué parte del precio le toca.
type SalonAssistant struct {
	StylistID      int64
	Amount         numeric.Decimal
	CommissionRate *numeric.Decimal
	// CommissionAmount paga bolivianos fijos en vez de porcentaje.
	CommissionAmount *numeric.Decimal
}

// SalonCheckoutPayment es una forma en que la clienta cubrió su cuenta. Son
// varias porque un pago mixto es lo normal: parte en efectivo y parte por QR.
type SalonCheckoutPayment struct {
	Amount numeric.Decimal
	Method string
	Note   *string
}

// SalonCheckout es el cobro de una atención terminada.
type SalonCheckout struct {
	Items    []SalonCheckoutItem
	Payments []SalonCheckoutPayment
	// Discount es la rebaja sobre el total. Si es mayor a cero, el motivo es
	// obligatorio: el balance tiene que poder decir por qué se dejó de cobrar.
	Discount       numeric.Decimal
	DiscountReason string
	Notes          *string
	// Uses es el producto gastado en la atención: el tinte y sus gramos.
	Uses []SalonProductUse
	// Sales es lo que la clienta se lleva del estante: suma a la cuenta, pero
	// no al descuento ni a las comisiones, que son de los servicios.
	Sales []SalonProductSale
}

// CheckoutSalonAppointment cierra una atención: deja los servicios como se
// hicieron, reparte el descuento entre ellos, congela la comisión de cada
// especialista y registra los pagos con los que la clienta cubrió su cuenta.
func CheckoutSalonAppointment(ctx context.Context, appointment *models.SalonAppointment, checkout SalonCheckout) error {
	if appointment.Status == models.SalonCompleted {
		return web.Errorf(http.StatusConflict, "La cita %s ya estaba cobrada.", appointment.Code)
	}
	if appointment.Status == models.SalonCancelled {
		return web.Errorf(http.StatusConflict, "La cita %s está cancelada, así que no hay nada que cobrar.", appointment.Code)
	}
	// La plata se puede adelantar cualquier día, pero la atención se da por hecha
	// el día que se hace: si no, entra al balance de un día en que nadie la atendió.
	if appointment.AppointmentDate > models.SalonToday(ctx) {
		return web.Errorf(http.StatusConflict, "La cita %s es del %s: todavía no se puede dar por atendida. Si la clienta adelanta plata, regístrala como pago a cuenta.", appointment.Code, appointment.AppointmentDate)
	}
	if appointment.PackageBookingID != nil {
		return web.Errorf(http.StatusConflict, "La cita %s es de un paquete: márcala como hecha; se cobra en la reserva.", appointment.Code)
	}
	if len(checkout.Items) == 0 {
		return rules.Fail("items", "Deja al menos un servicio en la atención.")
	}

	discount := models.Bolivianos(checkout.Discount)
	if discount.Sign() < 0 {
		return rules.Fail("discount", "El descuento no puede ser negativo.")
	}
	reason := strings.TrimSpace(checkout.DiscountReason)
	if discount.Sign() > 0 && reason == "" {
		return rules.Fail("discount_reason", "Escribe por qué le hiciste el descuento.")
	}

	settings, err := models.LoadSalonSettings(ctx)
	if err != nil {
		return err
	}

	if err := checkSalonLineSkills(ctx, appointment.ID, checkout.Items); err != nil {
		return err
	}

	items, subtotal, err := salonCheckoutLines(ctx, appointment.ID, checkout.Items, settings)
	if err != nil {
		return err
	}
	if discount.Cmp(subtotal) > 0 {
		return rules.Fail("discount", "El descuento no puede ser mayor al total de la atención.")
	}

	spreadSalonDiscount(items, subtotal, discount)
	priceSalonCommissions(items, settings.CommissionBase)

	saleLines, sold, err := salonSaleLines(ctx, checkout.Sales)
	if err != nil {
		return err
	}
	subtotal = models.Bolivianos(subtotal.Add(sold))
	total := models.Bolivianos(subtotal.Sub(discount))

	// Lo ya verificado (la seña) cuenta para la cuenta: lo que se cobra ahora es
	// el saldo.
	verified, err := salonPaidAmount(ctx, appointment.ID)
	if err != nil {
		return err
	}

	fresh := numeric.Decimal{}
	for _, payment := range checkout.Payments {
		amount := models.Bolivianos(payment.Amount)
		if amount.Sign() <= 0 {
			return rules.Fail("payments", "Cada pago tiene que ser mayor a cero.")
		}
		if !isSalonMethod(payment.Method) {
			return rules.Fail("payments", "Elige cómo pagó la clienta.")
		}
		fresh = fresh.Add(amount)
	}
	fresh = models.Bolivianos(fresh)

	if verified.Add(fresh).Cmp(total) > 0 {
		return rules.Fail("payments", "Estás cobrando más de lo que suma la atención.")
	}

	now := date.Now(ctx)
	today := models.SalonDate(now)

	return db.Transaction(ctx, func(ctx context.Context) error {
		// Las líneas se reescriben enteras: lo que se hizo se decide en la caja,
		// no al reservar.
		if _, err := model.Query[models.SalonAppointmentItem]().
			WhereEq("appointment_id", appointment.ID).
			Delete(ctx); err != nil {
			return err
		}
		if err := model.InsertMany(ctx, items); err != nil {
			return err
		}
		if err := useSalonProducts(ctx, appointment.ID, today, checkout.Uses, items); err != nil {
			return err
		}
		if err := returnSalonAppointmentSales(ctx, appointment.ID); err != nil {
			return err
		}
		if err := recordSalonSales(ctx, saleLines, today, &appointment.ID, nil); err != nil {
			return err
		}

		for _, payment := range checkout.Payments {
			record := models.SalonPayment{
				AppointmentID: appointment.ID,
				Amount:        models.Bolivianos(payment.Amount),
				Method:        payment.Method,
				Status:        models.SalonPaymentPaid,
				ReferenceNote: trimOptional(payment.Note),
				PaidDate:      today,
				PaidAt:        &now,
				CreatedByID:   salonActor(ctx),
			}
			if err := model.Create(ctx, &record); err != nil {
				return err
			}
		}

		paid, err := salonPaidAmount(ctx, appointment.ID)
		if err != nil {
			return err
		}

		values := db.Values{
			"status":             models.SalonCompleted,
			"completed_at":       now,
			"subtotal":           subtotal,
			"discount_amount":    discount,
			"total":              total,
			"paid_amount":        paid,
			"deposit_expires_at": nil,
			"end_min":            appointment.StartMin + salonItemsDuration(items),
		}
		if reason != "" {
			values["discount_reason"] = reason
		} else {
			values["discount_reason"] = nil
		}
		if notes := trimOptional(checkout.Notes); notes != nil {
			values["notes"] = *notes
		}
		if err := model.Update(ctx, appointment, values); err != nil {
			return err
		}

		if appointment.ClientID == nil {
			return nil
		}

		client, err := model.Find[models.SalonClient](ctx, *appointment.ClientID)
		if err != nil {
			return err
		}

		return model.Update(ctx, &client, db.Values{
			"visits_count":  client.VisitsCount + 1,
			"last_visit_at": now,
		})
	})
}

// salonCheckoutLines arma las líneas de la atención a partir de lo que la caja
// confirmó, con copia del nombre, el precio y el costo de insumo de cada servicio.
func salonCheckoutLines(ctx context.Context, appointmentID int64, chosen []SalonCheckoutItem, settings models.SalonSettings) ([]models.SalonAppointmentItem, numeric.Decimal, error) {
	ids := make([]int64, 0, len(chosen))
	for _, item := range chosen {
		ids = append(ids, item.ServiceID)
	}

	found, err := model.Query[models.SalonService]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, numeric.Decimal{}, err
	}
	byID := map[int64]models.SalonService{}
	for _, service := range found {
		byID[service.ID] = service
	}

	stylists, err := salonStylistsByID(ctx)
	if err != nil {
		return nil, numeric.Decimal{}, err
	}

	items := make([]models.SalonAppointmentItem, 0, len(chosen))
	subtotal := numeric.Decimal{}

	for group, line := range chosen {
		service, ok := byID[line.ServiceID]
		if !ok {
			return nil, numeric.Decimal{}, rules.Fail("items", "Uno de los servicios de la atención ya no existe.")
		}
		stylist, working := stylists[line.StylistID]
		if !working {
			return nil, numeric.Decimal{}, rules.Fail("items", "Una de las especialistas de la atención ya no existe.")
		}

		price := service.Price
		if line.Price != nil {
			price = models.Bolivianos(*line.Price)
			if price.Sign() < 0 {
				return nil, numeric.Decimal{}, rules.Fail("items", "El precio de un servicio no puede ser negativo.")
			}
		}

		// Manda lo que se escribió en la caja, luego lo acordado con la
		// especialista por este servicio, luego lo que paga el servicio y al final
		// su ficha.
		terms, _ := stylist.ServiceTerms(service.ID)
		commission := stylist.CommissionRate
		var fixed *numeric.Decimal
		switch {
		case line.IsModel:
			price, commission = numeric.Decimal{}, numeric.Decimal{}
			fixed = &settings.ModelCommission
			if line.CommissionAmount != nil {
				fixed = line.CommissionAmount
			}
		case line.CommissionAmount != nil:
			fixed, commission = line.CommissionAmount, numeric.Decimal{}
		case line.CommissionRate != nil:
			commission = *line.CommissionRate
		case terms.CommissionAmount != nil:
			fixed, commission = terms.CommissionAmount, numeric.Decimal{}
		case terms.CommissionRate != nil:
			commission = *terms.CommissionRate
		case service.DefaultCommissionAmount != nil:
			fixed, commission = service.DefaultCommissionAmount, numeric.Decimal{}
		case service.DefaultCommissionRate != nil:
			commission = *service.DefaultCommissionRate
		}
		if !isSalonRate(commission) {
			return nil, numeric.Decimal{}, rules.Fail("items", "El porcentaje de comisión debe estar entre 0 y 100.")
		}
		if fixed != nil && fixed.Sign() < 0 {
			return nil, numeric.Decimal{}, rules.Fail("items", "La comisión fija no puede ser negativa.")
		}
		if line.IsModel && len(line.Assistants) > 0 {
			return nil, numeric.Decimal{}, rules.Fail("items", "Una atención a modelo no se reparte con asistentes.")
		}

		assistants, shared, err := salonAssistantLines(line, stylists)
		if err != nil {
			return nil, numeric.Decimal{}, err
		}
		if len(assistants) > 0 && shared.Cmp(price) >= 0 {
			return nil, numeric.Decimal{}, rules.Fail("items", "Lo de las asistentes tiene que ser menor al precio del servicio.")
		}
		own := models.Bolivianos(price.Sub(shared))

		items = append(items, models.SalonAppointmentItem{
			AppointmentID:   appointmentID,
			ServiceID:       &service.ID,
			StylistID:       line.StylistID,
			ServiceName:     service.Name,
			DurationMinutes: service.DurationMinutes,
			ListPrice:       own,
			NetPrice:        own,
			MaterialCost:    service.MaterialCost,
			CommissionRate:  commission,
			CommissionFixed: fixed,
			IsModel:         line.IsModel,
			LineGroup:       int64(group + 1),
		})
		for _, assistant := range assistants {
			assistant.AppointmentID = appointmentID
			assistant.ServiceID = &service.ID
			assistant.ServiceName = service.Name
			assistant.LineGroup = int64(group + 1)
			items = append(items, assistant)
		}
		subtotal = subtotal.Add(price)
	}

	return items, models.Bolivianos(subtotal), nil
}

// salonAssistantLines arma las líneas de las asistentes de un servicio y suma la
// parte del precio que se llevan. No ocupan agenda ni cargan insumo.
func salonAssistantLines(line SalonCheckoutItem, stylists map[int64]models.SalonStylist) ([]models.SalonAppointmentItem, numeric.Decimal, error) {
	lines := make([]models.SalonAppointmentItem, 0, len(line.Assistants))
	shared := numeric.Decimal{}
	for _, assistant := range line.Assistants {
		stylist, working := stylists[assistant.StylistID]
		if !working {
			return nil, shared, rules.Fail("items", "Elige quién asistió en el servicio.")
		}
		if assistant.StylistID == line.StylistID {
			return nil, shared, rules.Fail("items", "La asistente tiene que ser otra especialista.")
		}
		amount := models.Bolivianos(assistant.Amount)
		if amount.Sign() <= 0 {
			return nil, shared, rules.Fail("items", "Escribe qué parte del precio le toca a la asistente.")
		}
		// La asistente no necesita tener el servicio en su lista para ayudar.
		terms, _ := stylist.ServiceTerms(line.ServiceID)
		rate := stylist.CommissionRate
		var fixed *numeric.Decimal
		switch {
		case assistant.CommissionAmount != nil:
			fixed, rate = assistant.CommissionAmount, numeric.Decimal{}
		case assistant.CommissionRate != nil:
			rate = *assistant.CommissionRate
		case terms.CommissionAmount != nil:
			fixed, rate = terms.CommissionAmount, numeric.Decimal{}
		case terms.CommissionRate != nil:
			rate = *terms.CommissionRate
		}
		if !isSalonRate(rate) {
			return nil, shared, rules.Fail("items", "El porcentaje de comisión debe estar entre 0 y 100.")
		}
		if fixed != nil && fixed.Sign() < 0 {
			return nil, shared, rules.Fail("items", "La comisión fija no puede ser negativa.")
		}

		lines = append(lines, models.SalonAppointmentItem{
			StylistID:       assistant.StylistID,
			ListPrice:       amount,
			NetPrice:        amount,
			CommissionRate:  rate,
			CommissionFixed: fixed,
			IsAssistant:     true,
		})
		shared = shared.Add(amount)
	}

	return lines, models.Bolivianos(shared), nil
}

func isSalonRate(rate numeric.Decimal) bool {
	return rate.Sign() >= 0 && rate.Cmp(numeric.FromInt(100)) <= 0
}

// salonActor es quien está cobrando en el panel; vacío cuando no hay sesión, como
// en la reserva por internet.
func salonActor(ctx context.Context) *int64 {
	id, err := strconv.ParseInt(auth.ID(ctx), 10, 64)
	if err != nil {
		return nil
	}

	return &id
}

// spreadSalonDiscount reparte la rebaja entre las líneas en proporción a su
// precio, para que cada una sepa cuánto se cobró de verdad. El redondeo que
// sobra cae en la última, así que las partes siempre suman el total.
func spreadSalonDiscount(items []models.SalonAppointmentItem, subtotal, discount numeric.Decimal) {
	if discount.Sign() <= 0 || subtotal.Sign() <= 0 {
		return
	}

	assigned := numeric.Decimal{}
	for i := range items {
		share := models.Bolivianos(discount.Sub(assigned))
		if i < len(items)-1 {
			share = models.Bolivianos(discount.Mul(items[i].ListPrice).Div(subtotal, 4))
		}

		items[i].DiscountAmount = share
		items[i].NetPrice = models.Bolivianos(items[i].ListPrice.Sub(share))
		assigned = assigned.Add(share)
	}
}

// priceSalonCommissions congela en bolivianos lo que gana cada especialista por su
// línea, sobre lo cobrado o sobre el precio de lista según el ajuste del salón.
func priceSalonCommissions(items []models.SalonAppointmentItem, base string) {
	hundred := numeric.FromInt(100)
	for i := range items {
		if fixed := items[i].CommissionFixed; fixed != nil {
			items[i].CommissionAmount = models.Bolivianos(*fixed)
			continue
		}

		amount := items[i].NetPrice
		if base == models.SalonCommissionGross {
			amount = items[i].ListPrice
		}

		items[i].CommissionAmount = models.Bolivianos(amount.Mul(items[i].CommissionRate).Div(hundred, 4))
	}
}

func salonItemsDuration(items []models.SalonAppointmentItem) int64 {
	var minutes int64
	for _, item := range items {
		minutes += item.DurationMinutes
	}

	return minutes
}

func isSalonMethod(method string) bool {
	for _, allowed := range models.SalonPaymentMethods {
		if method == allowed {
			return true
		}
	}

	return false
}

// TakeSalonAdvance registra plata que la clienta adelanta por una cita que
// todavía no se atiende: la seña en efectivo, otra parte o el total. Entra a la
// caja del día en que se paga, y el cobro de la atención la descuenta del saldo.
func TakeSalonAdvance(ctx context.Context, appointment *models.SalonAppointment, advance SalonCheckoutPayment) error {
	if !appointment.IsOpen() {
		return web.Errorf(http.StatusConflict, "La cita %s ya no recibe pagos a cuenta.", appointment.Code)
	}
	if appointment.PackageBookingID != nil {
		return web.Errorf(http.StatusConflict, "La cita %s es de un paquete: el pago se anota en la reserva.", appointment.Code)
	}

	amount := models.Bolivianos(advance.Amount)
	if amount.Sign() <= 0 {
		return rules.Fail("amount", "El pago tiene que ser mayor a cero.")
	}
	if !isSalonMethod(advance.Method) {
		return rules.Fail("method", "Elige cómo pagó la clienta.")
	}

	paid, err := salonPaidAmount(ctx, appointment.ID)
	if err != nil {
		return err
	}
	if paid.Add(amount).Cmp(appointment.Total) > 0 {
		return rules.Fail("amount", "Con este pago pasaría del total de la cita: le faltan "+models.Bolivianos(appointment.Total.Sub(paid)).String()+" Bs.")
	}

	now := date.Now(ctx)
	paid = models.Bolivianos(paid.Add(amount))

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &models.SalonPayment{
			AppointmentID: appointment.ID,
			Amount:        amount,
			Method:        advance.Method,
			IsDeposit:     true,
			Status:        models.SalonPaymentPaid,
			ReferenceNote: trimOptional(advance.Note),
			PaidDate:      models.SalonDate(now),
			PaidAt:        &now,
			CreatedByID:   salonActor(ctx),
		}); err != nil {
			return err
		}

		values := db.Values{"paid_amount": paid}
		// Con la seña cubierta, la cita deja de esperar su comprobante.
		waiting := appointment.Status == models.SalonPendingDeposit || appointment.Status == models.SalonPending
		if waiting && paid.Cmp(appointment.DepositRequired) >= 0 {
			values["status"] = models.SalonConfirmed
			values["deposit_expires_at"] = nil
		}

		return model.Update(ctx, appointment, values)
	})
}
