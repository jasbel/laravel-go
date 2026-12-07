package catalog

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/storefront"
)

type Filters struct {
	Category string `json:"category"`
	Query    string `json:"q"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Max(100)),
		rule.Field(&f.Query, rule.Max(100)),
	)
}

type index struct {
	Categories []storefront.Category    `json:"categories"`
	Category   *storefront.Category     `json:"category"`
	Query      string                   `json:"query"`
	Products   []storefront.ProductCard `json:"products"`
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().
		WithCountQuery("products", models.OnSale).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products := model.Query[models.Product]().Scope(models.OnSale).Scope(models.WithGallery)

	var category *models.Category
	if filters.Category != "" {
		found, err := model.Query[models.Category]().WhereEq("slug", filters.Category).First(r)
		if err != nil {
			return web.Fail(err)
		}

		category = &found
		products = products.WhereEq("category_id", found.ID)
	}

	if filters.Query != "" {
		products = products.WhereLike("name", "%"+filters.Query+"%", false)
	}

	found, err := products.Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := index{
		Categories: []storefront.Category{},
		Products:   []storefront.ProductCard{},
		Query:      filters.Query,
	}
	for _, item := range categories {
		page.Categories = append(page.Categories, storefront.NewCategory(item))
	}
	for _, product := range found {
		page.Products = append(page.Products, storefront.NewProductCard(product))
	}
	if category != nil {
		view := storefront.NewCategory(*category)
		page.Category = &view
	}

	return web.JSON(page)
}

func Show(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		Scope(models.OnSale).
		Scope(models.WithGallery).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(storefront.NewProduct(product))
}
