package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Category = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Section: models.SectionApparel, Name: fake.Words(2)}
})

var PerfumeCategory = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Section: models.SectionPerfumes, Name: "Perfumes " + fake.Words(2)}
})

var ToyCategory = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Section: models.SectionToys, Name: "Juguetes " + fake.Words(2)}
})

var BazarCategory = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Section: models.SectionBazar, Name: "Bazar " + fake.Words(2)}
})
