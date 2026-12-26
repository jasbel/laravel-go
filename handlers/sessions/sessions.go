package sessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/backoffice"
	"app/models"
	"app/rules"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rules.Required, rules.Email).Label("el correo"),
		rule.Field(&f.Password, rules.Required).Label("la contraseña"),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + form.Email + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos. Espera un minuto y vuelve a probar."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", "El correo o la contraseña no coinciden.")
	}

	_ = rate.Clear(r, key)

	// Las cuentas de clientes son de la vitrina: si iniciaran sesión aquí
	// quedarían atrapadas en una pantalla de permiso denegado.
	if !user.IsAdmin {
		return web.Invalid("email", "Esta cuenta es de cliente y no tiene acceso al panel.")
	}

	// La sesión vale solo para el dominio donde se abrió: entrar por el
	// equivocado dejaría a la cuenta en una puerta que no le corresponde.
	if message := backoffice.WrongHost(r, user); message != "" {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", message)
	}

	// The session itself lasts five days and renews on every request, so no
	// "remember me" cookie, which would keep the phone signed in for a year...
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	if user.IsPerfumesOnly() {
		return auth.RedirectIntendedRoute("perfumes.dashboard")
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
