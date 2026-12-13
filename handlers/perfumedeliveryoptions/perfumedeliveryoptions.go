// Package perfumedeliveryoptions permite administrar puntos de entrega personal
// propios de la sección de perfumería (Cochabamba).
package perfumedeliveryoptions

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
	City        string  `json:"city"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Position    int64   `json:"position"`
	Active      bool    `json:"active"`
}

func (f *OptionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.City, rules.Required, rules.OneOf(models.Cities...)).Label("la ciudad"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(120)).Label("el punto de entrega"),
		rule.Field(&f.Description, rules.MaxChars(300)).Label("el detalle"),
		rule.Field(&f.Position, rules.Between(0, 999)).Label("el orden"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[OptionForm]()
	if err != nil {
		return web.Fail(err)
	}

	section := models.SectionPerfumes
	city := strings.TrimSpace(form.City)
	option := models.DeliveryOption{
		Section:     &section,
		City:        &city,
		Name:        strings.TrimSpace(form.Name),
		Description: trimmed(form.Description),
		Position:    form.Position,
		IsPersonal:  true,
		Active:      form.Active,
	}
	if err := model.Create(r, &option); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Punto de entrega personal agregado.")

	return web.RedirectRoute("perfumes.settings.index")
}

func Destroy(r *web.Request) *web.Response {
	option, err := model.Query[models.DeliveryOption]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "deliveryoption")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &option); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Punto de entrega eliminado.")

	return web.RedirectRoute("perfumes.settings.index")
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
