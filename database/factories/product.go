package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{Name: fake.Words(3), Price: numeric.MustParse("149.00"), Active: true}
}).For("category", Category)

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
