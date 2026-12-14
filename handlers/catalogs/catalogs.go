// Package catalogs arma el catálogo que la tienda comparte por WhatsApp: la
// pantalla elige los productos y el PDF se escribe en el teléfono mismo. No
// confundir con handlers/catalog, que es el JSON que lee la vitrina.
package catalogs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

// item es un producto como lo imprime el catálogo. La foto viaja como ruta del
// disco público, no como dirección: la pantalla la resuelve con useAsset, igual
// que el resto del backoffice.
type item struct {
	ID          int64               `json:"id"`
	Section     models.StoreSection `json:"section"`
	Condition   *string             `json:"condition,omitempty"`
	Name        string              `json:"name"`
	Description *string             `json:"description"`
	CategoryID  int64               `json:"category_id"`
	Category    string              `json:"category"`
	Price       numeric.Decimal     `json:"price"`
	DozenPrice  numeric.Decimal     `json:"dozen_price"`
	Sizes       []string            `json:"sizes"`
	Stock       int64               `json:"stock"`
	OnOrder     bool                `json:"on_order"`
	Image       *string             `json:"image"`
}

// customer es un cliente mayorista en el selector del modo por docena.
type customer struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// agreed es un precio de docena acordado con un cliente. Van todos los
// acuerdos para que cambiar de cliente no cueste otra consulta: la pantalla
// aplica la misma regla que models.DozenPriceFor.
type agreed struct {
	UserID     int64           `json:"user_id"`
	ProductID  int64           `json:"product_id"`
	DozenPrice numeric.Decimal `json:"dozen_price"`
}

func Index(r *web.Request) *web.Response {
	prodQuery := model.Query[models.Product]().
		Scope(models.MainStore).
		Scope(models.OnSale).
		Scope(models.WithGallery)
	catQuery := model.Query[models.Category]().Scope(models.MainStoreCategories)

	if user := models.CurrentUser(r); user != nil {
		if scoped := user.ScopedMainSection(); scoped != "" {
			prodQuery = prodQuery.WhereEq("section", scoped)
			catQuery = catQuery.WhereEq("section", scoped)
		}
	}

	products, err := prodQuery.OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := catQuery.OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	buyers, err := model.Query[models.User]().WhereEq("is_admin", false).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	prices, err := model.Query[models.CustomerPrice]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	items := []item{}
	for _, product := range products {
		items = append(items, newItem(product))
	}

	customers := []customer{}
	for _, buyer := range buyers {
		customers = append(customers, customer{ID: buyer.ID, Name: buyer.FullName()})
	}

	agreements := []agreed{}
	for _, price := range prices {
		agreements = append(agreements, agreed{
			UserID:     price.UserID,
			ProductID:  price.ProductID,
			DozenPrice: models.Bolivianos(price.DozenPrice),
		})
	}

	return inertia.Render("Catalogs/Index", inertia.Props{
		"products":   items,
		"categories": categories,
		"customers":  customers,
		"prices":     agreements,
	})
}

func newItem(product models.Product) item {
	section := product.Section
	if section == "" {
		section = models.SectionApparel
	}
	view := item{
		ID:          product.ID,
		Section:     section,
		Condition:   product.Condition,
		Name:        product.Name,
		Description: product.Description,
		CategoryID:  product.CategoryID,
		Price:       models.Bolivianos(product.Price),
		DozenPrice:  models.Bolivianos(product.DozenPrice),
		Sizes:       product.VisibleSizes(),
		Stock:       product.Stock(),
		OnOrder:     product.OnOrder,
	}
	if product.Category != nil {
		view.Category = product.Category.Name
	}
	if cover := product.Cover(); cover != nil {
		view.Image = &cover.Path
	}

	return view
}
