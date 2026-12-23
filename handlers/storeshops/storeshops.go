// Package storeshops le dice a la vitrina qué marca atiende el dominio por el
// que entró el cliente. Una sola vitrina sirve a todas las marcas: la que entra
// por nasdix.asbel.dev pregunta aquí y se viste de Nasdix.
package storeshops

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/storefront"
)

type Lookup struct {
	Shop string `json:"shop"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Shop, rule.Max(120)))
}

// Show responde la marca del dominio, o null cuando es la tienda general.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[Lookup]()
	if err != nil {
		return web.Fail(err)
	}

	shop, err := models.ShopFor(r, query.Shop)
	if err != nil {
		return web.Fail(err)
	}
	if shop == nil {
		return web.JSON(map[string]any{"shop": nil})
	}

	return web.JSON(map[string]any{"shop": storefront.NewShop(r, *shop)})
}
