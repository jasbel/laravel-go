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

// MainStore deja pasar a quien administra la tienda principal: la ropa, los
// juguetes o ambas. Es lo que rodea a los productos y categorías, que comparten
// pantalla, y a los pedidos y cobros, que son los mismos para las dos.
type MainStore struct{}

func (MainStore) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageMainStore()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// SalonOwner deja pasar a quien administra el salón, pero no a la cajera.
type SalonOwner struct{}

func (SalonOwner) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.ManageSalon()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
