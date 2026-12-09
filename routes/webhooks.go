package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/qrwebhooks"
)

// Webhooks responde al servidor del adquirente, que no manda sesión ni token CSRF.
// El secreto del aviso puede venir en la URL cuando el adquirente no manda
// cabeceras nuestras, como es el caso del Banco Económico.
func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/qr", qrwebhooks.Store)
	route.Post("/webhooks/qr/{secret}", qrwebhooks.Store)
}
