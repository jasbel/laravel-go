// Package perfumeorders lista y detalla los pedidos exclusivos de la sección de
// perfumería (entrega personal en Cochabamba, acuerdos y pago contra entrega).
package perfumeorders

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Status      models.OrderStatus `json:"status"`
	Delivery    string             `json:"delivery"`
	PaymentMode models.PaymentMode `json:"payment_mode"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("", models.OrderPending, models.OrderPaid, models.OrderCancelled)),
		rule.Field(&f.Delivery, rule.In("", "pending", "done")),
		rule.Field(&f.PaymentMode, rule.In(models.PaymentMode(""), models.PaymentModePrepaid, models.PaymentModeOnDelivery)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	orders := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		When(filters.Status != "", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("status", filters.Status)
		}).
		When(filters.Delivery == "pending", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNe("status", models.OrderCancelled).WhereNull("delivered_at")
		}).
		When(filters.Delivery == "done", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNotNull("delivered_at")
		}).
		When(filters.PaymentMode != "", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("payment_mode", filters.PaymentMode)
		})

	found, err := orders.Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Orders/Index", inertia.Props{
		"orders":      found,
		"status":      filters.Status,
		"delivery":    filters.Delivery,
		"paymentMode": filters.PaymentMode,
	})
}

func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		WithQuery("items.product.images", models.ImagesInOrder).
		With("payments.reviewed_by", "payments.payment_method", "price_agreement").
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	methods, err := model.Query[models.PaymentMethod]().WhereEq("active", true).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Orders/Show", inertia.Props{
		"order":          order,
		"paymentMethods": methods,
	})
}
