package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/backoffice"
	"app/handlers/bankmovements"
	"app/handlers/bankpayments"
	"app/handlers/bankqrs"
	"app/handlers/bankreconciliations"
	"app/handlers/cashbalances"
	"app/handlers/cashclosures"
	"app/handlers/cashmovements"
	"app/handlers/cashregisters"
	"app/handlers/catalogs"
	"app/handlers/categories"
	"app/handlers/customerpasswords"
	"app/handlers/customerprices"
	"app/handlers/dashboard"
	"app/handlers/debts"
	"app/handlers/deliveryoptions"
	"app/handlers/emailverifications"
	"app/handlers/ordercancellations"
	"app/handlers/orderdeliveries"
	"app/handlers/orderpayments"
	"app/handlers/orders"
	"app/handlers/paymentmethods"
	"app/handlers/paymentrejections"
	"app/handlers/payments"
	"app/handlers/paymentverifications"
	"app/handlers/perfumeagreementapprovals"
	"app/handlers/perfumeagreementrejections"
	"app/handlers/perfumeagreements"
	"app/handlers/perfumecategories"
	"app/handlers/perfumedashboard"
	"app/handlers/perfumedeliveryoptions"
	"app/handlers/perfumeordercancellations"
	"app/handlers/perfumeorderdeliveries"
	"app/handlers/perfumeorderdiscounts"
	"app/handlers/perfumeorders"
	"app/handlers/perfumeordersettlements"
	"app/handlers/perfumepaymentreviews"
	"app/handlers/perfumeproducts"
	"app/handlers/perfumesettings"
	"app/handlers/pricerules"
	"app/handlers/productdrafts"
	"app/handlers/productimages"
	"app/handlers/productpresets"
	"app/handlers/productpublications"
	"app/handlers/products"
	"app/handlers/productsuggestions"
	"app/handlers/qrcancellations"
	"app/handlers/salonappointmentcorrections"
	"app/handlers/salonappointmentpayments"
	"app/handlers/salonappointments"
	"app/handlers/salonbalance"
	"app/handlers/salonbalanceexports"
	"app/handlers/salonblocks"
	"app/handlers/saloncheckouts"
	"app/handlers/salonclients"
	"app/handlers/saloncommissions"
	"app/handlers/salondashboard"
	"app/handlers/salonexpenses"
	"app/handlers/salonimports"
	"app/handlers/salonimporttemplates"
	"app/handlers/salonnotices"
	"app/handlers/salonoutings"
	"app/handlers/salonpackagebookings"
	"app/handlers/salonpackagecancellations"
	"app/handlers/salonpackagelines"
	"app/handlers/salonpackagepayments"
	"app/handlers/salonpackagerefunds"
	"app/handlers/salonpackages"
	"app/handlers/salonpackagesessions"
	"app/handlers/salonpayments"
	"app/handlers/salonproducts"
	"app/handlers/salonrefunds"
	"app/handlers/salonrentalcancellations"
	"app/handlers/salonrentaldeliveries"
	"app/handlers/salonrentalitems"
	"app/handlers/salonrentalpayments"
	"app/handlers/salonrentalrefunds"
	"app/handlers/salonrentalreturns"
	"app/handlers/salonrentals"
	"app/handlers/salonreschedules"
	"app/handlers/salonsalevoids"
	"app/handlers/salonservices"
	"app/handlers/salonsessioncompletions"
	"app/handlers/salonsessionreopenings"
	"app/handlers/salonsettings"
	"app/handlers/salonstockcounts"
	"app/handlers/salonstockentries"
	"app/handlers/salonstylisthours"
	"app/handlers/salonstylists"
	"app/handlers/salonstylistservices"
	"app/handlers/salonwalkins"
	"app/handlers/sandboxpayments"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/shops"
	"app/models"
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

	// Fuera del grupo de administradores: quien quedó con una sesión sin
	// permiso para el panel tiene que poder salir y entrar con otra cuenta.
	route.Middleware(auth.Authenticate{}).Post("/logout", sessions.Destroy).Name("logout")

	staff.Get("/", dashboard.Show).Name("dashboard")

	// La tienda principal es la ropa y los juguetes: comparten productos,
	// categorías, pedidos y cobros. Quien administra una de las dos entra.
	store := staff.Middleware(backoffice.MainStore{})

	store.Resource("products", routing.Resource{
		Index:   products.Index,
		Create:  products.Create,
		Store:   products.Store,
		Edit:    products.Edit,
		Update:  products.Update,
		Destroy: products.Destroy,
	})

	// Loading the inventory from a phone: the draft is created before the first
	// photo, and every step after that saves on its own.
	store.Get("/products/capture", productdrafts.Create).Name("productdrafts.create")
	store.Post("/products/drafts", productdrafts.Store).Name("productdrafts.store")
	store.Post("/products/presets", productpresets.Store).Name("productpresets.store")
	store.Patch("/products/drafts/{product}", productdrafts.Update).Name("productdrafts.update")
	store.Delete("/products/drafts/{product}", productdrafts.Destroy).Name("productdrafts.destroy")

	store.Prefix("/products/{product}").Name("products.").Resource("images", routing.Resource{
		Store:   productimages.Store,
		Update:  productimages.Update,
		Destroy: productimages.Destroy,
	})

	store.Post("/products/{product}/suggestion", productsuggestions.Store).Name("productsuggestions.store")
	store.Post("/products/{product}/publication", productpublications.Store).Name("productpublications.store")

	store.Resource("categories", routing.Resource{
		Index:   categories.Index,
		Store:   categories.Store,
		Update:  categories.Update,
		Destroy: categories.Destroy,
	})

	// El catálogo que la tienda arma para mandar por WhatsApp.
	store.Get("/catalogs", catalogs.Index).Name("catalogs.index")

	// Lo que sigue es solo de la ropa: los precios por docena, los mayoristas y
	// las opciones de entrega y cobro no aplican a los juguetes.
	apparel := store.Middleware(backoffice.Scope{Section: models.SectionApparel})

	// Los precios sugeridos y los precios acordados con cada cliente mayorista.
	apparel.Resource("pricerules", routing.Resource{
		Index:     pricerules.Index,
		Store:     pricerules.Store,
		Update:    pricerules.Update,
		Destroy:   pricerules.Destroy,
		Parameter: "pricerule",
	})

	apparel.Resource("customerprices", routing.Resource{
		Index:     customerprices.Index,
		Store:     customerprices.Store,
		Update:    customerprices.Update,
		Destroy:   customerprices.Destroy,
		Parameter: "customerprice",
	})

	// Las formas de pago que la tienda atiende a mano: el QR simple y las
	// cuentas bancarias que la vitrina muestra.
	apparel.Resource("paymentmethods", routing.Resource{
		Index:     paymentmethods.Index,
		Store:     paymentmethods.Store,
		Update:    paymentmethods.Update,
		Destroy:   paymentmethods.Destroy,
		Parameter: "paymentmethod",
	})

	// Las opciones fijas de entrega por ciudad que la vitrina ofrece en el checkout.
	apparel.Resource("deliveryoptions", routing.Resource{
		Index:     deliveryoptions.Index,
		Store:     deliveryoptions.Store,
		Update:    deliveryoptions.Update,
		Destroy:   deliveryoptions.Destroy,
		Parameter: "deliveryoption",
	})

	// Lo que los clientes le deben a la tienda, que es la cobranza de todos los
	// días: pagan por partes y casi todos deben algo.
	store.Get("/debts", debts.Index).Name("debts.index")
	store.Post("/debts", debts.Store).Name("debts.store")

	store.Get("/settings", settings.Index).Name("settings.index")
	store.Patch("/settings", settings.Update).Name("settings.update")

	store.Get("/orders", orders.Index).Name("orders.index")
	store.Get("/orders/{order}", orders.Show).Name("orders.show")
	store.Post("/orders/{order}/cancel", ordercancellations.Store).Name("ordercancellations.store")
	store.Post("/orders/{order}/payments", orderpayments.Store).Name("orderpayments.store")
	store.Post("/orders/{order}/delivery", orderdeliveries.Store).Name("orderdeliveries.store")
	store.Delete("/orders/{order}/delivery", orderdeliveries.Destroy).Name("orderdeliveries.destroy")

	store.Get("/payments", payments.Index).Name("payments.index")
	store.Get("/payments/{payment}", payments.Show).Name("payments.show")
	store.Get("/payments/{payment}/voucher", payments.Voucher).Name("payments.voucher")
	store.Post("/payments/{payment}/verification", paymentverifications.Store).Name("paymentverifications.store")
	store.Post("/payments/{payment}/rejection", paymentrejections.Store).Name("paymentrejections.store")

	// The sandbox bank exists outside production, so the backoffice can simulate it there.
	if cfg.App.Env != config.Production {
		store.Post("/payments/{payment}/sandbox", sandboxpayments.Store).Name("sandboxpayments.store")
	}

	// Sección de perfumería (Yanbal y otras marcas): acceso separado para tu esposa
	// y accesible también para administradores con alcance completo.
	perfumes := staff.Prefix("/perfumes").Name("perfumes.").Middleware(backoffice.Scope{Section: models.SectionPerfumes})
	perfumes.Get("", perfumedashboard.Show).Name("dashboard")

	perfumes.Resource("products", routing.Resource{
		Index:   perfumeproducts.Index,
		Create:  perfumeproducts.Create,
		Store:   perfumeproducts.Store,
		Edit:    perfumeproducts.Edit,
		Update:  perfumeproducts.Update,
		Destroy: perfumeproducts.Destroy,
	})

	perfumes.Resource("categories", routing.Resource{
		Index:   perfumecategories.Index,
		Store:   perfumecategories.Store,
		Update:  perfumecategories.Update,
		Destroy: perfumecategories.Destroy,
	})

	perfumes.Get("/agreements", perfumeagreements.Index).Name("agreements.index")
	perfumes.Get("/agreements/create", perfumeagreements.Create).Name("agreements.create")
	perfumes.Post("/agreements", perfumeagreements.Store).Name("agreements.store")
	perfumes.Get("/agreements/{agreement}", perfumeagreements.Show).Name("agreements.show")
	perfumes.Delete("/agreements/{agreement}", perfumeagreements.Destroy).Name("agreements.destroy")
	perfumes.Post("/agreements/{agreement}/approve", perfumeagreementapprovals.Store).Name("agreements.approve")
	perfumes.Post("/agreements/{agreement}/reject", perfumeagreementrejections.Store).Name("agreements.reject")

	perfumes.Get("/orders", perfumeorders.Index).Name("orders.index")
	perfumes.Get("/orders/{order}", perfumeorders.Show).Name("orders.show")
	perfumes.Post("/orders/{order}/settle", perfumeordersettlements.Store).Name("orders.settle")
	perfumes.Post("/orders/{order}/discount", perfumeorderdiscounts.Store).Name("orders.discount")
	perfumes.Post("/orders/{order}/cancel", perfumeordercancellations.Store).Name("orders.cancel")
	perfumes.Post("/orders/{order}/delivery", perfumeorderdeliveries.Store).Name("orders.delivery")
	perfumes.Delete("/orders/{order}/delivery", perfumeorderdeliveries.Destroy).Name("orders.undeliver")

	perfumes.Get("/payments/{payment}/voucher", perfumepaymentreviews.Show).Name("payments.voucher")
	perfumes.Post("/payments/{payment}/verification", perfumepaymentreviews.Store).Name("payments.verify")
	perfumes.Post("/payments/{payment}/rejection", perfumepaymentreviews.Destroy).Name("payments.reject")

	perfumes.Get("/settings", perfumesettings.Index).Name("settings.index")
	perfumes.Patch("/settings", perfumesettings.Update).Name("settings.update")
	perfumes.Post("/deliveryoptions", perfumedeliveryoptions.Store).Name("deliveryoptions.store")
	perfumes.Delete("/deliveryoptions/{deliveryoption}", perfumedeliveryoptions.Destroy).Name("deliveryoptions.destroy")

	// Salón de belleza: un negocio aparte dentro del mismo panel. No comparte
	// productos ni pedidos con la tienda, sino agenda, caja y comisiones.
	salon := staff.Prefix("/salon").Name("salon.").Middleware(backoffice.Scope{Section: models.SectionSalon})
	salon.Get("", salondashboard.Show).Name("dashboard")

	salon.Get("/agenda", salonappointments.Index).Name("agenda")
	salon.Post("/appointments", salonappointments.Store).Name("appointments.store")
	salon.Get("/appointments/{appointment}", salonappointments.Show).Name("appointments.show")
	salon.Patch("/appointments/{appointment}", salonappointments.Update).Name("appointments.update")
	salon.Post("/appointments/{appointment}/checkout", saloncheckouts.Store).Name("appointments.checkout")
	salon.Post("/appointments/{appointment}/payments", salonappointmentpayments.Store).Name("appointments.payments")
	salon.Post("/appointments/{appointment}/correction", salonappointmentcorrections.Store).Name("appointments.correction")
	salon.Post("/appointments/{appointment}/reschedule", salonreschedules.Store).Name("appointments.reschedule")
	salon.Post("/appointments/{appointment}/refunds", salonrefunds.Store).Name("appointments.refunds")

	salon.Post("/appointments/{appointment}/completion", salonsessioncompletions.Store).Name("appointments.completion")
	salon.Get("/packages", salonpackagebookings.Index).Name("package-bookings.index")
	salon.Post("/packages", salonpackagebookings.Store).Name("package-bookings.store")
	salon.Get("/packages/{booking}", salonpackagebookings.Show).Name("package-bookings.show")
	salon.Post("/packages/{booking}/payments", salonpackagepayments.Store).Name("package-bookings.payments")
	salon.Post("/packages/{booking}/sessions", salonpackagesessions.Store).Name("package-bookings.sessions")
	salon.Post("/packages/{booking}/lines", salonpackagelines.Store).Name("package-bookings.lines")
	salon.Delete("/packages/{booking}/lines/{line}", salonpackagelines.Destroy).Name("package-bookings.lines.destroy")
	salon.Post("/packages/{booking}/cancellation", salonpackagecancellations.Store).Name("package-bookings.cancellation")
	salon.Post("/packages/{booking}/refunds", salonpackagerefunds.Store).Name("package-bookings.refunds")
	salon.Post("/packages/{booking}/outings", salonoutings.Store).Name("package-bookings.outings")
	salon.Delete("/packages/{booking}/outings/{outing}", salonoutings.Destroy).Name("package-bookings.outings.destroy")
	salon.Get("/notices", salonnotices.Index).Name("notices.index")
	salon.Post("/appointments/{appointment}/notices", salonnotices.Store).Name("appointments.notices")
	salon.Get("/rentals", salonrentals.Index).Name("rentals.index")
	salon.Post("/rentals", salonrentals.Store).Name("rentals.store")
	salon.Get("/rentals/{rental}", salonrentals.Show).Name("rentals.show")
	salon.Post("/rentals/{rental}/payments", salonrentalpayments.Store).Name("rentals.payments")
	salon.Post("/rentals/{rental}/delivery", salonrentaldeliveries.Store).Name("rentals.delivery")
	salon.Post("/rentals/{rental}/return", salonrentalreturns.Store).Name("rentals.return")
	salon.Post("/rentals/{rental}/cancellation", salonrentalcancellations.Store).Name("rentals.cancellation")
	salon.Post("/rentals/{rental}/refunds", salonrentalrefunds.Store).Name("rentals.refunds")
	salon.Get("/products", salonproducts.Index).Name("products.index")
	salon.Get("/products/{product}", salonproducts.Show).Name("products.show")
	salon.Post("/products/{product}/entries", salonstockentries.Store).Name("products.entries")

	salon.Get("/walkins", salonwalkins.Index).Name("walkins.index")
	salon.Post("/walkins", salonwalkins.Store).Name("walkins.store")
	salon.Post("/sales/{sale}/void", salonsalevoids.Store).Name("sales.void")

	salon.Get("/expenses", salonexpenses.Index).Name("expenses.index")
	salon.Post("/expenses", salonexpenses.Store).Name("expenses.store")
	salon.Get("/expenses/{expense}/receipt", salonexpenses.Receipt).Name("expenses.receipt")

	// El balance del salón es su caja: si el administrador la apaga, desaparece.
	salonTill := salon.Middleware(backoffice.Till{Section: models.SectionSalon})
	salonTill.Get("/balance", salonbalance.Show).Name("balance.show")
	salonTill.Post("/balance", salonbalance.Store).Name("balance.store")

	salon.Get("/clients", salonclients.Index).Name("clients.index")
	salon.Get("/clients/{client}", salonclients.Show).Name("clients.show")
	salon.Patch("/clients/{client}", salonclients.Update).Name("clients.update")

	salon.Get("/payments/{payment}/voucher", salonpayments.Voucher).Name("payments.voucher")
	salon.Post("/payments/{payment}/verification", salonpayments.Verify).Name("payments.verify")
	salon.Post("/payments/{payment}/rejection", salonpayments.Reject).Name("payments.reject")

	// Lo que sigue es de la administradora: la cajera cobra y registra, pero no
	// toca comisiones, precios, especialistas ni ajustes.
	salonOwner := salon.Middleware(backoffice.SalonOwner{})
	salonOwner.Get("/balance/export", salonbalanceexports.Show).Name("balance.export")
	salonOwner.Get("/corrections", salonappointmentcorrections.Index).Name("corrections.index")
	salonOwner.Get("/imports", salonimports.Index).Name("imports.index")
	salonOwner.Post("/imports", salonimports.Store).Name("imports.store")
	salonOwner.Get("/imports/{kind}/template", salonimporttemplates.Show).Name("imports.template")
	salonOwner.Get("/commissions", saloncommissions.Index).Name("commissions.index")
	salonOwner.Post("/commissions", saloncommissions.Store).Name("commissions.store")
	salonOwner.Delete("/expenses/{expense}", salonexpenses.Destroy).Name("expenses.destroy")

	salonOwner.Post("/products", salonproducts.Store).Name("products.store")
	salonOwner.Patch("/products/{product}", salonproducts.Update).Name("products.update")
	salonOwner.Post("/products/{product}/counts", salonstockcounts.Store).Name("products.counts")

	salonOwner.Post("/appointments/{appointment}/reopening", salonsessionreopenings.Store).Name("appointments.reopening")
	salonOwner.Get("/package-catalog", salonpackages.Index).Name("packages.catalog")
	salonOwner.Post("/package-catalog", salonpackages.Store).Name("packages.store")
	salonOwner.Patch("/package-catalog/{package}", salonpackages.Update).Name("packages.update")
	salonOwner.Delete("/package-catalog/{package}", salonpackages.Destroy).Name("packages.destroy")

	salonOwner.Get("/rental-items", salonrentalitems.Index).Name("rental-items.index")
	salonOwner.Post("/rental-items", salonrentalitems.Store).Name("rental-items.store")
	salonOwner.Patch("/rental-items/{item}", salonrentalitems.Update).Name("rental-items.update")
	salonOwner.Delete("/rental-items/{item}", salonrentalitems.Destroy).Name("rental-items.destroy")

	salonOwner.Resource("services", routing.Resource{
		Index:   salonservices.Index,
		Store:   salonservices.Store,
		Update:  salonservices.Update,
		Destroy: salonservices.Destroy,
	})

	salonOwner.Resource("stylists", routing.Resource{
		Index:   salonstylists.Index,
		Store:   salonstylists.Store,
		Update:  salonstylists.Update,
		Destroy: salonstylists.Destroy,
	})

	salonOwner.Patch("/stylists/{stylist}/hours", salonstylisthours.Update).Name("stylists.hours")
	salonOwner.Patch("/stylists/{stylist}/services", salonstylistservices.Update).Name("stylists.services")
	salonOwner.Post("/blocks", salonblocks.Store).Name("blocks.store")
	salonOwner.Delete("/blocks/{block}", salonblocks.Destroy).Name("blocks.destroy")

	salonOwner.Get("/settings", salonsettings.Index).Name("settings.index")
	salonOwner.Patch("/settings", salonsettings.Update).Name("settings.update")

	// Las cajas son un módulo que el administrador general prende o apaga por
	// negocio. Cada caja la abre quien administra su negocio.
	staff.Middleware(backoffice.Owner{}).Resource("cashregisters", routing.Resource{
		Index:     cashregisters.Index,
		Store:     cashregisters.Store,
		Update:    cashregisters.Update,
		Destroy:   cashregisters.Destroy,
		Parameter: "register",
	})

	// Las marcas con tienda propia (nasdix.asbel.dev): solo muestran sus
	// productos, que la tienda general también vende.
	staff.Middleware(backoffice.Owner{}).Resource("shops", routing.Resource{
		Index:   shops.Index,
		Store:   shops.Store,
		Update:  shops.Update,
		Destroy: shops.Destroy,
	})

	// La cuenta del banco es de la tienda entera: solo la ve el administrador general.
	bank := staff.Prefix("/bank").Name("bank.").Middleware(backoffice.Owner{})
	bank.Get("/payments", bankpayments.Index).Name("payments.index")
	bank.Post("/reconciliations", bankreconciliations.Store).Name("reconciliations.store")
	bank.Get("/movements", bankmovements.Index).Name("movements.index")
	bank.Get("/qrs", bankqrs.Index).Name("qrs.index")
	bank.Post("/qrs/{payment}/cancellation", qrcancellations.Store).Name("qrcancellations.store")

	staff.Get("/cash", cashbalances.Index).Name("cash.index")

	till := staff.Prefix("/cash/{register}").Name("cash.").Middleware(backoffice.Till{})
	till.Get("", cashbalances.Show).Name("show")
	till.Post("/movements", cashmovements.Store).Name("movements.store")
	till.Delete("/movements/{movement}", cashmovements.Destroy).Name("movements.destroy")
	till.Get("/movements/{movement}/receipt", cashmovements.Receipt).Name("movements.receipt")
	till.Post("/closures", cashclosures.Store).Name("closures.store")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
