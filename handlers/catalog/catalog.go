package catalog

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/customerauth"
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
	Page       pageMeta                 `json:"page"`
}

// pageMeta tells the vitrina where it stands, so it can offer the surrounding
// pages without our URLs leaking into its own.
type pageMeta struct {
	Current int `json:"current"`
	Last    int `json:"last"`
	Total   int `json:"total"`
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

	found, err := products.Latest("created_at").Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	page := index{
		Categories: []storefront.Category{},
		Products:   []storefront.ProductCard{},
		Query:      filters.Query,
		Page: pageMeta{
			Current: found.CurrentPage(),
			Last:    found.LastPage(),
			Total:   found.Total(),
		},
	}
	for _, item := range categories {
		page.Categories = append(page.Categories, storefront.NewCategory(item))
	}
	for _, product := range found.Items() {
		page.Products = append(page.Products, storefront.NewProductCard(r, product))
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

	// El mayoreo se ofrece solo a quien entró con su cuenta, y al precio que se
	// acordó con él. Un visitante sin cuenta ve la página por unidad.
	dozen, err := dozenPriceFor(r, &product)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(storefront.NewProduct(r, product, dozen))
}

func dozenPriceFor(r *web.Request, product *models.Product) (numeric.Decimal, error) {
	if !product.SellsByDozen() {
		return numeric.Decimal{}, nil
	}

	buyer, err := customerauth.User(r)
	if err != nil || buyer == nil {
		return numeric.Decimal{}, err
	}

	return models.DozenPriceFor(r, product, &buyer.ID)
}
