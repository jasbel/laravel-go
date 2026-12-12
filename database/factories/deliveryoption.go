package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var DeliveryOption = factory.New(func(fake *factory.Faker) models.DeliveryOption {
	city := "Cochabamba"
	detail := fake.Sentence()

	return models.DeliveryOption{
		City:        &city,
		Name:        fake.Words(3),
		Description: &detail,
		Position:    1,
		Active:      true,
	}
})
