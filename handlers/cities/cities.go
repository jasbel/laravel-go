// Package cities tells the storefront where the store delivers, so the register
// and profile forms offer exactly what the API validates.
package cities

import (
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"cities": models.Cities})
}
