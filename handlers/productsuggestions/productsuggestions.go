// Package productsuggestions reads a product's photo with the vision model, so
// an administrator picks a name and a description instead of typing them.
package productsuggestions

import (
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/vision"
)

func Store(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().WithQuery("images", models.ImagesInOrder).FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	cover := product.Cover()
	if cover == nil {
		return web.Abortf(http.StatusConflict, "Saca una foto antes de pedir una sugerencia.")
	}

	kept, err := model.Query[models.ProductSuggestion]().
		WhereEq("product_id", product.ID).
		WhereEq("image_path", cover.Path).
		Latest("id").
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(kept) > 0 {
		return web.JSON(kept[0])
	}

	reader := services.From(r).Vision
	if reader == nil {
		return web.Abortf(http.StatusConflict, "El asistente de fotos no está configurado.")
	}

	catQuery := model.Query[models.Category]().Scope(models.ApparelCategories)
	switch {
	case product.IsToy():
		catQuery = model.Query[models.Category]().Scope(models.ToyCategories)
	case product.IsBazar():
		catQuery = model.Query[models.Category]().Scope(models.BazarCategories)
	}
	categories, err := catQuery.OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	photo, err := storage.Use("public").Get(r, cover.Path)
	if err != nil {
		return web.Fail(err)
	}

	read, err := reader.Describe(r, vision.Photo{
		Bytes: photo,
		Mime:  mime.TypeByExtension(filepath.Ext(cover.Path)),
	}, names(categories))
	if err != nil {
		return web.Fail(err)
	}
	if read.Name == "" && read.Description == "" {
		if product.SellsByUnit() {
			return web.Abortf(http.StatusConflict, "El asistente no reconoció un producto en la foto. Escribe el nombre a mano.")
		}

		return web.Abortf(http.StatusConflict, "El asistente no reconoció una prenda en la foto. Escribe el nombre a mano.")
	}

	suggestion := models.ProductSuggestion{
		ProductID:   product.ID,
		ImagePath:   cover.Path,
		Name:        clamp(read.Name, 255),
		Description: clamp(read.Description, 5000),
		Color:       clamp(read.Color, 60),
		CategoryID:  matching(categories, read.Category),
		CreatedAt:   date.Now(r),
	}
	if err := model.Create(r, &suggestion); err != nil {
		return web.Fail(err)
	}

	return web.Created(suggestion)
}

func names(categories []models.Category) []string {
	all := make([]string, len(categories))
	for i, category := range categories {
		all[i] = category.Name
	}

	return all
}

// matching finds the category the model named, which it may have invented.
func matching(categories []models.Category, name string) *int64 {
	for i := range categories {
		if strings.EqualFold(categories[i].Name, name) {
			return &categories[i].ID
		}
	}

	return nil
}

func clamp(text string, chars int) string {
	letters := []rune(text)
	if len(letters) <= chars {
		return text
	}

	return strings.TrimSpace(string(letters[:chars]))
}
