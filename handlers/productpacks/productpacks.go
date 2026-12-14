// Package productpacks dice cómo puede un cliente comprar un producto por
// mayor y a qué precio. Vive aparte de la página del producto porque la vitrina
// la arma en su servidor, sin la sesión del cliente: el navegador pregunta esto
// después, con su cookie, y así la página sigue siendo la misma para todos.
package productpacks

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/customerauth"
	"app/models"
	"app/storefront"
)

func Index(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().Scope(models.MainStore).Scope(models.OnSale).FromRoute(r, "product")
	if err != nil {
		return web.Fail(err)
	}

	dozen := numeric.Decimal{}
	if product.SellsByDozen() {
		buyer, err := customerauth.User(r)
		if err != nil {
			return web.Fail(err)
		}
		if buyer != nil {
			if dozen, err = models.DozenPriceFor(r, &product, &buyer.ID); err != nil {
				return web.Fail(err)
			}
		}
	}

	return web.JSON(map[string]any{"packs": storefront.NewPacks(dozen)})
}
