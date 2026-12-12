package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCatalogListsOnlyActiveProducts(t *testing.T) {
	client := tests.New(t)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	polos := client.Create(factories.Category, func(c *models.Category) { c.Name = "Poleras" })
	shirt, _ := product(client, shirts, "249.00", 4, "S", "M", "L")
	client.Create(factories.Product.For("category", polos), func(p *models.Product) {
		p.Name = "Polera oculta"
		p.Active = false
	})

	client.GetJSON("/api/catalog").AssertOK().AssertJSON(map[string]any{
		"categories": []any{
			map[string]any{"name": "Camisas", "slug": shirts.Slug, "products_count": 1},
			map[string]any{"name": "Poleras", "slug": polos.Slug, "products_count": 0},
		},
		"products": []any{
			map[string]any{
				"slug":     shirt.Slug,
				"price":    "249.00",
				"in_stock": true,
				"sizes":    []any{"S", "M", "L"},
				"category": map[string]any{"name": "Camisas", "slug": shirts.Slug},
			},
		},
	})
}

func TestTheCatalogFiltersByCategoryAndName(t *testing.T) {
	client := tests.New(t)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	polos := client.Create(factories.Category, func(c *models.Category) { c.Name = "Poleras" })
	oxford := namedProduct(client, shirts, "Camisa Oxford", "249.00")
	namedProduct(client, shirts, "Camisa de lino", "199.00")
	namedProduct(client, polos, "Polera básica", "119.00")

	client.GetJSON("/api/catalog?category="+shirts.Slug).AssertOK().
		AssertJSONPath("category.slug", shirts.Slug).
		AssertJSONCount("products", 2)

	client.GetJSON("/api/catalog?q=oxford").AssertOK().
		AssertJSONPath("query", "oxford").
		AssertJSONPath("products.0.slug", oxford.Slug)

	client.GetJSON("/api/catalog?category=no-existe").AssertNotFound()
}

func TestAProductPageShowsItsSizesInOrder(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	shirt, _ := product(client, category, "249.00", 4, "S", "M", "L")

	client.GetJSON("/api/catalog/"+shirt.Slug).AssertOK().
		AssertJSON(map[string]any{"slug": shirt.Slug, "price": "249.00"}).
		AssertJSONPath("variants.0.size", "S").
		AssertJSONPath("variants.0.stock", 4).
		AssertJSONPath("variants.1.size", "M").
		AssertJSONPath("variants.2.size", "L").
		AssertJSONCount("variants", 3)
}

func TestAnInactiveProductHasNoPage(t *testing.T) {
	client := tests.New(t)
	hidden := client.Create(factories.Product, func(p *models.Product) { p.Active = false })

	client.GetJSON("/api/catalog/" + hidden.Slug).AssertNotFound()
	client.GetJSON("/api/catalog/" + strconv.FormatInt(hidden.ID, 10)).AssertNotFound()
}

func TestTheCatalogFiltersByAvailabilityDescriptionAndPriceSort(t *testing.T) {
	client := tests.New(t)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })

	desc := "Tela lino boliviano fresco"
	cheap := client.Create(factories.Product.For("category", shirts), func(p *models.Product) {
		p.Name = "Camisa básica"
		p.Description = &desc
		p.Price = numeric.MustParse("95.00")
		p.OnOrder = false
	})
	client.Create(factories.ProductVariant, func(v *models.ProductVariant) {
		v.ProductID = cheap.ID
		v.Size = "M"
		v.Stock = 3
	})

	mid := client.Create(factories.Product.For("category", shirts), func(p *models.Product) {
		p.Name = "Camisa bordada"
		p.Price = numeric.MustParse("149.00")
		p.OnOrder = true
	})
	client.Create(factories.ProductVariant, func(v *models.ProductVariant) {
		v.ProductID = mid.ID
		v.Size = "L"
		v.Stock = 0
	})

	pricey := client.Create(factories.Product.For("category", shirts), func(p *models.Product) {
		p.Name = "Camisa de gala"
		p.Price = numeric.MustParse("250.00")
		p.OnOrder = false
	})
	client.Create(factories.ProductVariant, func(v *models.ProductVariant) {
		v.ProductID = pricey.ID
		v.Size = "S"
		v.Stock = 2
	})

	// Busca también en la descripción, no solo en el nombre.
	client.GetJSON("/api/catalog?q=boliviano").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", cheap.Slug)

	// Solo con stock excluye la prenda en 0 aunque sea por encargo.
	client.GetJSON("/api/catalog?available=stock").AssertOK().
		AssertJSONCount("products", 2)

	// Solo por encargo devuelve únicamente las marcadas como on_order.
	client.GetJSON("/api/catalog?available=order").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", mid.Slug).
		AssertJSONPath("products.0.in_stock", false).
		AssertJSONPath("products.0.on_order", true)

	// Orden numérico por precio (95 < 149 < 250, no orden lexicográfico de texto).
	client.GetJSON("/api/catalog?sort=price_asc").AssertOK().
		AssertJSONPath("products.0.slug", cheap.Slug).
		AssertJSONPath("products.1.slug", mid.Slug).
		AssertJSONPath("products.2.slug", pricey.Slug)

	client.GetJSON("/api/catalog?sort=price_desc").AssertOK().
		AssertJSONPath("products.0.slug", pricey.Slug).
		AssertJSONPath("products.1.slug", mid.Slug).
		AssertJSONPath("products.2.slug", cheap.Slug)
}
