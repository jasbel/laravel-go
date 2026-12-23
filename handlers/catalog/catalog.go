package catalog

import (
	"net/http"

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
	Section   string `json:"section"`
	Category  string `json:"category"`
	Condition string `json:"condition"`
	Query     string `json:"q"`
	Available string `json:"available"`
	Sort      string `json:"sort"`
	// Shop es el dominio (o el slug) de la marca por la que entró el cliente.
	// Vacío, o un dominio que no es de ninguna marca, es la tienda general.
	Shop string `json:"shop"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Section, rule.In("", string(models.SectionApparel), string(models.SectionToys), string(models.SectionBazar))),
		rule.Field(&f.Category, rule.Max(100)),
		rule.Field(&f.Condition, rule.In("", models.ConditionNew, models.ConditionOpenBox, models.ConditionUsed)),
		rule.Field(&f.Query, rule.Max(100)),
		rule.Field(&f.Available, rule.In("", "stock", "order")),
		rule.Field(&f.Sort, rule.In("", "newest", "price_asc", "price_desc")),
		rule.Field(&f.Shop, rule.Max(120)),
	)
}

type index struct {
	Categories []storefront.Category    `json:"categories"`
	Category   *storefront.Category     `json:"category"`
	Condition  string                   `json:"condition,omitempty"`
	Query      string                   `json:"query"`
	Available  string                   `json:"available"`
	Sort       string                   `json:"sort"`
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

	// Sin sección, el escaparate reúne la ropa con la perfumería: quien entra a
	// «Todo» o busca «Yanbal» lo encuentra junto a lo demás. Las categorías que
	// se listan siguen siendo las de la ropa: la perfumería se filtra en su
	// propia página.
	catScope := models.ApparelCategories
	prodScope := models.Showcase
	switch models.StoreSection(filters.Section) {
	case models.SectionApparel:
		prodScope = models.Apparel
	case models.SectionToys:
		catScope = models.ToyCategories
		prodScope = models.Toys
	case models.SectionBazar:
		catScope = models.BazarCategories
		prodScope = models.Bazar
	}

	shop, err := models.ShopFor(r, filters.Shop)
	if err != nil {
		return web.Fail(err)
	}
	inShop := models.InShop(shop)

	categoryQuery := model.Query[models.Category]().
		Scope(catScope).
		WithCountQuery("products", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.Scope(prodScope).Scope(models.OnSale).Scope(inShop)
		})
	// Las categorías se comparten entre marcas: la tienda de una marca solo
	// ofrece las que tienen productos suyos.
	if shop != nil {
		categoryQuery = categoryQuery.WhereHas("products", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.Scope(models.OnSale).Scope(inShop)
		})
	}
	categories, err := categoryQuery.OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products := model.Query[models.Product]().Scope(prodScope).Scope(models.OnSale).Scope(inShop).Scope(models.WithGallery)

	var category *models.Category
	if filters.Category != "" {
		found, err := model.Query[models.Category]().Scope(catScope).WhereEq("slug", filters.Category).First(r)
		if err != nil {
			return web.Fail(err)
		}

		category = &found
		products = products.WhereEq("category_id", found.ID)
	}

	if filters.Condition != "" {
		products = products.WhereEq("condition", filters.Condition)
	}

	if filters.Query != "" {
		pattern := "%" + filters.Query + "%"
		// La marca también busca: es como se pide un perfume («Yanbal», «Ohm»).
		products = products.WhereGroup(func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereLike("name", pattern, false).OrWhereLike("description", pattern, false).OrWhereLike("brand", pattern, false)
		})
	}

	switch filters.Available {
	case "stock":
		products = products.WhereHas("variants", func(q *model.Builder[models.ProductVariant]) *model.Builder[models.ProductVariant] {
			return q.WhereGt("stock", 0)
		})
	case "order":
		products = products.WhereEq("on_order", true)
	}

	switch filters.Sort {
	case "price_asc":
		products = products.OrderBy("price").OrderByDesc("id")
	case "price_desc":
		products = products.OrderByDesc("price").OrderByDesc("id")
	default:
		products = products.Latest("created_at").OrderByDesc("id")
	}

	found, err := products.Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	page := index{
		Categories: []storefront.Category{},
		Products:   []storefront.ProductCard{},
		Condition:  filters.Condition,
		Query:      filters.Query,
		Available:  filters.Available,
		Sort:       filters.Sort,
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
		Scope(models.MainStore).
		Scope(models.OnSale).
		Scope(models.WithGallery).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	// La tienda de una marca no abre productos ajenos, aunque se sepa su slug.
	shop, err := models.ShopFor(r, r.URL.Query().Get("shop"))
	if err != nil {
		return web.Fail(err)
	}
	if !shop.Sells(product) {
		return web.Abort(http.StatusNotFound)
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
