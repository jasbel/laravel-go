// Package perfumesettings administra los ajustes propios de perfumería:
// el WhatsApp de tu esposa, ciudades de entrega personal (Cochabamba por ahora),
// pago contra entrega y vigencia de los acuerdos de rebaja.
package perfumesettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type SettingsForm struct {
	SellerName      string   `json:"seller_name"`
	WhatsApp        string   `json:"whatsapp"`
	AllowedCities   []string `json:"allowed_cities"`
	AllowOnDelivery bool     `json:"allow_on_delivery"`
	AgreementHours  int64    `json:"agreement_hours"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SellerName, rules.Required, rules.MaxChars(80)).Label("el nombre de la sección"),
		rule.Field(&f.WhatsApp, rules.MaxChars(20)).Label("el WhatsApp"),
		rule.Field(&f.AllowedCities, rules.Required, rule.Each(rules.OneOf(models.Cities...))).Label("las ciudades de entrega"),
		rule.Field(&f.AgreementHours, rules.Required, rules.Between(1, 720)).Label("las horas de vigencia").Invalid("Escribe un número entre 1 y 720 horas."),
	)
}

func Index(r *web.Request) *web.Response {
	stored, err := models.LoadPerfumeSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	options, err := model.Query[models.DeliveryOption]().
		WhereEq("is_personal", true).
		WhereNotNull("city").
		OrderBy("city").
		OrderBy("position").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var deliveryOptions []models.DeliveryOption
	for _, opt := range options {
		if opt.Section == nil || *opt.Section == models.SectionPerfumes {
			deliveryOptions = append(deliveryOptions, opt)
		}
	}

	return inertia.Render("Perfumes/Settings/Index", inertia.Props{
		"settings":        stored,
		"cities":          models.Cities,
		"deliveryOptions": deliveryOptions,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	wa := models.NormalizePhone(form.WhatsApp)
	if form.WhatsApp != "" && len(wa) != 8 {
		return web.Invalid("whatsapp", "Escribe un número de WhatsApp válido de 8 dígitos (por ejemplo 70712345).")
	}

	err = models.SavePerfumeSettings(r, models.PerfumeSettings{
		SellerName:      form.SellerName,
		WhatsApp:        wa,
		AllowedCities:   form.AllowedCities,
		AllowOnDelivery: form.AllowOnDelivery,
		AgreementHours:  form.AgreementHours,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ajustes de perfumería guardados.")

	return web.RedirectRoute("perfumes.settings.index")
}
