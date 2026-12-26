// Package salonwalkins es el registro rápido de la caja del salón, lo que
// reemplaza al cuaderno: la clienta que ya se atendió se anota y se cobra en una
// sola pantalla, y debajo queda la lista del día.
package salonwalkins

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

// DayTotals es lo que entró hoy por cada forma de pago, que es lo que la cajera
// compara con el cajón antes de cerrar.
type DayTotals struct {
	Count    int64           `json:"count"`
	Total    numeric.Decimal `json:"total"`
	Cash     numeric.Decimal `json:"cash"`
	QR       numeric.Decimal `json:"qr"`
	Transfer numeric.Decimal `json:"transfer"`
	Card     numeric.Decimal `json:"card"`
}

func (t *DayTotals) add(method string, amount numeric.Decimal) {
	t.Total = t.Total.Add(amount)
	switch method {
	case models.SalonCash:
		t.Cash = t.Cash.Add(amount)
	case models.SalonQR:
		t.QR = t.QR.Add(amount)
	case models.SalonTransfer:
		t.Transfer = t.Transfer.Add(amount)
	case models.SalonCard:
		t.Card = t.Card.Add(amount)
	}
}

func Index(r *web.Request) *web.Response {
	today := models.SalonToday(r)

	attended, err := model.Query[models.SalonAppointment]().
		WhereEq("appointment_date", today).
		WhereEq("status", models.SalonCompleted).
		With("items.stylist", "payments").
		OrderByDesc("completed_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	payments, err := model.Query[models.SalonPayment]().
		WhereEq("status", models.SalonPaymentPaid).
		WhereEq("paid_date", today).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sales, err := model.Query[models.SalonSale]().
		WhereEq("sale_date", today).
		With("lines.product", "payments").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	totals := DayTotals{Count: int64(len(attended))}
	for _, payment := range payments {
		totals.add(payment.Method, payment.Amount)
	}
	for _, sale := range sales {
		for _, payment := range sale.Payments {
			totals.add(payment.Method, payment.Amount)
		}
	}

	salonServices, err := model.Query[models.SalonService]().
		WhereEq("active", true).
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	clients, err := models.SalonClientBook(r)
	if err != nil {
		return web.Fail(err)
	}

	shelf, err := models.SalonShelf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/WalkIns/Index", inertia.Props{
		"today":           today,
		"attended":        attended,
		"sales":           sales,
		"totals":          totals,
		"services":        salonServices,
		"stylists":        stylists,
		"clients":         clients,
		"products":        shelf,
		"sources":         models.SalonSources,
		"discountReasons": models.SalonDiscountReasons,
		"methods":         models.SalonPaymentMethods,
	})
}

// Line es un servicio que se hizo y quién lo hizo. Price vacío usa el de lista.
type Line struct {
	ServiceID int64            `json:"service_id"`
	StylistID int64            `json:"stylist_id"`
	Price     *numeric.Decimal `json:"price"`
}

// Tender es una forma de pago de la clienta.
type Tender struct {
	Amount numeric.Decimal `json:"amount"`
	Method string          `json:"method"`
}

// Use es producto gastado en la atención: el tinte y cuántos gramos.
type Use struct {
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
}

// Sale es producto que la clienta se lleva: cuántos tubos y, si cambió, a cuánto.
type Sale struct {
	ProductID int64            `json:"product_id"`
	Packages  numeric.Decimal  `json:"packages"`
	Price     *numeric.Decimal `json:"price"`
}

type WalkInForm struct {
	Name           string          `json:"name"`
	Phone          string          `json:"phone"`
	Source         string          `json:"source"`
	Items          []Line          `json:"items"`
	Payments       []Tender        `json:"payments"`
	Discount       numeric.Decimal `json:"discount"`
	DiscountReason string          `json:"discount_reason"`
	Notes          *string         `json:"notes"`
	Uses           []Use           `json:"uses"`
	Sales          []Sale          `json:"sales"`
}

func (f *WalkInForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(150)).Label("el nombre de la clienta"),
		rule.Field(&f.Phone, rules.MaxChars(20)).Label("el celular"),
		rule.Field(&f.Source, rules.Required, rules.OneOf(models.SalonSources...)).Label("cómo llegó"),
		rule.Field(&f.DiscountReason, rules.MaxChars(100)).Label("el motivo del descuento"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[WalkInForm]()
	if err != nil {
		return web.Fail(err)
	}

	items := make([]actions.SalonCheckoutItem, len(form.Items))
	for i, line := range form.Items {
		items[i] = actions.SalonCheckoutItem{
			ServiceID: line.ServiceID,
			StylistID: line.StylistID,
			Price:     line.Price,
		}
	}

	payments := make([]actions.SalonCheckoutPayment, 0, len(form.Payments))
	for _, tender := range form.Payments {
		if tender.Amount.Sign() <= 0 {
			continue
		}
		payments = append(payments, actions.SalonCheckoutPayment{Amount: tender.Amount, Method: tender.Method})
	}

	// Sin servicios es una venta de mostrador: la clienta solo se lleva productos.
	if len(form.Items) == 0 && len(form.Sales) > 0 {
		sale, err := actions.SellSalonProducts(r, actions.SalonCounterSale{
			Name:     form.Name,
			Phone:    form.Phone,
			Sales:    productSales(form.Sales),
			Payments: payments,
			Notes:    form.Notes,
			By:       models.CurrentUser(r),
		})
		if err != nil {
			return web.Fail(err)
		}

		inertia.Flash(r, "toast", "Venta de "+sale.Total.String()+" Bs registrada.")

		return web.RedirectRoute("salon.walkins.index")
	}

	appointment, err := actions.RegisterSalonWalkIn(r, actions.SalonWalkIn{
		Name:           form.Name,
		Phone:          form.Phone,
		Source:         form.Source,
		Items:          items,
		Payments:       payments,
		Discount:       form.Discount,
		DiscountReason: form.DiscountReason,
		Notes:          form.Notes,
		Uses:           productUses(form.Uses),
		Sales:          productSales(form.Sales),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", appointment.ClientName+" quedó registrada y cobrada.")

	return web.RedirectRoute("salon.walkins.index")
}

func productUses(uses []Use) []actions.SalonProductUse {
	out := make([]actions.SalonProductUse, len(uses))
	for i, use := range uses {
		out[i] = actions.SalonProductUse{ProductID: use.ProductID, Quantity: use.Quantity}
	}

	return out
}

func productSales(sales []Sale) []actions.SalonProductSale {
	out := make([]actions.SalonProductSale, len(sales))
	for i, sale := range sales {
		out[i] = actions.SalonProductSale{ProductID: sale.ProductID, Packages: sale.Packages, Price: sale.Price}
	}

	return out
}
