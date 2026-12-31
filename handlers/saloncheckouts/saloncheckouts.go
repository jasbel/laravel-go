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
	// CommissionAmount paga bolivianos fijos; en una modelo, vacío usa el de los
	// ajustes.
	CommissionAmount *numeric.Decimal `json:"commission_amount"`
	IsModel          bool             `json:"is_model"`
	Assistants       []Assistant      `json:"assistants"`
}

// Assistant es quien ayudó y qué parte del precio le toca.
type Assistant struct {
	StylistID      int64            `json:"stylist_id"`
	Amount         numeric.Decimal  `json:"amount"`
	CommissionRate *numeric.Decimal `json:"commission_rate"`
	// CommissionAmount paga bolivianos fijos en vez de porcentaje.
	CommissionAmount *numeric.Decimal `json:"commission_amount"`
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
	StylistID int64           `json:"stylist_id"`
}

// Sale es producto que la clienta se lleva: cuántos tubos y, si cambió, a cuánto.
type Sale struct {
	ProductID int64            `json:"product_id"`
	Packages  numeric.Decimal  `json:"packages"`
	Price     *numeric.Decimal `json:"price"`
	StylistID int64            `json:"stylist_id"`
}

type CheckoutForm struct {
	Items          []Line          `json:"items"`
	Payments       []Tender        `json:"payments"`
	Discount       numeric.Decimal `json:"discount"`
	DiscountReason string          `json:"discount_reason"`
	Notes          *string         `json:"notes"`
	Uses           []Use           `json:"uses"`
	Sales          []Sale          `json:"sales"`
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
		Items:          ItemsFor(r, form.Items),
		Payments:       payments,
		Discount:       form.Discount,
		DiscountReason: form.DiscountReason,
		Notes:          form.Notes,
		Uses:           ProductUses(form.Uses),
		Sales:          ProductSales(form.Sales),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Atención cobrada y comisiones calculadas.")

	return web.Redirect("/salon/agenda?date=" + appointment.AppointmentDate)
}

// Items pasa las líneas de la pantalla a lo que entiende la caja.
func Items(lines []Line) []actions.SalonCheckoutItem {
	items := make([]actions.SalonCheckoutItem, len(lines))
	for i, line := range lines {
		assistants := make([]actions.SalonAssistant, len(line.Assistants))
		for j, assistant := range line.Assistants {
			assistants[j] = actions.SalonAssistant{
				StylistID:        assistant.StylistID,
				Amount:           assistant.Amount,
				CommissionRate:   assistant.CommissionRate,
				CommissionAmount: assistant.CommissionAmount,
			}
		}
		items[i] = actions.SalonCheckoutItem{
			ServiceID:        line.ServiceID,
			StylistID:        line.StylistID,
			Price:            line.Price,
			CommissionRate:   line.CommissionRate,
			CommissionAmount: line.CommissionAmount,
			IsModel:          line.IsModel,
			Assistants:       assistants,
		}
	}

	return items
}

// ItemsFor son las líneas como las puede escribir quien cobra: la cajera no
// pone comisiones.
func ItemsFor(r *web.Request, lines []Line) []actions.SalonCheckoutItem {
	items := Items(lines)
	if models.CurrentUser(r).IsSalonCashier() {
		return actions.WithoutSalonCommissions(items)
	}

	return items
}

// ProductUses pasa el tinte anotado en la pantalla a lo que entiende el inventario.
func ProductUses(uses []Use) []actions.SalonProductUse {
	out := make([]actions.SalonProductUse, len(uses))
	for i, use := range uses {
		out[i] = actions.SalonProductUse{ProductID: use.ProductID, Quantity: use.Quantity, StylistID: use.StylistID}
	}

	return out
}

// ProductSales pasa los productos vendidos en la pantalla a lo que entiende el inventario.
func ProductSales(sales []Sale) []actions.SalonProductSale {
	out := make([]actions.SalonProductSale, len(sales))
	for i, sale := range sales {
		out[i] = actions.SalonProductSale{ProductID: sale.ProductID, Packages: sale.Packages, Price: sale.Price, StylistID: sale.StylistID}
	}

	return out
}
