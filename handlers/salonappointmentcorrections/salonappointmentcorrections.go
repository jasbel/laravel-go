// Package salonappointmentcorrections corrige una atención ya cobrada, con su
// motivo, y muestra la bitácora de todas las correcciones del salón.
package salonappointmentcorrections

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/saloncheckouts"
	"app/models"
	"app/rules"
)

// Index es la bitácora de la dueña: las últimas correcciones, quién las hizo y
// desde dónde.
func Index(r *web.Request) *web.Response {
	logs, err := model.Query[models.AuditLog]().
		WhereIn("subject_type", []string{models.AuditSubjectSalonAppointment, models.AuditSubjectSalonSale}).
		OrderByDesc("id").
		Limit(300).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Corrections/Index", inertia.Props{"corrections": logs})
}

// Tender es un pago como queda: con id, uno que ya estaba; sin id, uno nuevo.
type Tender struct {
	ID     int64           `json:"id"`
	Amount numeric.Decimal `json:"amount"`
	Method string          `json:"method"`
}

type CorrectionForm struct {
	Items          []saloncheckouts.Line `json:"items"`
	Payments       []Tender              `json:"payments"`
	Discount       numeric.Decimal       `json:"discount"`
	DiscountReason string                `json:"discount_reason"`
	Notes          *string               `json:"notes"`
	Reason         string                `json:"reason"`
	// Stock dice que el formulario trae el tinte y los productos: sin él, una
	// lista vacía no se distingue de una que no se mandó.
	Stock bool                  `json:"stock"`
	Uses  []saloncheckouts.Use  `json:"uses"`
	Sales []saloncheckouts.Sale `json:"sales"`
}

func (f *CorrectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rules.Required).Label("los servicios"),
		rule.Field(&f.DiscountReason, rules.MaxChars(100)).Label("el motivo del descuento"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
		rule.Field(&f.Reason, rules.Required, rules.MaxChars(400)).Label("el motivo de la corrección"),
	)
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CorrectionForm]()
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

	// Un pago en cero es uno que se quitó de la pantalla.
	payments := make([]actions.SalonCorrectionPayment, 0, len(form.Payments))
	for _, tender := range form.Payments {
		if tender.Amount.Sign() <= 0 {
			continue
		}
		payments = append(payments, actions.SalonCorrectionPayment{ID: tender.ID, Amount: tender.Amount, Method: tender.Method})
	}

	err = actions.CorrectSalonAppointment(r, &appointment, actions.SalonCorrection{
		Items:          items,
		Payments:       payments,
		Discount:       form.Discount,
		DiscountReason: form.DiscountReason,
		Notes:          form.Notes,
		Reason:         form.Reason,
		Stock:          form.Stock,
		Uses:           saloncheckouts.ProductUses(form.Uses),
		Sales:          saloncheckouts.ProductSales(form.Sales),
		By:             models.CurrentUser(r),
		IP:             r.IP(),
		UserAgent:      r.UserAgent(),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Atención corregida. El cambio quedó en la bitácora.")

	return web.Back()
}
