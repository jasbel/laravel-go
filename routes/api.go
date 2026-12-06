package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/catalog"
	"app/handlers/checkout"
	"app/handlers/qrpayments"
	"app/handlers/vouchers"
	"app/orderaccess"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/catalog", catalog.Index)
	route.Get("/catalog/{product:slug}", catalog.Show)
	route.Post("/orders", checkout.Store)

	// Everything about one order needs the secret token its customer received.
	orders := route.Prefix("/orders").Middleware(orderaccess.Token{})
	orders.Get("/{order}", checkout.Show)
	orders.Post("/{order}/qr", qrpayments.Store)
	orders.Post("/{order}/voucher", vouchers.Store)
	orders.Get("/{order}/voucher", vouchers.Show)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
