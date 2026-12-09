package factories

import (
	"strconv"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

// Customer fills what the storefront asks a buyer for when they register.
func Customer(fake *factory.Faker, user *models.User) {
	user.LastName = new(fake.LastName())
	user.Phone = new(strconv.Itoa(fake.Unique().Number(70000000, 79999999)))
	user.City = new(models.Cities[0])
	user.CI = new(strconv.Itoa(fake.Unique().Number(1000000, 9999999)))
}

// AccessToken is one browser signed in to the storefront. Tests that need the
// secret itself build the token with models.NewAccessToken instead.
var AccessToken = factory.New(func(fake *factory.Faker) models.AccessToken {
	_, hash := models.NewToken()

	return models.AccessToken{
		Name:      "Pruebas",
		TokenHash: hash,
		ExpiresAt: fake.Now().Add(models.AccessTokenLifetime),
	}
}).For("user", User.State(Customer))

func ExpiredToken(fake *factory.Faker, token *models.AccessToken) {
	token.ExpiresAt = fake.Past(time.Hour)
}
