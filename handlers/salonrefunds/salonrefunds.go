// Package salonrefunds devuelve anticipos de citas que no se hicieron.
package salonrefunds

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

type RefundForm struct {
	Amount numeric.Decimal `json:"amount"`
	Method string          `json:"method"`
	Reason string          `json:"reason"`
}

func (f *RefundForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.SalonOutflowMethods...)).Label("la forma de devolución"),
		rule.Field(&f.Reason, rules.Required, rules.MaxChars(255)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RefundForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RefundSalonAppointment(r, &appointment, actions.SalonRefundRequest{
		Amount: form.Amount,
		Method: form.Method,
		Reason: form.Reason,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Devolución registrada en la caja de hoy.")

	return web.Back()
}
