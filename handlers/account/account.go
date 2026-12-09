// Package account is the customer's own profile on the storefront.
package account

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
	"app/storefront"
)

func Show(r *web.Request) *web.Response {
	return web.JSON(storefront.NewAccount(*r.User[models.User]()))
}

// Update changes what a customer may edit about themselves. The email is not
// here: moving it would retire their verification, so it needs a flow of its own.
func Update(r *web.Request) *web.Response {
	user := r.User[models.User]()

	var form struct {
		Name     string  `json:"name"`
		LastName string  `json:"last_name"`
		Phone    string  `json:"phone"`
		City     string  `json:"city"`
		CI       *string `json:"ci"`
	}

	err := r.ValidateInto(&form,
		rule.Field(&form.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&form.LastName, rules.Required, rules.MaxChars(255)).Label("los apellidos"),
		rule.Field(&form.Phone, rules.Required, rules.Phone).Label("el teléfono"),
		rule.Field(&form.City, rules.Required, rules.OneOf(models.Cities...)).Label("la ciudad"),
		rule.Field(&form.CI, rules.CI, rules.Taken(model.Unique[models.User]("ci").Ignore(user))).Label("el carnet"),
	)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, user, db.Values{
		"name":      form.Name,
		"last_name": form.LastName,
		"phone":     form.Phone,
		"city":      form.City,
		"ci":        form.CI,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(storefront.NewAccount(*user))
}
