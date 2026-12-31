// Package salonrentalreturns recibe lo alquilado y devuelve la garantía.
package salonrentalreturns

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

type ReturnForm struct {
	Retained numeric.Decimal `json:"retained"`
	Reason   *string         `json:"reason"`
	Method   string          `json:"method"`
}

func (f *ReturnForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rules.MaxChars(255)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	rental, err := model.FromRoute[models.SalonRental](r, "rental")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReturnForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReturnSalonRental(r, &rental, actions.SalonRentalReturn{Retained: form.Retained, Reason: form.Reason, Method: form.Method}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Devolución registrada.")

	return web.Back()
}
