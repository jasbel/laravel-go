// Package salonrentalitems administra lo que el salón alquila.
package salonrentalitems

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/salonrentals"
	"app/models"
	"app/rules"
)

type ItemForm struct {
	Name        string          `json:"name"`
	Category    string          `json:"category"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	Deposit     numeric.Decimal `json:"deposit"`
	Units       int64           `json:"units"`
	Active      bool            `json:"active"`
	Image       *web.Upload     `json:"image"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(160)).Label("el nombre"),
		rule.Field(&f.Category, rules.Required, rules.MaxChars(60)).Label("la categoría"),
		rule.Field(&f.Description, rules.MaxChars(500)).Label("la descripción"),
		rule.Field(&f.Price, rules.Required).Label("el precio"),
		rule.Field(&f.Units, rules.Required, rules.Between(1, 999)).Label("las unidades"),
		rule.Field(&f.Image, rules.Image, rules.MaxKB(4096)).Label("la foto"),
	)
}

func (f *ItemForm) check() (string, string) {
	if f.Price.Sign() <= 0 {
		return "price", "El precio debe ser mayor a cero."
	}
	if f.Deposit.Sign() < 0 {
		return "deposit", "La garantía no puede ser negativa."
	}

	return "", ""
}

func (f *ItemForm) apply(item *models.SalonRentalItem) {
	item.Name = strings.TrimSpace(f.Name)
	item.Category = strings.TrimSpace(f.Category)
	item.Description = nil
	if f.Description != nil && strings.TrimSpace(*f.Description) != "" {
		clean := strings.TrimSpace(*f.Description)
		item.Description = &clean
	}
	item.Price = models.Bolivianos(f.Price)
	item.Deposit = models.Bolivianos(f.Deposit)
	item.Units = f.Units
	item.Active = f.Active
}

func Index(r *web.Request) *web.Response {
	stored, err := model.Query[models.SalonRentalItem]().OrderByDesc("active").OrderBy("category").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Rentals/Items", inertia.Props{
		"items":      salonrentals.Items(r, stored),
		"categories": models.SalonRentalCategories,
	})
}

func Store(r *web.Request) *web.Response {
	return save(r, models.SalonRentalItem{}, "Agregado al catálogo.")
}

func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.SalonRentalItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	return save(r, item, "Cambios guardados.")
}

func save(r *web.Request, item models.SalonRentalItem, message string) *web.Response {
	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, problem := form.check(); field != "" {
		return web.Invalid(field, problem)
	}

	replaced := item.ImagePath
	form.apply(&item)
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "salon/rentals")
		if err != nil {
			return web.Fail(err)
		}
		item.ImagePath = &path
	}

	if item.ID == 0 {
		err = model.Create(r, &item)
	} else {
		err = model.Save(r, &item)
	}
	if err != nil {
		if form.Image != nil {
			storage.Use("public").Delete(r, *item.ImagePath)
		}

		return web.Fail(err)
	}
	if form.Image != nil && replaced != nil {
		storage.Use("public").Delete(r, *replaced)
	}

	inertia.Flash(r, "toast", message)

	return web.RedirectRoute("salon.rental-items.index")
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.SalonRentalItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	// Los alquileres guardan copia del nombre y del precio.
	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	if item.ImagePath != nil {
		storage.Use("public").Delete(r, *item.ImagePath)
	}

	inertia.Flash(r, "toast", "Eliminado del catálogo.")

	return web.RedirectRoute("salon.rental-items.index")
}
