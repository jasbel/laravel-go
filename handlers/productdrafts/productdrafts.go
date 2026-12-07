// Package productdrafts opens the capture screen and keeps the draft an
// administrator fills in from their phone, one field at a time.
package productdrafts

import (
	"context"
	"net/http"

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

// DraftForm is what the capture screen saves while an administrator types, so a
// closed tab or a lost signal doesn't take the work with it. Every field is
// optional, because the screen sends only what changed.
type DraftForm struct {
	Name        validation.Sometimes[string]          `json:"name"`
	CategoryID  validation.Sometimes[int64]           `json:"category_id"`
	Description validation.Sometimes[*string]         `json:"description"`
	Price       validation.Sometimes[numeric.Decimal] `json:"price"`
}

func (f *DraftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.CategoryID, rule.Message(model.Exists[models.Category](), "Elige una categoría.")).
			Label("la categoría").
			Invalid("Elige una categoría."),
		rule.Field(&f.Description, rules.MaxChars(5000)).Label("la descripción"),
		rule.Field(&f.Price, rules.AtLeast(0)).Label("el precio").Invalid("Escribe un precio válido, por ejemplo 149.90."),
	)
}

func Create(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	presets, err := model.Query[models.ProductPreset]().Scope(models.PresetsInOrder).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	last, err := lastPublished(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Products/Capture", inertia.Props{
		"categories": categories,
		"presets":    presets,
		"last":       last,
		"assistant":  services.From(r).Vision != nil,
	})
}

func Store(r *web.Request) *web.Response {
	category, err := startingCategory(r)
	if err != nil {
		return web.Fail(err)
	}
	if category == nil {
		return web.Abortf(http.StatusConflict, "Crea una categoría antes de agregar productos.")
	}

	draft := models.Product{
		CategoryID: *category,
		Name:       "Borrador",
		Price:      numeric.MustParse("0"),
		Status:     models.ProductDraft,
	}
	if err := model.Create(r, &draft); err != nil {
		return web.Fail(err)
	}

	return web.Created(draft)
}

func Update(r *web.Request) *web.Response {
	draft, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DraftForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":        form.Name,
		"category_id": form.CategoryID,
		"description": form.Description,
	}
	if price, sent := form.Price.Get(); sent {
		values["price"] = price.Round(2)
	}

	if err := model.Update(r, &draft, values); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	draft, err := fromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &draft); err != nil {
		return web.Fail(err)
	}
	for _, image := range draft.Images {
		storage.Use("public").Delete(r, image.Path)
	}

	return web.NoContent()
}

// fromRoute finds the draft the URL names, and leaves published products alone.
func fromRoute(r *web.Request) (models.Product, error) {
	draft, err := model.Query[models.Product]().With("images").FromRoute(r, "product")
	if err != nil {
		return draft, err
	}
	if !draft.IsDraft() {
		return draft, web.Errorf(http.StatusNotFound, "Ese producto ya está publicado.")
	}

	return draft, nil
}

// startingCategory is the category a new draft opens with: the one the last
// product used, or the first of the store. It is nil when the store has none.
func startingCategory(ctx context.Context) (*int64, error) {
	recent, err := model.Query[models.Product]().Latest("id").Limit(1).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(recent) > 0 {
		return &recent[0].CategoryID, nil
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Limit(1).Get(ctx)
	if err != nil || len(categories) == 0 {
		return nil, err
	}

	return &categories[0].ID, nil
}

// lastPublished is the product the capture screen copies its defaults from.
func lastPublished(ctx context.Context) (*models.Product, error) {
	recent, err := model.Query[models.Product]().
		Scope(models.OnSale).
		WithQuery("variants", func(q *model.Builder[models.ProductVariant]) *model.Builder[models.ProductVariant] {
			return q.OrderBy("id")
		}).
		Latest("id").
		Limit(1).
		Get(ctx)
	if err != nil || len(recent) == 0 {
		return nil, err
	}

	return &recent[0], nil
}
