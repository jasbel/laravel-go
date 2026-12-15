// Package salonservices administra el catálogo del salón: qué se hace, cuánto
// dura, cuánto cuesta y qué seña pide para reservarlo por internet.
package salonservices

import (
	"context"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/services"
)

type ServiceForm struct {
	Name                  string           `json:"name"`
	Category              string           `json:"category"`
	Description           *string          `json:"description"`
	DurationMinutes       int64            `json:"duration_minutes"`
	Price                 numeric.Decimal  `json:"price"`
	DepositAmount         numeric.Decimal  `json:"deposit_amount"`
	MaterialCost          numeric.Decimal  `json:"material_cost"`
	DefaultCommissionRate *numeric.Decimal `json:"default_commission_rate"`
	Active                bool             `json:"active"`
	Public                bool             `json:"public"`
	SortOrder             int64            `json:"sort_order"`
	Image                 *web.Upload      `json:"image"`
}

func (f *ServiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(160)).Label("el nombre del servicio"),
		rule.Field(&f.Category, rules.Required, rules.OneOf(models.SalonServiceCategories...)).Label("la categoría"),
		rule.Field(&f.Description, rules.MaxChars(500)).Label("la descripción"),
		rule.Field(&f.DurationMinutes, rules.Required, rules.Between(5, 600)).Label("la duración"),
		rule.Field(&f.Price, rules.Required).Label("el precio"),
		rule.Field(&f.SortOrder, rules.Between(0, 999)).Label("el orden"),
		rule.Field(&f.Image, rules.Image, rules.MaxKB(4096)).Label("la foto del servicio"),
	)
}

// check son las reglas entre campos: una seña no puede pasar del precio, y un
// porcentaje de comisión vive entre 0 y 100.
func (f *ServiceForm) check() (string, string) {
	if f.Price.Sign() <= 0 {
		return "price", "El precio debe ser mayor a cero."
	}
	if f.DepositAmount.Sign() < 0 || f.MaterialCost.Sign() < 0 {
		return "deposit_amount", "Los montos no pueden ser negativos."
	}
	if f.DepositAmount.Cmp(f.Price) > 0 {
		return "deposit_amount", "La seña no puede ser mayor al precio del servicio."
	}
	if f.DefaultCommissionRate != nil {
		if f.DefaultCommissionRate.Sign() < 0 || f.DefaultCommissionRate.Cmp(numeric.FromInt(100)) > 0 {
			return "default_commission_rate", "El porcentaje de comisión debe estar entre 0 y 100."
		}
	}

	return "", ""
}

func (f *ServiceForm) apply(service *models.SalonService) {
	service.Name = strings.TrimSpace(f.Name)
	service.Category = f.Category
	service.Description = trimmed(f.Description)
	service.DurationMinutes = f.DurationMinutes
	service.Price = models.Bolivianos(f.Price)
	service.DepositAmount = models.Bolivianos(f.DepositAmount)
	service.MaterialCost = models.Bolivianos(f.MaterialCost)
	service.DefaultCommissionRate = f.DefaultCommissionRate
	service.Active = f.Active
	service.Public = f.Public
	service.SortOrder = f.SortOrder
}

// view es el servicio como lo lee la pantalla, con la dirección de su foto.
type view struct {
	models.SalonService
	ImageURL *string `json:"image_url"`
}

func Index(r *web.Request) *web.Response {
	stored, err := model.Query[models.SalonService]().
		OrderBy("sort_order").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	listed := make([]view, len(stored))
	for i, service := range stored {
		listed[i] = view{SalonService: service, ImageURL: imageURL(r, service)}
	}

	return inertia.Render("Salon/Services/Index", inertia.Props{
		"services":   listed,
		"categories": models.SalonServiceCategories,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ServiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.check(); field != "" {
		return web.Invalid(field, message)
	}

	var service models.SalonService
	form.apply(&service)

	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "salon/services")
		if err != nil {
			return web.Fail(err)
		}
		service.ImagePath = &path
	}

	if err := model.Create(r, &service); err != nil {
		discard(r, service.ImagePath)

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Servicio creado.")

	return web.RedirectRoute("salon.services.index")
}

func Update(r *web.Request) *web.Response {
	service, err := model.FromRoute[models.SalonService](r, "service")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ServiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, message := form.check(); field != "" {
		return web.Invalid(field, message)
	}

	replaced := service.ImagePath
	form.apply(&service)

	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "salon/services")
		if err != nil {
			return web.Fail(err)
		}
		service.ImagePath = &path
	}

	if err := model.Save(r, &service); err != nil {
		if form.Image != nil {
			discard(r, service.ImagePath)
		}

		return web.Fail(err)
	}
	if form.Image != nil {
		discard(r, replaced)
	}

	inertia.Flash(r, "toast", "Servicio actualizado.")

	return web.RedirectRoute("salon.services.index")
}

func Destroy(r *web.Request) *web.Response {
	service, err := model.FromRoute[models.SalonService](r, "service")
	if err != nil {
		return web.Fail(err)
	}

	// Las citas guardan copia del nombre y del precio, así que borrar un servicio
	// no deshace el historial: las líneas quedan con su service_id en nulo.
	if err := model.Delete(r, &service); err != nil {
		return web.Fail(err)
	}
	discard(r, service.ImagePath)

	inertia.Flash(r, "toast", "Servicio eliminado.")

	return web.RedirectRoute("salon.services.index")
}

func imageURL(ctx context.Context, service models.SalonService) *string {
	if service.ImagePath == nil {
		return nil
	}
	url := services.Asset(ctx, *service.ImagePath)

	return &url
}

func discard(ctx context.Context, path *string) {
	if path != nil {
		storage.Use("public").Delete(ctx, *path)
	}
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
