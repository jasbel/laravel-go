package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/backoffice"
	"app/handlers/catalogs"
	"app/handlers/categories"
	"app/handlers/customerpasswords"
	"app/handlers/customerprices"
	"app/handlers/dashboard"
	"app/handlers/deliveryoptions"
	"app/handlers/emailverifications"
	"app/handlers/ordercancellations"
	"app/handlers/orderdeliveries"
	"app/handlers/orders"
	"app/handlers/paymentmethods"
	"app/handlers/paymentrejections"
	"app/handlers/payments"
	"app/handlers/paymentverifications"
	"app/handlers/pricerules"
	"app/handlers/productdrafts"
	"app/handlers/productimages"
	"app/handlers/productpresets"
	"app/handlers/productpublications"
	"app/handlers/products"
	"app/handlers/productsuggestions"
	"app/handlers/sandboxpayments"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	// Two bridges for the links the store emails its customers: the pages that
	// act on them live in the storefront, which is another origin. The reset
	// route must be named password.reset with a {token}, because that is the
	// name auth.SendResetLinkWith builds its link from.
	route.Get("/recuperar/{token}", customerpasswords.Show).Name("password.reset")
	route.Get("/cuenta/verificar/{user}/{hash}", emailverifications.Show).Name("verification.customer")

	staff := route.Middleware(auth.Authenticate{}, backoffice.Admin{}).Limits(web.Limits{Uploads: 25 << 20})

	staff.Post("/logout", sessions.Destroy).Name("logout")
	staff.Get("/", dashboard.Show).Name("dashboard")

	staff.Resource("products", routing.Resource{
		Index:   products.Index,
		Create:  products.Create,
		Store:   products.Store,
		Edit:    products.Edit,
		Update:  products.Update,
		Destroy: products.Destroy,
	})

	// Loading the inventory from a phone: the draft is created before the first
	// photo, and every step after that saves on its own.
	staff.Get("/products/capture", productdrafts.Create).Name("productdrafts.create")
	staff.Post("/products/drafts", productdrafts.Store).Name("productdrafts.store")
	staff.Post("/products/presets", productpresets.Store).Name("productpresets.store")
	staff.Patch("/products/drafts/{product}", productdrafts.Update).Name("productdrafts.update")
	staff.Delete("/products/drafts/{product}", productdrafts.Destroy).Name("productdrafts.destroy")

	staff.Prefix("/products/{product}").Name("products.").Resource("images", routing.Resource{
		Store:   productimages.Store,
		Update:  productimages.Update,
		Destroy: productimages.Destroy,
	})

	staff.Post("/products/{product}/suggestion", productsuggestions.Store).Name("productsuggestions.store")
	staff.Post("/products/{product}/publication", productpublications.Store).Name("productpublications.store")

	staff.Resource("categories", routing.Resource{
		Index:   categories.Index,
		Store:   categories.Store,
		Update:  categories.Update,
		Destroy: categories.Destroy,
	})

	// El catálogo que la tienda arma para mandar por WhatsApp.
	staff.Get("/catalogs", catalogs.Index).Name("catalogs.index")

	// Los precios sugeridos y los precios acordados con cada cliente mayorista.
	staff.Resource("pricerules", routing.Resource{
		Index:     pricerules.Index,
		Store:     pricerules.Store,
		Update:    pricerules.Update,
		Destroy:   pricerules.Destroy,
		Parameter: "pricerule",
	})

	staff.Resource("customerprices", routing.Resource{
		Index:     customerprices.Index,
		Store:     customerprices.Store,
		Update:    customerprices.Update,
		Destroy:   customerprices.Destroy,
		Parameter: "customerprice",
	})

	// Las formas de pago que la tienda atiende a mano: el QR simple y las
	// cuentas bancarias que la vitrina muestra.
	staff.Resource("paymentmethods", routing.Resource{
		Index:     paymentmethods.Index,
		Store:     paymentmethods.Store,
		Update:    paymentmethods.Update,
		Destroy:   paymentmethods.Destroy,
		Parameter: "paymentmethod",
	})

	// Las opciones fijas de entrega por ciudad que la vitrina ofrece en el checkout.
	staff.Resource("deliveryoptions", routing.Resource{
		Index:     deliveryoptions.Index,
		Store:     deliveryoptions.Store,
		Update:    deliveryoptions.Update,
		Destroy:   deliveryoptions.Destroy,
		Parameter: "deliveryoption",
	})

	staff.Get("/orders", orders.Index).Name("orders.index")
	staff.Get("/orders/{order}", orders.Show).Name("orders.show")
	staff.Post("/orders/{order}/cancel", ordercancellations.Store).Name("ordercancellations.store")
	staff.Post("/orders/{order}/delivery", orderdeliveries.Store).Name("orderdeliveries.store")
	staff.Delete("/orders/{order}/delivery", orderdeliveries.Destroy).Name("orderdeliveries.destroy")

	staff.Get("/payments", payments.Index).Name("payments.index")
	staff.Get("/payments/{payment}", payments.Show).Name("payments.show")
	staff.Get("/payments/{payment}/voucher", payments.Voucher).Name("payments.voucher")
	staff.Post("/payments/{payment}/verification", paymentverifications.Store).Name("paymentverifications.store")
	staff.Post("/payments/{payment}/rejection", paymentrejections.Store).Name("paymentrejections.store")

	// The sandbox bank exists outside production, so the backoffice can simulate it there.
	if cfg.App.Env != config.Production {
		staff.Post("/payments/{payment}/sandbox", sandboxpayments.Store).Name("sandboxpayments.store")
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
