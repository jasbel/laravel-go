// Package salonpackagebookings lleva las reservas de paquetes.
package salonpackagebookings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/backoffice"
	"app/models"
	"app/rules"
)

type BookingForm struct {
	PackageID  int64   `json:"package_id"`
	Name       string  `json:"name"`
	Phone      string  `json:"phone"`
	EventDate  string  `json:"event_date"`
	Source     string  `json:"source"`
	Companions int64   `json:"companions"`
	Notes      *string `json:"notes"`
}

func (f *BookingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PackageID, rules.Required, model.Exists[models.SalonPackage]()).Label("el paquete"),
		rule.Field(&f.Name, rules.Required, rules.MaxChars(150)).Label("el nombre de la clienta"),
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("el WhatsApp"),
		rule.Field(&f.EventDate, rules.Required, rules.MaxChars(10)).Label("el día del evento"),
		rule.Field(&f.Source, rules.Required, rules.OneOf(models.SalonSources...)).Label("el origen"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
	)
}

// row es una reserva en la lista, con su código y lo que falta.
type row struct {
	models.SalonPackageBooking
	Code    string `json:"code"`
	Balance string `json:"balance"`
}

func listed(booking models.SalonPackageBooking) row {
	return row{SalonPackageBooking: booking, Code: booking.Code(), Balance: models.Bolivianos(booking.Balance()).String()}
}

func Index(r *web.Request) *web.Response {
	stored, err := model.Query[models.SalonPackageBooking]().
		OrderByDesc("event_date").
		OrderByDesc("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	bookings := make([]row, len(stored))
	for i, booking := range stored {
		bookings[i] = listed(booking)
	}

	packages, err := model.Query[models.SalonPackage]().WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	clients, err := models.SalonClientBook(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Packages/Index", inertia.Props{
		"bookings": bookings,
		"packages": packages,
		"clients":  clients,
		"sources":  models.SalonSources,
		"today":    models.SalonToday(r),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BookingForm]()
	if err != nil {
		return web.Fail(err)
	}
	booking, err := actions.BookSalonPackage(r, actions.SalonPackageOrder{
		PackageID:  form.PackageID,
		Name:       form.Name,
		Phone:      form.Phone,
		EventDate:  form.EventDate,
		Source:     form.Source,
		Companions: form.Companions,
		Notes:      form.Notes,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Reserva "+booking.Code()+" creada.")

	return web.RedirectRoute("salon.package-bookings.show", "booking", booking.ID)
}

func Show(r *web.Request) *web.Response {
	booking, err := model.Query[models.SalonPackageBooking]().
		With("lines", "payments.created_by", "appointments.stylist").
		FromRoute(r, "booking")
	if err != nil {
		return web.Fail(err)
	}

	catalog, err := model.Query[models.SalonService]().WhereEq("active", true).OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).With("services").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	outings, err := model.Query[models.SalonOuting]().
		WhereEq("package_booking_id", booking.ID).
		With("stylists.stylist").
		OrderBy("outing_date").
		OrderBy("from_min").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	proposed := []models.SalonPackageCommission{}
	// Los montos propuestos son de la administradora.
	if booking.PackageID != nil && !models.CurrentUser(r).IsSalonCashier() {
		proposed, err = model.Query[models.SalonPackageCommission]().WhereEq("package_id", *booking.PackageID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Salon/Packages/Show", backoffice.SalonProps(r, inertia.Props{
		"booking":       listed(booking),
		"services":      catalog,
		"stylists":      stylists,
		"outings":       outings,
		"proposed":      proposed,
		"methods":       models.SalonPaymentMethods,
		"refundMethods": models.SalonOutflowMethods,
		"today":         models.SalonToday(r),
	}))
}
