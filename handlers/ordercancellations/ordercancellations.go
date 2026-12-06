package ordercancellations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CancelOrder(r, &order); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pedido cancelado: el stock volvió a estar disponible.")

	return web.RedirectRoute("orders.show", "order", &order)
}
