package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/qrwebhooks"
)

// Webhooks answers the acquirer's server, which sends no session or CSRF token.
func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/qr", qrwebhooks.Store)
}
