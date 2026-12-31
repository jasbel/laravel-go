// Package salonpackages administra el catálogo de paquetes del salón.
package salonpackages

import (
	"context"
	"strings"

	"go.laravel.com/db"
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

type PackageForm struct {
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	BasePrice   numeric.Decimal `json:"base_price"`
	PersonPrice numeric.Decimal `json:"person_price"`
	Active      bool            `json:"active"`
	Public      bool            `json:"public"`
	Image       *web.Upload     `json:"image"`
	Services    []Included      `json:"services"`
	Commissions []Commission    `json:"commissions"`
}

// Included es un servicio del paquete, de la novia o de cada acompañante.
type Included struct {
	ServiceID    int64 `json:"service_id"`
	ForCompanion bool  `json:"for_companion"`
}

// Commission es el monto fijo de una especialista por un servicio del paquete.
type Commission struct {
	ServiceID int64           `json:"service_id"`
	StylistID int64           `json:"stylist_id"`
	Amount    numeric.Decimal `json:"amount"`
}

func (f *PackageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(160)).Label("el nombre del paquete"),
		rule.Field(&f.Description, rules.MaxChars(500)).Label("la descripción"),
		rule.Field(&f.BasePrice, rules.Required).Label("el precio de la novia"),
		rule.Field(&f.Image, rules.Image, rules.MaxKB(4096)).Label("la foto del paquete"),
	)
}

func (f *PackageForm) check() (string, string) {
	if f.BasePrice.Sign() <= 0 {
		return "base_price", "El precio debe ser mayor a cero."
	}
	if f.PersonPrice.Sign() < 0 {
		return "person_price", "El precio por acompañante no puede ser negativo."
	}
	var bride, companion bool
	for _, entry := range f.Services {
		if entry.ServiceID <= 0 {
			return "services", "Elige el servicio."
		}
		if entry.ForCompanion {
			companion = true
		} else {
			bride = true
		}
	}
	if !bride {
		return "services", "Agrega al menos un servicio de la novia."
	}
	if f.PersonPrice.Sign() > 0 && !companion {
		return "services", "Agrega qué incluye cada acompañante."
	}
	for _, commission := range f.Commissions {
		if commission.ServiceID <= 0 || commission.StylistID <= 0 || commission.Amount.Sign() < 0 {
			return "commissions", "Elige servicio, especialista y monto."
		}
	}

	return "", ""
}

func (f *PackageForm) apply(pack *models.SalonPackage) {
	pack.Name = strings.TrimSpace(f.Name)
	pack.Description = nil
	if f.Description != nil && strings.TrimSpace(*f.Description) != "" {
		clean := strings.TrimSpace(*f.Description)
		pack.Description = &clean
	}
	pack.BasePrice = models.Bolivianos(f.BasePrice)
	pack.PersonPrice = models.Bolivianos(f.PersonPrice)
	pack.Active = f.Active
	pack.Public = f.Public
}

type view struct {
	models.SalonPackage
	ImageURL *string `json:"image_url"`
}

func Index(r *web.Request) *web.Response {
	stored, err := model.Query[models.SalonPackage]().With("services", "commissions").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	listed := make([]view, len(stored))
	for i, pack := range stored {
		listed[i] = view{SalonPackage: pack}
		if pack.ImagePath != nil {
			url := services.Asset(r, *pack.ImagePath)
			listed[i].ImageURL = &url
		}
	}

	catalog, err := model.Query[models.SalonService]().WhereEq("active", true).OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Packages/Catalog", inertia.Props{
		"packages": listed,
		"services": catalog,
		"stylists": stylists,
	})
}

func Store(r *web.Request) *web.Response {
	return save(r, models.SalonPackage{}, "Paquete creado.")
}

func Update(r *web.Request) *web.Response {
	pack, err := model.FromRoute[models.SalonPackage](r, "package")
	if err != nil {
		return web.Fail(err)
	}

	return save(r, pack, "Paquete actualizado.")
}

func save(r *web.Request, pack models.SalonPackage, message string) *web.Response {
	form, err := r.Validate[PackageForm]()
	if err != nil {
		return web.Fail(err)
	}
	if field, problem := form.check(); field != "" {
		return web.Invalid(field, problem)
	}

	replaced := pack.ImagePath
	form.apply(&pack)
	if form.Image != nil {
		path, err := form.Image.Store(r, storage.Use("public"), "salon/packages")
		if err != nil {
			return web.Fail(err)
		}
		pack.ImagePath = &path
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if pack.ID == 0 {
			if err := model.Create(ctx, &pack); err != nil {
				return err
			}
		} else if err := model.Save(ctx, &pack); err != nil {
			return err
		}

		return saveContents(ctx, pack.ID, &form)
	})
	if err != nil {
		if form.Image != nil {
			storage.Use("public").Delete(r, *pack.ImagePath)
		}

		return web.Fail(err)
	}
	if form.Image != nil && replaced != nil {
		storage.Use("public").Delete(r, *replaced)
	}

	inertia.Flash(r, "toast", message)

	return web.RedirectRoute("salon.packages.catalog")
}

// saveContents reemplaza los servicios y los montos fijos del paquete.
func saveContents(ctx context.Context, packageID int64, form *PackageForm) error {
	if _, err := model.Query[models.SalonPackageService]().WhereEq("package_id", packageID).Delete(ctx); err != nil {
		return err
	}
	if _, err := model.Query[models.SalonPackageCommission]().WhereEq("package_id", packageID).Delete(ctx); err != nil {
		return err
	}
	for _, entry := range form.Services {
		if err := model.Create(ctx, &models.SalonPackageService{
			PackageID:    packageID,
			ServiceID:    entry.ServiceID,
			ForCompanion: entry.ForCompanion,
		}); err != nil {
			return err
		}
	}
	for _, commission := range form.Commissions {
		if err := model.Create(ctx, &models.SalonPackageCommission{
			PackageID: packageID,
			ServiceID: commission.ServiceID,
			StylistID: commission.StylistID,
			Amount:    models.Bolivianos(commission.Amount),
		}); err != nil {
			return err
		}
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	pack, err := model.FromRoute[models.SalonPackage](r, "package")
	if err != nil {
		return web.Fail(err)
	}
	// Las reservas guardan copia del nombre, los precios y las líneas.
	if err := model.Delete(r, &pack); err != nil {
		return web.Fail(err)
	}
	if pack.ImagePath != nil {
		storage.Use("public").Delete(r, *pack.ImagePath)
	}

	inertia.Flash(r, "toast", "Paquete eliminado.")

	return web.RedirectRoute("salon.packages.catalog")
}
