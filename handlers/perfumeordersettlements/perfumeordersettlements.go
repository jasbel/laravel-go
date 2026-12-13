// Package perfumeordersettlements cobra en persona y entrega un pedido de
// perfumería en un solo paso.
package perfumeordersettlements

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type SettleForm struct {
	PaymentMethodID *int64  `json:"payment_method_id"`
	Note            *string `json:"note"`
}

func (f *SettleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethodID, rule.Message(model.Exists[models.PaymentMethod](), "Elige una forma de pago válida.")),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SettleForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SettleOnDelivery(r, &order, models.CurrentUser(r), form.PaymentMethodID, form.Note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pedido cobrado y marcado como entregado.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}
