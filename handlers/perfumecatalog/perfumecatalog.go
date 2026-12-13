// Package perfumecatalog publica el catálogo y la configuración de la sección
// de perfumería (Yanbal y otras marcas) para la vitrina pública.
package perfumecatalog

import (
	"sort"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/storefront"
)

type Filters struct {
	Category  string `json:"category"`
	Brand     string `json:"brand"`
	Gender    string `json:"gender"`
	Query     string `json:"q"`
	Available string `json:"available"`
	Sort      string `json:"sort"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Max(100)),
		rule.Field(&f.Brand, rule.Max(100)),
		rule.Field(&f.Gender, rule.In("", "mujer", "hombre", "unisex")),
		rule.Field(&f.Query, rule.Max(100)),
		rule.Field(&f.Available, rule.In("", "stock", "order")),
		rule.Field(&f.Sort, rule.In("", "newest", "price_asc", "price_desc")),
	)
}

type pageMeta struct {
	Current int `json:"current"`
	Last    int `json:"last"`
	Total   int `json:"total"`
}

type index struct {
	Config     storefront.PerfumeConfig `json:"config"`
	Categories []storefront.Category    `json:"categories"`
	Category   *storefront.Category     `json:"category"`
	Brands     []string                 `json:"brands"`
	Brand      string                   `json:"brand"`
	Gender     string                   `json:"gender"`
	Query      string                   `json:"query"`
	Available  string                   `json:"available"`
	Sort       string                   `json:"sort"`
	Products   []storefront.PerfumeCard `json:"products"`
	Page       pageMeta                 `json:"page"`
}

func Config(r *web.Request) *web.Response {
	cfg, err := loadConfig(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(cfg)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	cfg, err := loadConfig(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().
		Scope(models.PerfumeCategories).
		WithCountQuery("products", func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.Scope(models.Perfumes).Scope(models.OnSale)
		}).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.OnSale).
		Scope(models.WithGallery)

	var category *models.Category
	if filters.Category != "" {
		found, err := model.Query[models.Category]().
			Scope(models.PerfumeCategories).
			WhereEq("slug", filters.Category).
			First(r)
		if err != nil {
			return web.Fail(err)
		}
		category = &found
		products = products.WhereEq("category_id", found.ID)
	}

	if filters.Brand != "" {
		products = products.WhereEq("brand", filters.Brand)
	}
	if filters.Gender != "" {
		products = products.WhereEq("gender", filters.Gender)
	}
	if filters.Query != "" {
		pattern := "%" + filters.Query + "%"
		products = products.WhereGroup(func(q *model.Builder[models.Product]) *model.Builder[models.Product] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("brand", pattern, false).
				OrWhereLike("description", pattern, false)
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
		Config:     cfg,
		Categories: []storefront.Category{},
		Brands:     cfg.Brands,
		Brand:      filters.Brand,
		Gender:     filters.Gender,
		Query:      filters.Query,
		Available:  filters.Available,
		Sort:       filters.Sort,
		Products:   []storefront.PerfumeCard{},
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
		page.Products = append(page.Products, storefront.NewPerfumeCard(r, product))
	}
	if category != nil {
		view := storefront.NewCategory(*category)
		page.Category = &view
	}

	return web.JSON(page)
}

func Show(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.OnSale).
		Scope(models.WithGallery).
		FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(storefront.NewPerfume(r, product))
}

func loadConfig(r *web.Request) (storefront.PerfumeConfig, error) {
	settings, err := models.LoadPerfumeSettings(r)
	if err != nil {
		return storefront.PerfumeConfig{}, err
	}

	options, err := models.PerfumeDeliveryOptions(r, settings.AllowedCities)
	if err != nil {
		return storefront.PerfumeConfig{}, err
	}
	deliveryViews := make([]storefront.DeliveryOption, len(options))
	for i, opt := range options {
		deliveryViews[i] = storefront.NewDeliveryOption(opt)
	}

	brands, err := activeBrands(r)
	if err != nil {
		return storefront.PerfumeConfig{}, err
	}

	return storefront.PerfumeConfig{
		SellerName:      settings.SellerName,
		WhatsApp:        settings.WhatsApp,
		AllowedCities:   settings.AllowedCities,
		AllowOnDelivery: settings.AllowOnDelivery,
		DeliveryOptions: deliveryViews,
		Brands:          brands,
		Genders:         models.PerfumeGenders,
	}, nil
}

func activeBrands(r *web.Request) ([]string, error) {
	all, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.OnSale).
		WhereNotNull("brand").
		Get(r)
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	brands := []string{}
	for _, p := range all {
		if p.Brand == nil {
			continue
		}
		b := strings.TrimSpace(*p.Brand)
		if b != "" && !seen[b] {
			seen[b] = true
			brands = append(brands, b)
		}
	}
	sort.Strings(brands)

	return brands, nil
}
