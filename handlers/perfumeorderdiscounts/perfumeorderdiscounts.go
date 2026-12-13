// Package perfumeorderdiscounts aplica una rebaja acordada a un pedido de
// perfumería que todavía tiene saldo pendiente.
package perfumeorderdiscounts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type DiscountForm struct {
	NewTotal numeric.Decimal `json:"new_total"`
	Note     *string         `json:"note"`
}

func (f *DiscountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NewTotal, rules.Required, rules.AtLeast(1)).Label("el nuevo total").Invalid("Escribe un monto válido."),
		rule.Field(&f.Note, rules.MaxChars(300)).Label("la nota del acuerdo"),
	)
}

func Store(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "order")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DiscountForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ApplyOrderDiscount(r, &order, models.CurrentUser(r), form.NewTotal, form.Note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Rebaja acordada aplicada al pedido.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}
