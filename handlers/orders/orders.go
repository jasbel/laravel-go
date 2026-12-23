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
	// Balance separa lo que falta cobrar de lo que ya está cobrado: los clientes
	// pagan por partes, así que un pedido entregado puede seguir debiendo.
	Balance string `json:"balance"`
	// Phone son los pedidos de un cliente, que es como el registro de deudas
	// enlaza a lo que le falta pagar.
	Phone string `json:"phone"`
	// Shop son los pedidos hechos en la tienda de una marca; "none", los de la
	// tienda general.
	Shop string `json:"shop"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("", models.OrderPending, models.OrderPaid, models.OrderCancelled)),
		rule.Field(&f.Delivery, rule.In("", "pending", "done")),
		rule.Field(&f.Balance, rule.In("", "with", "without")),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Shop, rule.Max(20)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	orders := model.Query[models.Order]().
		Scope(models.MainStoreOrders).
		When(filters.Status != "", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("status", filters.Status)
		}).
		// La lista del viaje es lo que ya tiene plata encima y falta llevar: el
		// cliente que abonó una parte recibe su pedido y paga el saldo después.
		When(filters.Delivery == "pending", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNe("status", models.OrderCancelled).WhereRaw("paid_amount > 0").WhereNull("delivered_at")
		}).
		When(filters.Delivery == "done", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNotNull("delivered_at")
		}).
		When(filters.Balance == "with", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNe("status", models.OrderCancelled).WhereRaw("total > paid_amount")
		}).
		When(filters.Balance == "without", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereRaw("total <= paid_amount")
		}).
		When(filters.Phone != "", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("customer_phone", models.NormalizePhone(filters.Phone))
		}).
		When(filters.Shop == "none", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNull("shop_id")
		}).
		When(filters.Shop != "" && filters.Shop != "none", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereEq("shop_id", filters.Shop)
		})

	found, err := orders.With("shop").Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	shops, err := model.Query[models.Shop]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Index", inertia.Props{
		"orders":   found,
		"status":   filters.Status,
		"delivery": filters.Delivery,
		"balance":  filters.Balance,
		"phone":    filters.Phone,
		"shop":     filters.Shop,
		"shops":    shops,
	})
}

func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		Scope(models.MainStoreOrders).
		WithQuery("items.product.images", models.ImagesInOrder).
		With("payments.reviewed_by", "payments.payment_method", "shop").
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	// Las formas de pago son las de la tienda: en un abono cobrado a mano dicen
	// a qué cuenta entró la plata.
	methods, err := model.Query[models.PaymentMethod]().WhereEq("active", true).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{
		"order":          order,
		"paymentMethods": methods,
	})
}
