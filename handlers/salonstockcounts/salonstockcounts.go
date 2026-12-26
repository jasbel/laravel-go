// Package salonstockcounts corrige el stock con lo que se contó en el estante.
// Es de la administradora: un ajuste puede tapar un faltante.
package salonstockcounts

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

type CountForm struct {
	Counted numeric.Decimal `json:"counted"`
	Note    string          `json:"note"`
}

func (f *CountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rules.Required, rules.MaxChars(255)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.SalonProduct](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CountForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AdjustSalonStock(r, &product, form.Counted, form.Note, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Stock de "+product.Label()+" ajustado.")

	return web.Back()
}
