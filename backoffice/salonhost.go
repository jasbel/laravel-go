package backoffice

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// SalonHost separa el salón del resto del panel cuando tiene dominio propio:
// quien solo trabaja en el salón siempre termina allá, y por ese dominio no
// entra quien no tiene acceso al salón. El administrador general pasa por los dos.
type SalonHost struct{}

func (SalonHost) Handle(r *web.Request, next web.Next) *web.Response {
	host := services.From(r).SalonHost
	user := models.CurrentUser(r)
	if host == "" || user == nil || !user.IsAdmin {
		return next(r)
	}

	if user.IsSalonOnly() && !OnSalonHost(r) {
		return inertia.Location(scheme(r) + "://" + host + r.URL.RequestURI())
	}

	// Cerrar sesión queda libre para que pueda entrar con otra cuenta.
	if OnSalonHost(r) && r.URL.Path != "/logout" {
		if err := auth.Authorize(r, models.ManageSection(models.SectionSalon)); err != nil {
			return web.Fail(err)
		}
	}

	return next(r)
}

// OnSalonHost dice si la petición llegó por el dominio propio del salón.
func OnSalonHost(r *web.Request) bool {
	host := services.From(r).SalonHost

	return host != "" && strings.EqualFold(r.Hostname(), host)
}

// WrongHost explica por qué una cuenta no puede iniciar sesión por este
// dominio, o vacío si puede.
func WrongHost(r *web.Request, user *models.User) string {
	host := services.From(r).SalonHost
	switch {
	case host == "":
		return ""
	case user.IsSalonOnly() && !OnSalonHost(r):
		return "Tu cuenta es del salón: entra por " + host + "."
	case OnSalonHost(r) && !user.CanAccessSection(models.SectionSalon):
		return "Esta cuenta no es del salón."
	default:
		return ""
	}
}

func scheme(r *web.Request) string {
	if r.IsSecure() {
		return "https"
	}

	return "http"
}
