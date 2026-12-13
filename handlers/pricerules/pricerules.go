// Package pricerules keeps the prices the capture screen suggests, so the
// store changes them when the cost of a dozen changes, without a deploy.
package pricerules

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type RuleForm struct {
	CategoryID *int64          `json:"category_id"`
	Keyword    *string         `json:"keyword"`
	FromSize   *string         `json:"from_size"`
	ToSize     *string         `json:"to_size"`
	UnitPrice  numeric.Decimal `json:"unit_price"`
	DozenPrice numeric.Decimal `json:"dozen_price"`
}

func (f *RuleForm) Rules() validation.Rules {
	sizes := models.AllSizes()

	return validation.For(f,
		rule.Field(&f.CategoryID, rule.Message(model.Exists[models.Category](), "Elige una categoría.")).
			Label("la categoría").
			Invalid("Elige una categoría."),
		rule.Field(&f.Keyword, rules.MaxChars(100)).Label("la palabra del nombre"),
		rule.Field(&f.FromSize, rules.OneOf(sizes...)).Label("la talla desde"),
		rule.Field(&f.ToSize, rules.OneOf(sizes...)).Label("la talla hasta"),
		rule.Field(&f.UnitPrice, rules.Required, rules.AtLeast(1)).Label("el precio por unidad").Invalid("Escribe un precio válido, por ejemplo 70.00."),
		rule.Field(&f.DozenPrice, rules.AtLeast(0)).Label("el precio por docena").Invalid("Escribe un precio válido, por ejemplo 500.00."),
	)
}

func Index(r *web.Request) *web.Response {
	suggested, err := model.Query[models.PriceRule]().With("category").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().Scope(models.ApparelCategories).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("PriceRules/Index", inertia.Props{
		"rules":      suggested,
		"categories": categories,
		"sizeGroups": models.SizeGroups,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := backwards(&form); err != nil {
		return web.Fail(err)
	}

	price := models.PriceRule{}
	fill(&price, &form)
	if err := model.Create(r, &price); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Precio sugerido creado.")

	return web.RedirectRoute("pricerules.index")
}

func Update(r *web.Request) *web.Response {
	price, err := model.FromRoute[models.PriceRule](r, "pricerule")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RuleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := backwards(&form); err != nil {
		return web.Fail(err)
	}

	fill(&price, &form)
	if err := model.Save(r, &price); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Precio sugerido actualizado.")

	return web.RedirectRoute("pricerules.index")
}

func Destroy(r *web.Request) *web.Response {
	price, err := model.FromRoute[models.PriceRule](r, "pricerule")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &price); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Precio sugerido eliminado.")

	return web.RedirectRoute("pricerules.index")
}

func fill(price *models.PriceRule, form *RuleForm) {
	price.CategoryID = form.CategoryID
	price.Keyword = form.Keyword
	price.FromSize = form.FromSize
	price.ToSize = form.ToSize
	price.UnitPrice = form.UnitPrice.Round(2)
	price.DozenPrice = form.DozenPrice.Round(2)
}

// backwards reports a range written the other way round, which would match no
// size at all.
func backwards(form *RuleForm) error {
	if form.FromSize == nil || form.ToSize == nil {
		return nil
	}
	if models.SizeIndex(*form.FromSize) > models.SizeIndex(*form.ToSize) {
		return rules.Fail("to_size", fmt.Sprintf("La talla hasta debe ser la %s o una más grande.", *form.FromSize))
	}

	return nil
}
