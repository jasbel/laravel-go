// Package customersessions signs a customer in and out of the storefront. The
// API keeps no session, so each browser gets a token of its own.
package customersessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/customerauth"
	"app/models"
	"app/rules"
	"app/storefront"
)

type SignIn struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignIn) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rules.Required, rules.Email).Label("el correo"),
		rule.Field(&f.Password, rules.Required).Label("la contraseña"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignIn]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "storefront-login:" + form.Email + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos. Espera un minuto y vuelve a probar."))
		}

		return web.Fail(err)
	}

	// auth.Attempt would need a session, which the API has none of, so the
	// credentials are checked on their own and the browser gets a token instead.
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", "El correo o la contraseña no coinciden.")
	}

	_ = rate.Clear(r, key)

	token, err := actions.StartSession(r, user, actions.Device(r.UserAgent()))
	if err != nil {
		return web.Fail(err)
	}

	return customerauth.Keep(web.JSON(storefront.NewAccount(*user)), token)
}

// Destroy forgets the token of the browser that asks, and leaves the customer's
// other devices signed in.
func Destroy(r *web.Request) *web.Response {
	session, err := customerauth.Token(r)
	if err != nil {
		return web.Fail(err)
	}
	if session != nil {
		if err := actions.EndSession(r, session); err != nil {
			return web.Fail(err)
		}
	}

	return customerauth.Forget(web.NoContent())
}
