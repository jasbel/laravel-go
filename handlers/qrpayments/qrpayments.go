package qrpayments

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/storefront"
)

// AskQR es el cobro que el cliente quiere escanear. Amount es cuánto va a
// abonar; vacío pide el saldo completo.
type AskQR struct {
	Amount *numeric.Decimal `json:"amount"`
}

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AskQR]()
	if err != nil {
		return web.Fail(err)
	}

	payment, created, err := actions.CreateQR(r, &order, form.Amount)
	if err != nil {
		return web.Fail(err)
	}

	if created {
		return web.Created(storefront.NewPayment(payment))
	}

	return web.JSON(storefront.NewPayment(payment))
}
