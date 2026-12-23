// Package productdrafts opens the capture screen and keeps the draft an
// administrator fills in from their phone, one field at a time.
package productdrafts

import (
	"context"
	"net/http"
	"strconv"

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
	ShopID      validation.Sometimes[*int64]          `json:"shop_id"`
	Condition   validation.Sometimes[*string]         `json:"condition"`
	Description validation.Sometimes[*string]         `json:"description"`
	Price       validation.Sometimes[numeric.Decimal] `json:"price"`
	DozenPrice  validation.Sometimes[numeric.Decimal] `json:"dozen_price"`
}

func (f *DraftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.CategoryID, rule.Message(model.Exists[models.Category](), "Elige una categoría.")).
			Label("la categoría").
			Invalid("Elige una categoría."),
		rule.Field(&f.ShopID, rule.Message(model.Exists[models.Shop](), "Elige una marca.")).Label("la marca"),
		rule.Field(&f.Condition, rules.OneOf(models.ValidProductConditions...)).Label("el estado"),
		rule.Field(&f.Description, rules.MaxChars(5000)).Label("la descripción"),
		rule.Field(&f.Price, rules.AtLeast(0)).Label("el precio").Invalid("Escribe un precio válido, por ejemplo 149.90."),
		rule.Field(&f.DozenPrice, rules.AtLeast(0)).Label("el precio por docena").Invalid("Escribe un precio válido, por ejemplo 500.00."),
	)
}

// ResumeQuery names a draft left halfway through, so the capture screen reopens
// it instead of starting another product.
type ResumeQuery struct {
	Product string `json:"product"`
	Section string `json:"section"`
}

func (f *ResumeQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Product, rule.DigitsBetween(1, 18)),
		rule.Field(&f.Section, rule.In("", string(models.SectionApparel), string(models.SectionToys), string(models.SectionBazar))),
	)
}

type StartDraftForm struct {
	Section models.StoreSection `json:"section"`
}

func (f *StartDraftForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Section, rule.In(models.StoreSection(""), models.SectionApparel, models.SectionToys, models.SectionBazar)).Label("la sección"),
	)
}

func Create(r *web.Request) *web.Response {
	// The query parser drops a value it cannot read; here that means "no such draft".
	asked := r.URL.Query().Get("product")
	query := ResumeQuery{}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	if asked != "" && query.Product == "" {
		return web.Abort(http.StatusNotFound)
	}

	if query.Product != "" {
		draft, err := openDraft(r, query.Product)
		if err != nil {
			return web.Fail(err)
		}
		section := draft.Section
		if section == "" {
			section = models.SectionApparel
		}
		if user := models.CurrentUser(r); user != nil && !user.CanAccessSection(section) {
			return web.Abort(http.StatusForbidden)
		}
		props, err := captureProps(r, section)
		if err != nil {
			return web.Fail(err)
		}
		props["draft"] = draft

		return inertia.Render("Products/Capture", props)
	}

	section := models.StoreSection(query.Section)
	if user := models.CurrentUser(r); user != nil {
		if scoped := user.ScopedMainSection(); scoped != "" {
			if section != "" && section != scoped {
				return web.Abort(http.StatusForbidden)
			}
			section = scoped
		}
	}
	if section == "" {
		section = models.SectionApparel
	}

	props, err := captureProps(r, section)
	if err != nil {
		return web.Fail(err)
	}

	// The products left halfway through wait here, so an interrupted capture is
	// continued instead of started over.
	drafts, err := model.Query[models.Product]().
		Scope(sectionScope(section)).
		WhereEq("status", models.ProductDraft).
		WithQuery("images", models.ImagesInOrder).
		Latest("updated_at").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props["drafts"] = drafts

	return inertia.Render("Products/Capture", props)
}

// openDraft finds the draft a capture screen was reopened on, with everything
// saved so far: its photos and the fields the screen autosaves.
func openDraft(r *web.Request, id string) (models.Product, error) {
	key, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return models.Product{}, web.Errorf(http.StatusNotFound, "Ese producto no existe.")
	}

	draft, err := model.Query[models.Product]().Scope(models.MainStore).Scope(models.WithGallery).Find(r, key)
	if err != nil {
		return draft, err
	}
	if !draft.IsDraft() {
		return draft, web.Errorf(http.StatusNotFound, "Ese producto ya está publicado.")
	}

	return draft, nil
}

// captureProps is what the capture screen always needs, whether it starts a
// product or reopens one.
func captureProps(r *web.Request, section models.StoreSection) (inertia.Props, error) {
	categories, err := model.Query[models.Category]().Scope(categoryScope(section)).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	last, err := lastPublished(r, section)
	if err != nil {
		return nil, err
	}

	presets := []models.ProductPreset{}
	suggested := []models.PriceRule{}
	if section == models.SectionApparel {
		presets, err = model.Query[models.ProductPreset]().Scope(models.PresetsInOrder).Get(r)
		if err != nil {
			return nil, err
		}

		// Los precios sugeridos viajan enteros: la pantalla propone uno en cuanto
		// cambia la categoría o las tallas, sin volver a pedirlo al servidor.
		suggested, err = model.Query[models.PriceRule]().With("category").OrderBy("id").Get(r)
		if err != nil {
			return nil, err
		}
	}

	shops, err := model.Query[models.Shop]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"shops":      shops,
		"section":    section,
		"categories": categories,
		"presets":    presets,
		"last":       last,
		"assistant":  services.From(r).Vision != nil,
		"sizeGroups": models.SizeGroups,
		"priceRules": suggested,
	}, nil
}

