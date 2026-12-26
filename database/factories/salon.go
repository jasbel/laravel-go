package factories

import (
	"strconv"

	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

func SalonAdmin(_ *factory.Faker, user *models.User) {
	scope := models.AdminScopeSalon
	user.IsAdmin = true
	user.AdminScope = &scope
}

func SalonCashier(_ *factory.Faker, user *models.User) {
	scope := models.AdminScopeSalonCashier
	user.IsAdmin = true
	user.AdminScope = &scope
}

var SalonService = factory.New(func(fake *factory.Faker) models.SalonService {
	return models.SalonService{
		Name:            "Corte " + fake.Word(),
		Category:        models.SalonServiceCategories[0],
		DurationMinutes: 60,
		Price:           numeric.MustParse("80.00"),
		Active:          true,
		Public:          true,
	}
})

var SalonStylist = factory.New(func(fake *factory.Faker) models.SalonStylist {
	return models.SalonStylist{
		Name:                 fake.Name(),
		Color:                "#0f766e",
		CommissionRate:       numeric.MustParse("40.00"),
		Active:               true,
		AcceptsOnlineBooking: true,
	}
})

var SalonClient = factory.New(func(fake *factory.Faker) models.SalonClient {
	return models.SalonClient{
		Name:        fake.Name(),
		Phone:       strconv.Itoa(fake.Unique().Number(70000000, 79999999)),
		FirstSource: models.SalonSourceWhatsApp,
	}
})
