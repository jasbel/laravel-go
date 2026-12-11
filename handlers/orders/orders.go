package orders

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Status models.OrderStatus `json:"status"`
	// Delivery separa lo que falta llevar al viaje de lo que ya se entregó. Es
	// aparte del estado porque un pedido entregado sigue estando pagado.
	Delivery string `json:"delivery"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("", models.OrderPending, models.OrderPaid, models.OrderCancelled)),
		rule.Field(&f.Delivery, rule.In("", "pending", "done")),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	orders := model.Query[models.Order]().
		When(filters.Status != "", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Delivery == "pending", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("status", models.OrderPaid).WhereNull("delivered_at")
		}).
		When(filters.Delivery == "done", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNotNull("delivered_at")
		})

	found, err := orders.Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Index", inertia.Props{
		"orders":   found,
		"status":   filters.Status,
		"delivery": filters.Delivery,
	})
}

func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WithQuery("items.product.images", models.ImagesInOrder).
		With("payments.reviewed_by").
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{"order": order})
}
