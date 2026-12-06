package qrpayments

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/storefront"
)

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	payment, created, err := actions.CreateQR(r, &order)
	if err != nil {
		return web.Fail(err)
	}

	if created {
		return web.Created(storefront.NewPayment(payment))
	}

	return web.JSON(storefront.NewPayment(payment))
}
