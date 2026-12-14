package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{Section: models.SectionApparel, Name: fake.Words(3), Price: numeric.MustParse("149.00"), Active: true}
}).For("category", Category)

// Toy es un juguete diminuto: se vende por unidad, sin precio por docena.
var Toy = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{Section: models.SectionToys, Name: "Juguete " + fake.Words(2), Price: numeric.MustParse("35.00"), Active: true}
}).For("category", ToyCategory)

// Bazar es un producto variado de Bazar USA: se vende por unidad con estado.
var Bazar = factory.New(func(fake *factory.Faker) models.Product {
	condition := models.ConditionNew
	return models.Product{
		Section:   models.SectionBazar,
		Name:      "Hallazgo " + fake.Words(2),
		Condition: &condition,
		Price:     numeric.MustParse("85.00"),
		Active:    true,
	}
}).For("category", BazarCategory)

var Perfume = factory.New(func(fake *factory.Faker) models.Product {
	brand := "Yanbal"
	gender := "mujer"
	fragrance := "Eau de Parfum"
	volume := "50 ml"
	catalog := numeric.MustParse("320.00")
	cost := numeric.MustParse("160.00")
	minPrice := numeric.MustParse("220.00")

	return models.Product{
		Section:           models.SectionPerfumes,
		Name:              "Perfume " + fake.Words(2),
		Brand:             &brand,
		Gender:            &gender,
		FragranceType:     &fragrance,
		Volume:            &volume,
		CatalogPrice:      &catalog,
		Price:             numeric.MustParse("260.00"),
		CostPrice:         &cost,
		MinPrice:          &minPrice,
		AutoApproveOffers: true,
		Active:            true,
	}
}).For("category", PerfumeCategory)

var ProductVariant = factory.New(func(_ *factory.Faker) models.ProductVariant {
	return models.ProductVariant{Size: "M", Stock: 10}
})

var ProductImage = factory.New(func(fake *factory.Faker) models.ProductImage {
	return models.ProductImage{Path: "products/" + fake.Word() + ".jpg"}
})

var ProductPreset = factory.New(func(fake *factory.Faker) models.ProductPreset {
	return models.ProductPreset{Kind: "base", Value: fake.Word()}
})

// Draft is a product an administrator is still filling in from their phone.
func Draft(_ *factory.Faker, product *models.Product) {
	product.Name = "Borrador"
	product.Status = models.ProductDraft
	product.Active = false
}
