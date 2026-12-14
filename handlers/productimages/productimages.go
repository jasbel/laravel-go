// Package productimages stores a product's photos one request per photo, so an
// upload starts the moment the shutter closes instead of when the form is sent.
package productimages

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/services"
)

const maxPhotos = 6

type PhotoForm struct {
	Photo *web.Upload `json:"photo"`
}

func (f *PhotoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Photo, rules.Required, rules.Image, rules.MaxKB(4096)).Label("la foto"),
	)
}

type PositionForm struct {
	Position int64 `json:"position"`
}

func (f *PositionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Position, rules.Between(0, maxPhotos-1)).Label("la posición"),
	)
}

// photo is what the capture screen needs to show a thumbnail of what it just sent.
type photo struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Position int64  `json:"position"`
	URL      string `json:"url"`
}

func Store(r *web.Request) *web.Response {
	product, err := withPhotos(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(product.Images) >= maxPhotos {
		return web.Abortf(http.StatusConflict, "Un producto puede tener hasta %d fotos.", maxPhotos)
	}

	form, err := r.Validate[PhotoForm]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Photo.Store(r, storage.Use("public"), "products")
	if err != nil {
		return web.Fail(err)
	}

	image := models.ProductImage{ProductID: product.ID, Path: path, Position: int64(len(product.Images))}
	if err := model.Create(r, &image); err != nil {
		storage.Use("public").Delete(r, path)

		return web.Fail(err)
	}

	return web.Created(view(r, image))
}

// Update moves a photo to another position, which is how the capture screen
// picks the cover the storefront shows.
func Update(r *web.Request) *web.Response {
	product, err := withPhotos(r)
	if err != nil {
		return web.Fail(err)
	}

	from, err := indexOfRoutePhoto(r, product)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PositionForm]()
	if err != nil {
		return web.Fail(err)
	}

	moving := product.Images[from]
	to := min(int(form.Position), len(product.Images)-1)

	moved := slices.Insert(slices.Delete(product.Images, from, from+1), to, moving)
	if err := reorder(r, moved); err != nil {
		return web.Fail(err)
	}

	return web.JSON(views(r, moved))
}

func Destroy(r *web.Request) *web.Response {
	product, err := withPhotos(r)
	if err != nil {
		return web.Fail(err)
	}

	found, err := indexOfRoutePhoto(r, product)
	if err != nil {
		return web.Fail(err)
	}
	gone := product.Images[found]

	if err := model.Delete(r, &gone); err != nil {
		return web.Fail(err)
	}
	storage.Use("public").Delete(r, gone.Path)

	if err := reorder(r, slices.Delete(product.Images, found, found+1)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func withPhotos(r *web.Request) (models.Product, error) {
	product, err := model.Query[models.Product]().Scope(models.MainStore).WithQuery("images", models.ImagesInOrder).FromRoute(r, "product")
	if err != nil {
		return product, err
	}
	section := product.Section
	if section == "" {
		section = models.SectionApparel
	}
	if user := models.CurrentUser(r); user != nil && !user.CanAccessSection(section) {
		return product, web.Errorf(http.StatusForbidden, "No tienes permiso para modificar fotos de esta sección.")
	}

	return product, nil
}

func indexOfRoutePhoto(r *web.Request, product models.Product) (int, error) {
	image, err := model.FromRoute[models.ProductImage](r, "image")
	if err != nil {
		return 0, err
	}

	for i := range product.Images {
		if product.Images[i].ID == image.ID {
			return i, nil
		}
	}

	return 0, web.Errorf(http.StatusNotFound, "Esa foto no es de este producto.")
}

// reorder numbers the photos that moved, leaving the rest untouched.
func reorder(ctx context.Context, images []models.ProductImage) error {
	for i := range images {
		if images[i].Position == int64(i) {
			continue
		}

		images[i].Position = int64(i)
		if err := model.Save(ctx, &images[i]); err != nil {
			return fmt.Errorf("renumbering photo %d: %w", images[i].ID, err)
		}
	}

	return nil
}

func view(ctx context.Context, image models.ProductImage) photo {
	return photo{ID: image.ID, Path: image.Path, Position: image.Position, URL: services.Asset(ctx, image.Path)}
}

func views(ctx context.Context, images []models.ProductImage) []photo {
	all := make([]photo, len(images))
	for i, image := range images {
		all[i] = view(ctx, image)
	}

	return all
}
