package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/rules"
)

// SalonStockEntry es mercadería que llegó: cuántos envases, y si el salón la
// pagó de su plata, cuánto y cómo, para que el gasto quede anotado solo.
type SalonStockEntry struct {
	Packages numeric.Decimal
	// Paid en cero es mercadería que no salió de la caja del salón: un regalo
	// del proveedor o algo que pagó la dueña aparte.
	Paid     numeric.Decimal
	Method   string
	Note     *string
	Receiver *models.User
}

// ReceiveSalonStock suma al stock lo que llegó. Cuando se pagó, el gasto entra a
// los egresos del salón como insumo y el costo del envase se actualiza con lo
// que costó esta vez.
func ReceiveSalonStock(ctx context.Context, product *models.SalonProduct, entry SalonStockEntry) error {
	packages := models.Bolivianos(entry.Packages)
	if packages.Sign() <= 0 {
		return rules.Fail("packages", "Escribe cuántos envases llegaron.")
	}
	paid := models.Bolivianos(entry.Paid)
	if paid.Sign() < 0 {
		return rules.Fail("paid", "Lo pagado no puede ser negativo.")
	}
	if paid.Sign() > 0 && !isSalonOutflow(entry.Method) {
		return rules.Fail("method", "Elige cómo se pagó la mercadería.")
	}

	quantity := models.Bolivianos(packages.Mul(product.PackageSize))
	unitCost := product.UnitCost()
	if paid.Sign() > 0 {
		unitCost = paid.Div(quantity, 4)
	}

	now := date.Now(ctx)
	today := models.SalonDate(now)

	return db.Transaction(ctx, func(ctx context.Context) error {
		movement := models.SalonStockMovement{
			ProductID:    product.ID,
			MovementDate: today,
			Kind:         models.SalonStockPurchase,
			Quantity:     quantity,
			UnitCost:     unitCost,
			Note:         trimOptional(entry.Note),
		}
		if entry.Receiver != nil {
			movement.CreatedByID = &entry.Receiver.ID
		}

		values := db.Values{"stock": models.Bolivianos(product.Stock.Add(quantity))}

		if paid.Sign() > 0 {
			expense := models.SalonExpense{
				ExpenseDate: today,
				Category:    models.SalonExpenseSupplies,
				Description: fmt.Sprintf("%s × %s", product.Label(), entry.Packages.String()),
				Amount:      paid,
				Method:      entry.Method,
				CreatedByID: movement.CreatedByID,
			}
			if err := model.Create(ctx, &expense); err != nil {
				return err
			}
			movement.ExpenseID = &expense.ID
			values["package_cost"] = models.Bolivianos(paid.Div(packages, 4))
		}

		if err := model.Create(ctx, &movement); err != nil {
			return err
		}

		return model.Update(ctx, product, values)
	})
}

// AdjustSalonStock deja el stock en lo que se contó en el estante. La diferencia
// queda como movimiento con su motivo, para que un faltante no desaparezca.
func AdjustSalonStock(ctx context.Context, product *models.SalonProduct, counted numeric.Decimal, note string, by *models.User) error {
	counted = models.Bolivianos(counted)
	if counted.Sign() < 0 {
		return rules.Fail("counted", "Lo contado no puede ser negativo.")
	}
	note = strings.TrimSpace(note)
	if note == "" {
		return rules.Fail("note", "Escribe por qué se ajusta: conteo del mes, tubo roto, vencido…")
	}

	difference := models.Bolivianos(counted.Sub(product.Stock))
	if difference.Sign() == 0 {
		return rules.Fail("counted", "El stock ya era ese: no hay nada que ajustar.")
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		movement := models.SalonStockMovement{
			ProductID:    product.ID,
			MovementDate: models.SalonToday(ctx),
			Kind:         models.SalonStockAdjust,
			Quantity:     difference,
			UnitCost:     product.UnitCost(),
			Note:         &note,
		}
		if by != nil {
			movement.CreatedByID = &by.ID
		}
		if err := model.Create(ctx, &movement); err != nil {
			return err
		}

		return model.Update(ctx, product, db.Values{"stock": counted})
	})
}

// SalonProductUse es producto gastado en una atención: el tinte y sus gramos.
type SalonProductUse struct {
	ProductID int64
	Quantity  numeric.Decimal
}

