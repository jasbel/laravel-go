package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/customerauth"
	"app/handlers/account"
	"app/handlers/catalog"
	"app/handlers/checkout"
	"app/handlers/cities"
	"app/handlers/customerorders"
	"app/handlers/customerpasswords"
	"app/handlers/customersessions"
	"app/handlers/deliverychoices"
	"app/handlers/emailverifications"
	"app/handlers/orderlookup"
	"app/handlers/paymentinstructions"
	"app/handlers/perfumecatalog"
	"app/handlers/perfumecheckout"
	"app/handlers/perfumeoffers"
	"app/handlers/productpacks"
	"app/handlers/qrpayments"
	"app/handlers/registrations"
	"app/handlers/salonbookings"
	"app/handlers/salonbookingvouchers"
	"app/handlers/salonpublic"
	"app/handlers/storeshops"
	"app/handlers/vouchers"
	"app/orderaccess"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/cities", cities.Index)
	route.Get("/delivery-options", deliverychoices.Index)
	// La marca que atiende el dominio por el que entró el cliente.
	route.Get("/shop", storeshops.Show)
	route.Get("/catalog", catalog.Index)
	route.Get("/catalog/{product:slug}", catalog.Show)
	route.Get("/catalog/{product:slug}/packs", productpacks.Index)

	// Sección de perfumería (Yanbal y otras marcas): entrega personal en Cochabamba
	// y negociación/acuerdos de precio automatizados.
	route.Get("/perfumes/config", perfumecatalog.Config)
	route.Get("/perfumes", perfumecatalog.Index)
	route.Get("/perfumes/{product:slug}", perfumecatalog.Show)
	route.Post("/perfumes/offers", perfumeoffers.Store).
		Middleware(middleware.ThrottlePerMinute(3).WithLimits(rate.PerHour(10)).WithBucket("perfume-offers"))
	route.Get("/perfumes/agreements/{key}", perfumeoffers.Show).
		Middleware(middleware.ThrottlePerMinute(15).WithBucket("perfume-agreements"))
	route.Post("/perfumes/orders", perfumecheckout.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithLimits(rate.PerHour(30)).WithBucket("perfume-orders"))

	// Salón de belleza: el enlace que el salón pone en su bio de TikTok y
	// Facebook. Se reserva sin cuenta ni contraseña, así que cada puerta lleva su
	// límite por cliente.
	route.Get("/salon/config", salonpublic.Config)
	route.Get("/salon/availability", salonpublic.Availability).
		Middleware(middleware.ThrottlePerMinute(30).WithBucket("salon-availability"))
	route.Post("/salon/appointments", salonbookings.Store).
		Middleware(middleware.ThrottlePerMinute(5).WithLimits(rate.PerHour(20)).WithBucket("salon-bookings"))
	route.Get("/salon/appointments/{code}", salonbookings.Show).
		Middleware(middleware.ThrottlePerMinute(15).WithBucket("salon-appointments"))
	route.Post("/salon/appointments/{code}/voucher", salonbookingvouchers.Store).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("salon-vouchers"))

	// A dónde puede pagar un cliente por su cuenta. Son datos públicos: un QR
	// simple y el número de una cuenta no prueban nada por sí solos.
	route.Get("/payment-methods", paymentinstructions.Index)

	route.Post("/orders", checkout.Store).
		// Anyone can reserve stock until the sweep cancels it, so a burst of
		// orders is capped per client and per hour.
		Middleware(middleware.ThrottlePerMinute(10).WithLimits(rate.PerHour(30)).WithBucket("orders"))

	// Finding a lost order is the door of a customer who has no account and no
	// email, so it is also the door worth throttling hardest: the phone and the
	// code are a modest secret, and what they buy is the order's link.
	route.Post("/orders/find", orderlookup.Store).
		Middleware(middleware.ThrottlePerMinute(3).WithLimits(rate.PerHour(10)).WithBucket("order-find"))

	// Everything about one order needs the secret token its customer received,
	// or the account that placed it.
	orders := route.Prefix("/orders").Middleware(orderaccess.Token{})
	orders.Get("/{order}", checkout.Show)
	orders.Post("/{order}/qr", qrpayments.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("order-qr"))
	orders.Post("/{order}/voucher", vouchers.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("order-voucher"))
	orders.Get("/{order}/voucher", vouchers.Show)

	// Opening an account, signing in and recovering a password are what a
	// visitor without one can do, and each one is a door worth throttling.
	route.Post("/account", registrations.Store).
		Middleware(middleware.ThrottlePerMinute(5).WithLimits(rate.PerHour(20)).WithBucket("account"))
	route.Post("/account/session", customersessions.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("account-session"))
	route.Post("/account/password/forgot", customerpasswords.Store).
		Middleware(middleware.ThrottlePerMinute(3).WithBucket("account-forgot"))
	route.Post("/account/password/reset", customerpasswords.Update).
		Middleware(middleware.ThrottlePerMinute(5).WithBucket("account-reset"))

	// The rest of the account answers only to the browser's bearer token.
	mine := route.Prefix("/account").Middleware(auth.Via(customerauth.User))
	mine.Get("", account.Show)
	mine.Patch("", account.Update)
	mine.Delete("/session", customersessions.Destroy)
	mine.Get("/orders", customerorders.Index)
	mine.Post("/verification", emailverifications.Store).
		Middleware(middleware.ThrottlePerMinute(3).WithBucket("account-verification"))
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
