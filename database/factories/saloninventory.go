package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// SalonDye es un tubo de tinte de 60 g con algo de stock en el estante.
var SalonDye = factory.New(func(fake *factory.Faker) models.SalonProduct {
	shade := "7.1"

	return models.SalonProduct{
		Category:     models.SalonProductDyes,
		Brand:        "Igora",
		Shade:        &shade,
		Name:         "Rubio ceniza " + fake.Word(),
		Unit:         models.SalonUnitGram,
		PackageSize:  numeric.MustParse("60"),
		PackageCost:  numeric.MustParse("45.00"),
		PackagePrice: numeric.MustParse("70.00"),
		Sellable:     true,
		Stock:        numeric.MustParse("120"),
		MinStock:     numeric.MustParse("60"),
		Active:       true,
	}
})
