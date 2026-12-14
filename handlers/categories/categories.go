package categories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

type CategoryForm struct {
	Section models.StoreSection `json:"section"`
	Name    string              `json:"name"`
	Slug    string              `json:"slug"`
	// Except is the category being edited, which may keep its own name.
	Except int64 `json:"-"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Section, rule.In(models.StoreSection(""), models.SectionApparel, models.SectionToys)).Label("la sección"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(100), rule.Func(nameIsFree(f.Except))).Label("el nombre"),
		rule.Field(&f.Slug, rules.MaxChars(100), rules.Slug).Label("el slug"),
	)
}

// nameIsFree passes a name that no category other than except uses.
func nameIsFree(except int64) func(context.Context, validation.Field) error {
	return func(ctx context.Context, field validation.Field) error {
		query := model.Query[models.Category]().WhereEq("name", field.String())
		if except != 0 {
			query = query.WhereNe("id", except)
		}

		taken, err := query.Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return field.Fail("Ya existe una categoría con ese nombre.")
		}

		return nil
	}
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().Scope(models.MainStoreCategories).WithCount("products").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Categories/Index", inertia.Props{"categories": categories})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	section := form.Section
	if section == "" {
		section = models.SectionApparel
	}

	category := models.Category{Section: section, Name: form.Name, Slug: form.Slug}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(taken(err))
	}

	inertia.Flash(r, "toast", "Categoría creada.")

	return web.RedirectRoute("categories.index")
}

func Update(r *web.Request) *web.Response {
	category, err := model.Query[models.Category]().Scope(models.MainStoreCategories).FromRoute(r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form := CategoryForm{Except: category.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	category.Name = form.Name
	if form.Slug != "" {
		category.Slug = form.Slug
	}
	if err := model.Save(r, &category); err != nil {
		return web.Fail(taken(err))
	}

	inertia.Flash(r, "toast", "Categoría actualizada.")

	return web.RedirectRoute("categories.index")
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.Query[models.Category]().Scope(models.MainStoreCategories).WithCount("products").FromRoute(r, "category")
	if err != nil {
		return web.Fail(err)
	}

	if *category.ProductsCount > 0 {
		return web.Invalid("category", "No puedes eliminar una categoría que todavía tiene productos.")
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Categoría eliminada.")

	return web.RedirectRoute("categories.index")
}

func taken(err error) error {
	if db.IsUniqueViolation(err) {
		return rules.Fail("slug", "Ese slug ya lo usa otra categoría.")
	}

	return err
}
