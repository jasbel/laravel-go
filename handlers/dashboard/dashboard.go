package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/backoffice"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if backoffice.OnSalonHost(r) {
		return web.RedirectRoute("salon.dashboard")
	}

	if user := models.CurrentUser(r); user != nil {
		if user.IsPerfumesOnly() {
			return web.RedirectRoute("perfumes.dashboard")
		}
		if user.IsSalonOnly() {
			return web.RedirectRoute("salon.dashboard")
		}
		if scoped := user.ScopedMainSection(); scoped != "" {
			return web.Redirect("/products?section=" + string(scoped))
		}
	}

	pending, err := model.Query[models.Order]().Scope(models.MainStoreOrders).WhereEq("status", models.OrderPending).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	apparelOrders := model.Query[models.Order]().Scope(models.MainStoreOrders).Select("id")
	reviews, err := model.Query[models.Payment]().
		WhereEq("status", models.PaymentReview).
		WhereIn("order_id", apparelOrders).
		With("order").
		Oldest("created_at").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	awaitingReview, err := model.Query[models.Payment]().
		WhereEq("status", models.PaymentReview).
		WhereIn("order_id", apparelOrders).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	// Lo cobrado es la suma de los abonos, no el total de los pedidos pagados:
	// los clientes pagan por partes, así que casi siempre hay plata cobrada en
	// pedidos que todavía deben.
	paidTotal, err := model.Query[models.Order]().
		Scope(models.MainStoreOrders).
		WhereNe("status", models.OrderCancelled).
		Sum[numeric.Decimal](r, "paid_amount")
	if err != nil {
		return web.Fail(err)
	}

	owing, err := actions.Debts(r)
	if err != nil {
		return web.Fail(err)
	}
	owed := numeric.Decimal{}
	for _, debt := range owing {
		owed = owed.Add(debt.Balance)
	}

	recent, err := model.Query[models.Order]().Scope(models.MainStoreOrders).Latest("created_at").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"pendingOrders":  pending,
		"awaitingReview": awaitingReview,
		"paidTotal":      models.Bolivianos(paidTotal),
		"owedTotal":      models.Bolivianos(owed),
		"owingCustomers": len(owing),
		"recentOrders":   recent,
		"reviews":        reviews,
	})
}
