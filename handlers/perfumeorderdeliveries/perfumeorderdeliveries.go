package perfumeorderdeliveries

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MarkDelivered(r, &order); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Entrega personal registrada.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}

func Destroy(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UndoDelivery(r, &order); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "El pedido volvió a pendientes de entrega.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}