// useSalonProducts deja en el stock lo que se gastó en una atención. Lo que se
// había anotado antes para la misma atención se devuelve primero, así cobrar dos
// veces o corregir no descuenta el tinte dos veces.
func useSalonProducts(ctx context.Context, appointmentID int64, day string, uses []SalonProductUse) error {
	previous, err := model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointmentID).
		WhereEq("kind", models.SalonStockUse).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, movement := range previous {
		if err := moveSalonStock(ctx, movement.ProductID, movement.Quantity.Neg()); err != nil {
			return err
		}
	}
	if _, err := model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointmentID).
		WhereEq("kind", models.SalonStockUse).
		Delete(ctx); err != nil {
		return err
	}

	for _, use := range uses {
		quantity := models.Bolivianos(use.Quantity)
		if quantity.Sign() <= 0 {
			continue
		}

		product, err := model.Find[models.SalonProduct](ctx, use.ProductID)
		if db.IsNotFound(err) {
			return rules.Fail("uses", "Uno de los productos usados ya no está en el inventario.")
		}
		if err != nil {
			return err
		}

		if err := model.Create(ctx, &models.SalonStockMovement{
			ProductID:     product.ID,
			MovementDate:  day,
			Kind:          models.SalonStockUse,
			Quantity:      quantity.Neg(),
			UnitCost:      product.UnitCost(),
			AppointmentID: &appointmentID,
		}); err != nil {
			return err
		}
		if err := moveSalonStock(ctx, product.ID, quantity.Neg()); err != nil {
			return err
		}
	}

	return nil
}

// moveSalonStock suma o resta al stock. Puede quedar negativo: si el conteo
// inicial estaba mal, la cajera igual tiene que poder anotar lo que usó, y el
// rojo en la pantalla avisa que hay que contar.
func moveSalonStock(ctx context.Context, productID int64, quantity numeric.Decimal) error {
	product, err := model.Find[models.SalonProduct](ctx, productID)
	if err != nil {
		return err
	}

	return model.Update(ctx, &product, db.Values{"stock": models.Bolivianos(product.Stock.Add(quantity))})
}

// SalonProductSale es producto que la clienta se lleva: cuántos envases y, si la
// cajera cambió el precio, a cuánto cada uno.
type SalonProductSale struct {
	ProductID int64
	Packages  numeric.Decimal
	Price     *numeric.Decimal
}

// salonSaleLine es una venta ya revisada, lista para escribirse.
type salonSaleLine struct {
	product  models.SalonProduct
	quantity numeric.Decimal
	amount   numeric.Decimal
}

// salonSaleLines revisa lo que se vende y suma cuánto cuesta. No escribe nada:
// el total hace falta antes de abrir la transacción para validar los pagos.
func salonSaleLines(ctx context.Context, sales []SalonProductSale) ([]salonSaleLine, numeric.Decimal, error) {
	lines := make([]salonSaleLine, 0, len(sales))
	total := numeric.Decimal{}
	for _, sale := range sales {
		packages := models.Bolivianos(sale.Packages)
		if packages.Sign() <= 0 {
			continue
		}

		product, err := model.Find[models.SalonProduct](ctx, sale.ProductID)
		if db.IsNotFound(err) {
			return nil, numeric.Decimal{}, rules.Fail("sales", "Uno de los productos vendidos ya no está en el inventario.")
		}
		if err != nil {
			return nil, numeric.Decimal{}, err
		}
		if !product.Sellable {
			return nil, numeric.Decimal{}, rules.Fail("sales", product.Label()+" no está marcado para la venta.")
		}

		price := product.PackagePrice
		if sale.Price != nil {
			price = models.Bolivianos(*sale.Price)
		}
		if price.Sign() < 0 {
			return nil, numeric.Decimal{}, rules.Fail("sales", "El precio de un producto no puede ser negativo.")
		}

		amount := models.Bolivianos(packages.Mul(price))
		lines = append(lines, salonSaleLine{
			product:  product,
			quantity: models.Bolivianos(packages.Mul(product.PackageSize)),
			amount:   amount,
		})
		total = total.Add(amount)
	}

	return lines, models.Bolivianos(total), nil
}

