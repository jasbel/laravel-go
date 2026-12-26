// Package salonappointmentpayments recibe la plata que una clienta adelanta por
// su cita antes del día de la atención.
package salonappointmentpayments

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

type AdvanceForm struct {
	Amount numeric.Decimal `json:"amount"`
	Method string          `json:"method"`
	Note   *string         `json:"note"`
}

func (f *AdvanceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.SalonPaymentMethods...)).Label("la forma de pago"),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AdvanceForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.TakeSalonAdvance(r, &appointment, actions.SalonCheckoutPayment{
		Amount: form.Amount,
		Method: form.Method,
		Note:   form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pago a cuenta registrado en la caja de hoy.")

	return web.Back()
}
