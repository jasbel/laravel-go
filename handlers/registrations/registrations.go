// Package registrations opens the account of a customer of the storefront.
package registrations

import (
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/customerauth"
	"app/models"
	"app/rules"
	"app/storefront"
)

type Register struct {
	Name     string  `json:"name"`
	LastName string  `json:"last_name"`
	Email    string  `json:"email" transform:"lowercase"`
	Phone    string  `json:"phone"`
	City     string  `json:"city"`
	CI       *string `json:"ci"`
	Password string  `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.LastName, rules.Required, rules.MaxChars(255)).Label("los apellidos"),
		rule.Field(&f.Email, rules.Required, rules.Email, rules.Taken(model.Unique[models.User]())).Label("el correo"),
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("el teléfono"),
		rule.Field(&f.City, rules.Required, rules.OneOf(models.Cities...)).Label("la ciudad"),
		rule.Field(&f.CI, rules.CI, rules.Taken(model.Unique[models.User]("ci"))).Label("el carnet"),
		rule.Field(&f.Password, rules.Required, rules.Password, hash.Password, rules.Confirmed).Label("la contraseña"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	user, token, err := actions.Register(r, actions.Account{
		Name:     form.Name,
		LastName: form.LastName,
		Email:    form.Email,
		Password: form.Password,
		Phone:    form.Phone,
		City:     form.City,
		CI:       form.CI,
	}, actions.Device(r.UserAgent()))
	if err != nil {
		return web.Fail(err)
	}

	// The token itself never reaches the page: it leaves only as the session
	// cookie, which JavaScript can't read.
	return customerauth.Keep(web.Created(storefront.NewAccount(user)), token)
}
