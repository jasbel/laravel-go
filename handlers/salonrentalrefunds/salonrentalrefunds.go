// Package salonrentalrefunds devuelve plata de un alquiler cancelado.
package salonrentalrefunds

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
	Note   *string         `json:"note"`
}

func (f *RefundForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.SalonOutflowMethods...)).Label("la forma de devolución"),
		rule.Field(&f.Note, rules.MaxChars(255)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	rental, err := model.FromRoute[models.SalonRental](r, "rental")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RefundForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RefundSalonRental(r, &rental, actions.SalonRentalMoney{Amount: form.Amount, Method: form.Method, Note: form.Note}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Devolución registrada.")

	return web.Back()
}
