// Package productpublications turns a finished draft into a product the
// storefront shows.
package productpublications

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type SizeInput struct {
	Size  string `json:"size"`
	Stock int64  `json:"stock"`
}

func (s *SizeInput) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Size, rules.Required, rules.MaxChars(60)).Label("la talla o variante"),
		rule.Field(&s.Stock, rules.Required, rules.Between(0, 999999)).Label("el stock").Invalid("Escribe un número entero."),
	)
}

type Publication struct {
	Name        string          `json:"name"`
	CategoryID  int64           `json:"category_id"`
	ShopID      *int64          `json:"shop_id"`
	Condition   *string         `json:"condition"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
	DozenPrice  numeric.Decimal `json:"dozen_price"`
	Active      bool            `json:"active"`
	OnOrder     bool            `json:"on_order"`
	Sizes       []SizeInput     `json:"sizes"`
}

func (f *Publication) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.CategoryID, rules.Required, rule.Message(model.Exists[models.Category](), "Elige una categoría.")).
			Label("la categoría").
			Invalid("Elige una categoría."),
		rule.Field(&f.ShopID, rule.Message(model.Exists[models.Shop](), "Elige una marca.")).Label("la marca"),
		rule.Field(&f.Condition, rules.OneOf(models.ValidProductConditions...)).Label("el estado"),
		rule.Field(&f.Description, rules.MaxChars(5000)).Label("la descripción"),
		rule.Field(&f.Price, rules.Required, rules.AtLeast(1)).Label("el precio").Invalid("Escribe un precio válido, por ejemplo 149.90."),
		rule.Field(&f.DozenPrice, rules.AtLeast(0)).Label("el precio por docena").Invalid("Escribe un precio válido, por ejemplo 500.00."),
		rule.Field(&f.Sizes, rules.Required, rule.Message(rule.Max(20), "Un producto puede tener hasta :max variantes.")).Label("las variantes"),
	)
}

func Store(r *web.Request) *web.Response {
	draft, err := model.Query[models.Product]().Scope(models.MainStore).With("images").FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}
	if !draft.IsDraft() {
		return web.Abortf(http.StatusConflict, "Ese producto ya está publicado.")
	}
	draftSection := draft.Section
	if draftSection == "" {
		draftSection = models.SectionApparel
	}
	if user := models.CurrentUser(r); user != nil && !user.CanAccessSection(draftSection) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[Publication]()
	if err != nil {
		return web.Fail(err)
	}
	category, err := model.Find[models.Category](r, form.CategoryID)
	if err != nil {
		return web.Fail(err)
	}
	catSection := category.Section
	if catSection == "" {
		catSection = models.SectionApparel
	}
	if catSection != draftSection {
		return web.Invalid("category_id", "Elige una categoría que corresponda a esta sección.")
	}
	if len(draft.Images) == 0 {
		return web.Invalid("photos", "Saca al menos una foto del producto.")
	}
	if invalid := repeatedSizes(form.Sizes, draft.SellsByUnit()); invalid != nil {
		return web.InvalidErrors(*invalid)
	}

	dozenPrice := form.DozenPrice
	if draft.SellsByUnit() {
		dozenPrice = numeric.Decimal{}
	}

	var condition *string
	if draft.IsBazar() {
		if form.Condition != nil && *form.Condition != "" {
			condition = form.Condition
		} else {
			defaultCond := models.ConditionNew
			condition = &defaultCond
		}
	}

	details := actions.ProductDetails{
		Name:        form.Name,
		CategoryID:  form.CategoryID,
		ShopID:      form.ShopID,
		Condition:   condition,
		Description: form.Description,
		Price:       form.Price,
		DozenPrice:  dozenPrice,
		Active:      form.Active,
		OnOrder:     form.OnOrder,
		Sizes:       sizesOf(form.Sizes),
	}
	if err := actions.PublishProduct(r, &draft, details); err != nil {
		return web.Fail(nameTaken(err))
	}

	inertia.Flash(r, "toast", fmt.Sprintf("«%s» ya está en la vitrina.", draft.Name))

	return web.RedirectRoute("products.index")
}

func sizesOf(inputs []SizeInput) []actions.Size {
	sizes := make([]actions.Size, len(inputs))
	for i, input := range inputs {
		sizes[i] = actions.Size{Name: input.Size, Stock: input.Stock}
	}

	return sizes
}

func repeatedSizes(inputs []SizeInput, isToy bool) *validation.Errors {
	seen := map[string]bool{}
	var invalid validation.Errors
	message := "Esta talla ya está en la lista."
	if isToy {
		message = "Esta variante ya está en la lista."
	}

	for i, input := range inputs {
		if seen[input.Size] {
			invalid.Add(fmt.Sprintf("sizes.%d.size", i), message)
		}
		seen[input.Size] = true
	}

	if len(invalid) > 0 {
		return &invalid
	}

	return nil
}

func nameTaken(err error) error {
	if db.IsUniqueViolation(err) {
		return rules.Fail("name", "Ya hay un producto con ese nombre. Cámbialo un poco.")
	}

	return err
}