func Store(r *web.Request) *web.Response {
	var section models.StoreSection
	if r.ContentLength > 0 {
		form, err := r.Validate[StartDraftForm]()
		if err != nil {
			return web.Fail(err)
		}
		section = form.Section
	}
	if section == "" {
		if user := models.CurrentUser(r); user != nil && user.ScopedMainSection() != "" {
			section = user.ScopedMainSection()
		} else {
			section = models.SectionApparel
		}
	}
	if user := models.CurrentUser(r); user != nil && !user.CanAccessSection(section) {
		return web.Abort(http.StatusForbidden)
	}

	category, err := startingCategory(r, section)
	if err != nil {
		return web.Fail(err)
	}
	if category == nil {
		switch section {
		case models.SectionToys:
			return web.Abortf(http.StatusConflict, "Crea una categoría de juguetes antes de agregar productos.")
		case models.SectionBazar:
			return web.Abortf(http.StatusConflict, "Crea una categoría de Bazar USA antes de agregar productos.")
		default:
			return web.Abortf(http.StatusConflict, "Crea una categoría antes de agregar productos.")
		}
	}

	var condition *string
	if section == models.SectionBazar {
		defaultCond := models.ConditionNew
		condition = &defaultCond
	}

	draft := models.Product{
		Section:    section,
		CategoryID: *category,
		Condition:  condition,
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

	if catID, sent := form.CategoryID.Get(); sent {
		category, err := model.Find[models.Category](r, catID)
		if err != nil {
			return web.Fail(err)
		}
		draftSection := draft.Section
		if draftSection == "" {
			draftSection = models.SectionApparel
		}
		catSection := category.Section
		if catSection == "" {
			catSection = models.SectionApparel
		}
		if catSection != draftSection {
			return web.Invalid("category_id", "Elige una categoría que corresponda a esta sección.")
		}
	}

	values := db.Values{
		"name":        form.Name,
		"category_id": form.CategoryID,
		"shop_id":     form.ShopID,
		"description": form.Description,
	}
	if cond, sent := form.Condition.Get(); sent && draft.IsBazar() {
		values["condition"] = cond
	}
	if price, sent := form.Price.Get(); sent {
		values["price"] = price.Round(2)
	}
	if dozen, sent := form.DozenPrice.Get(); sent && !draft.SellsByUnit() {
		values["dozen_price"] = dozen.Round(2)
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
	draft, err := model.Query[models.Product]().Scope(models.MainStore).With("images").FromRoute(r, "product")
	if err != nil {
		return draft, err
	}
	if !draft.IsDraft() {
		return draft, web.Errorf(http.StatusNotFound, "Ese producto ya está publicado.")
	}
	section := draft.Section
	if section == "" {
		section = models.SectionApparel
	}
	if user := models.CurrentUser(r); user != nil && !user.CanAccessSection(section) {
		return draft, web.Errorf(http.StatusForbidden, "No tienes permiso para modificar este borrador.")
	}

	return draft, nil
}

// startingCategory is the category a new draft opens with: the one the last
// product used, or the first of the store. It is nil when the store has none.
func startingCategory(ctx context.Context, section models.StoreSection) (*int64, error) {
	recent, err := model.Query[models.Product]().Scope(sectionScope(section)).Latest("id").Limit(1).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(recent) > 0 {
		return &recent[0].CategoryID, nil
	}

	categories, err := model.Query[models.Category]().Scope(categoryScope(section)).OrderBy("name").Limit(1).Get(ctx)
	if err != nil || len(categories) == 0 {
		return nil, err
	}

	return &categories[0].ID, nil
}

// lastPublished is the product the capture screen copies its defaults from.
func lastPublished(ctx context.Context, section models.StoreSection) (*models.Product, error) {
	recent, err := model.Query[models.Product]().
		Scope(sectionScope(section)).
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

func sectionScope(section models.StoreSection) func(*model.Builder[models.Product]) *model.Builder[models.Product] {
	switch section {
	case models.SectionToys:
		return models.Toys
	case models.SectionBazar:
		return models.Bazar
	default:
		return models.Apparel
	}
}

func categoryScope(section models.StoreSection) func(*model.Builder[models.Category]) *model.Builder[models.Category] {
	switch section {
	case models.SectionToys:
		return models.ToyCategories
	case models.SectionBazar:
		return models.BazarCategories
	default:
		return models.ApparelCategories
	}
}
