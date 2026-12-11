// Package orderdeliveries anota la entrega de un pedido, que es en persona y
// por eso nadie más que la tienda puede confirmarla.
package orderdeliveries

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

	if err := actions.MarkDelivered(r, &order); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pedido entregado: ya no aparece en los que faltan llevar.")

	return web.RedirectRoute("orders.show", "order", &order)
}

func Destroy(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UndoDelivery(r, &order); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Entrega deshecha: el pedido volvió a los que faltan llevar.")

	return web.RedirectRoute("orders.show", "order", &order)
}
