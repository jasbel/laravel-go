// Package deliveryoptions administra desde el backoffice las opciones fijas de
// entrega por ciudad (puntos de retiro, envío por correo o empresas locales).
package deliveryoptions

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type OptionForm struct {
	City        *string `json:"city"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Position    int64   `json:"position"`
	Active      bool    `json:"active"`
}

func (f *OptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.City, rules.OneOf(models.Cities...)).Label("la ciudad"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(120)).Label("el nombre"),
		rule.Field(&f.Description, rules.MaxChars(300)).Label("el detalle"),
		rule.Field(&f.Position, rules.Between(0, 999)).Label("el orden").Invalid("Escribe un número entre 0 y 999."),
	)
}

func (f *OptionForm) apply(option *models.DeliveryOption) {
	option.City = trimmed(f.City)
	option.Name = strings.TrimSpace(f.Name)
	option.Description = trimmed(f.Description)
	option.Position = f.Position
	option.Active = f.Active
}

func Index(r *web.Request) *web.Response {
	options, err := model.Query[models.DeliveryOption]().
		OrderByRaw("CASE WHEN city IS NULL THEN 1 ELSE 0 END").
		OrderBy("city").
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("DeliveryOptions/Index", inertia.Props{
		"options": options,
		"cities":  models.Cities,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[OptionForm]()
	if err != nil {
		return web.Fail(err)
	}

	var option models.DeliveryOption
	form.apply(&option)
	if err := model.Create(r, &option); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Opción de entrega creada.")

	return web.RedirectRoute("deliveryoptions.index")
}

func Update(r *web.Request) *web.Response {
	option, err := model.FromRoute[models.DeliveryOption](r, "deliveryoption")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[OptionForm]()
	if err != nil {
		return web.Fail(err)
	}

	form.apply(&option)
	if err := model.Save(r, &option); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Opción de entrega actualizada.")

	return web.RedirectRoute("deliveryoptions.index")
}

func Destroy(r *web.Request) *web.Response {
	option, err := model.FromRoute[models.DeliveryOption](r, "deliveryoption")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &option); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Opción de entrega eliminada.")

	return web.RedirectRoute("deliveryoptions.index")
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}
