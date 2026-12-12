package feature_test

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCatalogScreenBringsWhatThePDFPrints(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	category := client.Create(factories.Category, func(c *models.Category) {
		c.Name = "Camisas"
	})
	shirt := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Camisa de lino"
		p.Price = numeric.MustParse("149.90")
		p.DozenPrice = numeric.MustParse("1500.00")
		p.OnOrder = true
	})
	client.Create(factories.ProductVariant, func(v *models.ProductVariant) {
		v.ProductID = shirt.ID
		v.Stock = 4
	})
	client.Create(factories.ProductImage, func(i *models.ProductImage) {
		i.ProductID = shirt.ID
		i.Path = "products/lino.webp"
	})

	client.ActingAs(&staff).Get("/catalogs").AssertOK().AssertInertia("Catalogs/Index").
		AssertProp("products.0.id", shirt.ID).
		AssertProp("products.0.name", "Camisa de lino").
		AssertProp("products.0.category", "Camisas").
		AssertProp("products.0.price", "149.90").
		AssertProp("products.0.dozen_price", "1500.00").
		AssertProp("products.0.sizes.0", "M").
		AssertProp("products.0.stock", 4).
		AssertProp("products.0.on_order", true).
		AssertProp("products.0.image", "products/lino.webp").
		AssertProp("categories.0.name", "Camisas")
}

func TestTheCatalogLeavesOutDraftsAndHiddenProducts(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	category := client.Create(factories.Category)
	client.Create(factories.Product.For("category", category).State(factories.Draft))
	client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Polera oculta"
		p.Active = false
	})
	onSale := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = "Polera a la venta"
	})

	client.ActingAs(&staff).Get("/catalogs").AssertOK().
		AssertProp("products.0.id", onSale.ID).
		AssertPropMissing("products.1")
}

func TestTheCatalogCarriesThePriceAgreedWithEachCustomer(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	category := client.Create(factories.Category)
	shirt := client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.DozenPrice = numeric.MustParse("1500.00")
	})
	buyer := client.Create(factories.User.State(factories.Customer), func(u *models.User) {
		u.Name = "Marta"
		u.LastName = new("Quispe")
	})
	client.Create(factory.New(func(*factory.Faker) models.CustomerPrice {
		return models.CustomerPrice{UserID: buyer.ID, ProductID: shirt.ID, DozenPrice: numeric.MustParse("1320.00")}
	}))

	client.ActingAs(&staff).Get("/catalogs").AssertOK().
		AssertProp("customers.0.id", buyer.ID).
		AssertProp("customers.0.name", "Marta Quispe").
		AssertProp("prices.0.user_id", buyer.ID).
		AssertProp("prices.0.product_id", shirt.ID).
		AssertProp("prices.0.dozen_price", "1320.00")
}

func TestOnlyTheStoreOpensTheCatalog(t *testing.T) {
	client := tests.New(t)

	client.Get("/catalogs").AssertRedirect("/login")

	buyer := client.Create(factories.User.State(factories.Customer))
	client.ActingAs(&buyer).Get("/catalogs").AssertStatus(403)
}
