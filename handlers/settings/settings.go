// Package settings son los ajustes de cobranza que la tienda cambia sin pasar
// por un despliegue, como el anticipo que pide para reservar un pedido.
package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

func Index(r *web.Request) *web.Response {
	stored, err := models.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Index", inertia.Props{"settings": stored})
}

type SaveSettings struct {
	MinDepositPercent int64 `json:"min_deposit_percent"`
}

func (f *SaveSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MinDepositPercent, rules.Between(0, 100)).Label("el anticipo mínimo"),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SaveSettings]()
	if err != nil {
		return web.Fail(err)
	}

	if err := models.SaveSettings(r, models.StoreSettings{MinDepositPercent: form.MinDepositPercent}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ajustes guardados.")

	return web.RedirectRoute("settings.index")
}
