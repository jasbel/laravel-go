// Package productpresets lets the capture screen learn the words an administrator
// types, so a word named once is offered as a chip from then on.
package productpresets

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type PresetForm struct {
	Kind       string `json:"kind"`
	Value      string `json:"value"`
	CategoryID *int64 `json:"category_id"`
}

func (f *PresetForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rules.Required, rule.Message(rule.In(models.PresetKinds...), "Ese grupo de fichas no existe.")).Label("el grupo"),
		rule.Field(&f.Value, rules.Required, rules.MaxChars(40)).Label("la palabra"),
		rule.Field(&f.CategoryID, model.Exists[models.Category]()).Label("la categoría").Invalid("Elige una categoría."),
	)
}

// Store remembers a word for a group of chips. A word that is already a chip is
// returned as it is, so tapping twice creates nothing.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PresetForm]()
	if err != nil {
		return web.Fail(err)
	}

	value := strings.Join(strings.Fields(form.Value), " ")

	known, err := alike(form.Kind, value, form.CategoryID).First(r)
	if err == nil {
		return web.JSON(known)
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	position, err := alike(form.Kind, "", form.CategoryID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	preset := models.ProductPreset{CategoryID: form.CategoryID, Kind: form.Kind, Value: value, Position: int64(position)}
	if err := model.Create(r, &preset); err != nil {
		return web.Fail(err)
	}

	return web.Created(preset)
}

// alike narrows a query to the chips of one group that belong to the same
// category, or to every category when none is given.
func alike(kind, value string, category *int64) *model.Builder[models.ProductPreset] {
	query := model.Query[models.ProductPreset]().WhereEq("kind", kind)

	if value != "" {
		query = query.WhereEq("value", value)
	}
	if category != nil {
		return query.WhereEq("category_id", *category)
	}

	return query.WhereNull("category_id")
}
