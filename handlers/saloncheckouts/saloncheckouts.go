// Package saloncheckouts cobra una atención terminada: confirma los servicios
// que se hicieron, aplica el descuento con su motivo y registra con qué pagó la
// clienta.
package saloncheckouts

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

// Line es un servicio de la atención como quedó en la caja.
type Line struct {
	ServiceID int64 `json:"service_id"`
	StylistID int64 `json:"stylist_id"`
	// Price y CommissionRate vacíos usan el precio de lista y el porcentaje que
	// corresponda al servicio o a la especialista.
	Price          *numeric.Decimal `json:"price"`
	CommissionRate *numeric.Decimal `json:"commission_rate"`
}

// Tender es una de las formas en que la clienta cubrió su cuenta.
type Tender struct {
	Amount numeric.Decimal `json:"amount"`
	Method string          `json:"method"`
	Note   *string         `json:"note"`
}

// Use es producto gastado en la atención: el tinte y cuántos gramos.
type Use struct {
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
}

type CheckoutForm struct {
	Items          []Line          `json:"items"`
	Payments       []Tender        `json:"payments"`
	Discount       numeric.Decimal `json:"discount"`
	DiscountReason string          `json:"discount_reason"`
	Notes          *string         `json:"notes"`
	Uses           []Use           `json:"uses"`
}

func (f *CheckoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rules.Required).Label("los servicios"),
		rule.Field(&f.DiscountReason, rules.MaxChars(100)).Label("el motivo del descuento"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CheckoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	items := make([]actions.SalonCheckoutItem, len(form.Items))
	for i, line := range form.Items {
		items[i] = actions.SalonCheckoutItem{
			ServiceID:      line.ServiceID,
			StylistID:      line.StylistID,
			Price:          line.Price,
			CommissionRate: line.CommissionRate,
		}
	}

	payments := make([]actions.SalonCheckoutPayment, 0, len(form.Payments))
	for _, tender := range form.Payments {
		// La pantalla manda una fila por forma de pago, y las que quedaron en
		// cero son las que la cajera no usó.
		if tender.Amount.Sign() <= 0 {
			continue
		}
		payments = append(payments, actions.SalonCheckoutPayment{
			Amount: tender.Amount,
			Method: tender.Method,
			Note:   tender.Note,
		})
	}

	err = actions.CheckoutSalonAppointment(r, &appointment, actions.SalonCheckout{
		Items:          items,
		Payments:       payments,
		Discount:       form.Discount,
		DiscountReason: form.DiscountReason,
		Notes:          form.Notes,
		Uses:           productUses(form.Uses),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Atención cobrada y comisiones calculadas.")

	return web.Redirect("/salon/agenda?date=" + appointment.AppointmentDate)
}

func productUses(uses []Use) []actions.SalonProductUse {
	out := make([]actions.SalonProductUse, len(uses))
	for i, use := range uses {
		out[i] = actions.SalonProductUse{ProductID: use.ProductID, Quantity: use.Quantity}
	}

	return out
}
