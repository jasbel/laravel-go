// Package salonrentalpayments anota los pagos de un alquiler.
package salonrentalpayments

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

type MoneyForm struct {
	Amount numeric.Decimal `json:"amount"`
	Method string          `json:"method"`
	Note   *string         `json:"note"`
}

func (f *MoneyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.SalonPaymentMethods...)).Label("la forma de pago"),
		rule.Field(&f.Note, rules.MaxChars(255)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	rental, err := model.FromRoute[models.SalonRental](r, "rental")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[MoneyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.PaySalonRental(r, &rental, actions.SalonRentalMoney{Amount: form.Amount, Method: form.Method, Note: form.Note}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pago registrado.")

	return web.Back()
}
