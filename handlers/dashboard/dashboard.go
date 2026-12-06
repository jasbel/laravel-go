package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	pending, err := model.Query[models.Order]().WhereEq("status", models.OrderPending).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	reviews, err := model.Query[models.Payment]().
		WhereEq("status", models.PaymentReview).
		With("order").
		Oldest("created_at").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	awaitingReview, err := model.Query[models.Payment]().WhereEq("status", models.PaymentReview).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	paid := model.Query[models.Order]().WhereEq("status", models.OrderPaid)
	paidOrders, err := paid.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	paidTotal, err := paid.Sum[numeric.Decimal](r, "total")
	if err != nil {
		return web.Fail(err)
	}

	recent, err := model.Query[models.Order]().Latest("created_at").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"pendingOrders":  pending,
		"awaitingReview": awaitingReview,
		"paidOrders":     paidOrders,
		"paidTotal":      paidTotal,
		"recentOrders":   recent,
		"reviews":        reviews,
	})
}
