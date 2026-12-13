package perfumeordercancellations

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

	if err := actions.CancelOrder(r, &order); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pedido cancelado y stock liberado.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}
