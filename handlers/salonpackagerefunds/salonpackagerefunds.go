// Package salonpackagerefunds devuelve plata de un paquete cancelado.
package salonpackagerefunds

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
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[MoneyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.RefundSalonPackage(r, &booking, actions.SalonPackageMoney{Amount: form.Amount, Method: form.Method, Note: form.Note}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Devolución registrada en la caja de hoy.")

	return web.Back()
}