// recordSalonSales saca del stock lo vendido y deja a cuánto se vendió, unido a
// la atención o a la venta de mostrador.
func recordSalonSales(ctx context.Context, lines []salonSaleLine, day string, appointmentID, saleID *int64) error {
	for _, line := range lines {
		if err := model.Create(ctx, &models.SalonStockMovement{
			ProductID:     line.product.ID,
			MovementDate:  day,
			Kind:          models.SalonStockSale,
			Quantity:      line.quantity.Neg(),
			UnitCost:      line.product.UnitCost(),
			Amount:        line.amount,
			AppointmentID: appointmentID,
			SaleID:        saleID,
		}); err != nil {
			return err
		}
		if err := moveSalonStock(ctx, line.product.ID, line.quantity.Neg()); err != nil {
			return err
		}
	}

	return nil
}

// returnSalonAppointmentSales devuelve al estante lo vendido en una atención,
// para volver a anotarlo cuando se cobra de nuevo.
func returnSalonAppointmentSales(ctx context.Context, appointmentID int64) error {
	previous, err := model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointmentID).
		WhereEq("kind", models.SalonStockSale).
		Get(ctx)
	if err != nil {
		return err
	}
	for _, movement := range previous {
		if err := moveSalonStock(ctx, movement.ProductID, movement.Quantity.Neg()); err != nil {
			return err
		}
	}

	_, err = model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointmentID).
		WhereEq("kind", models.SalonStockSale).
		Delete(ctx)

	return err
}

// salonAppointmentSales es lo que suman los productos vendidos en una atención.
func salonAppointmentSales(ctx context.Context, appointmentID int64) (numeric.Decimal, error) {
	total, err := model.Query[models.SalonStockMovement]().
		WhereEq("appointment_id", appointmentID).
		WhereEq("kind", models.SalonStockSale).
		Sum[numeric.Decimal](ctx, "amount")
	if err != nil {
		return numeric.Decimal{}, err
	}

	return models.Bolivianos(total), nil
}

// SalonCounterSale es la venta de productos sin atención: la clienta entra, se
// lleva un tinte y paga.
type SalonCounterSale struct {
	Name     string
	Phone    string
	Sales    []SalonProductSale
	Payments []SalonCheckoutPayment
	Notes    *string
	By       *models.User
}

// SellSalonProducts registra una venta de mostrador. Se cobra entera: un fiado
// de productos no tiene dónde quedar anotado.
func SellSalonProducts(ctx context.Context, counter SalonCounterSale) (models.SalonSale, error) {
	lines, total, err := salonSaleLines(ctx, counter.Sales)
	if err != nil {
		return models.SalonSale{}, err
	}
	if len(lines) == 0 {
		return models.SalonSale{}, rules.Fail("sales", "Elige al menos un producto.")
	}

	paid := numeric.Decimal{}
	for _, payment := range counter.Payments {
		amount := models.Bolivianos(payment.Amount)
		if amount.Sign() <= 0 {
			return models.SalonSale{}, rules.Fail("payments", "Cada pago tiene que ser mayor a cero.")
		}
		if !isSalonMethod(payment.Method) {
			return models.SalonSale{}, rules.Fail("payments", "Elige cómo pagó la clienta.")
		}
		paid = paid.Add(amount)
	}
	if models.Bolivianos(paid).Cmp(total) != 0 {
		return models.SalonSale{}, rules.Fail("payments", "La venta de productos se cobra entera: suma "+total.String()+" Bs.")
	}

	phone := models.NormalizePhone(counter.Phone)
	if phone != "" && len(phone) != 8 {
		return models.SalonSale{}, rules.Fail("phone", "Escribe un celular de ocho dígitos, como 70712345, o déjalo vacío.")
	}

	today := models.SalonToday(ctx)
	sale := models.SalonSale{
		SaleDate:   today,
		ClientName: trimOptional(&counter.Name),
		Total:      total,
		Notes:      trimOptional(counter.Notes),
	}
	if counter.By != nil {
		sale.CreatedByID = &counter.By.ID
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if phone != "" && sale.ClientName != nil {
			client, err := salonClientFor(ctx, *sale.ClientName, phone, models.SalonSourceWalkIn)
			if err != nil {
				return err
			}
			sale.ClientID = &client.ID
		}

		if err := model.Create(ctx, &sale); err != nil {
			return err
		}
		for _, payment := range counter.Payments {
			if err := model.Create(ctx, &models.SalonSalePayment{
				SaleID:   sale.ID,
				Amount:   models.Bolivianos(payment.Amount),
				Method:   payment.Method,
				PaidDate: today,
			}); err != nil {
				return err
			}
		}

		return recordSalonSales(ctx, lines, today, nil, &sale.ID)
	})
	if err != nil {
		return models.SalonSale{}, err
	}

	return sale, nil
}
