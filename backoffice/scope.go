package backoffice

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Scope restringe un grupo de rutas del backoffice a administradores con acceso
// a esa sección ("apparel" o "perfumes"). Quienes tienen alcance "all" pasan por ambos.
type Scope struct {
	Section models.StoreSection
}

func (s Scope) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageSection(s.Section)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
