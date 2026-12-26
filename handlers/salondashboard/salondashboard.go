// Package salondashboard arma el panel del salón de belleza: lo que pasa hoy en
// la agenda, lo que entró a la caja y lo que falta revisar.
package salondashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	// La cajera no mira las cuentas del salón: su pantalla es el registro.
	if models.CurrentUser(r).IsSalonCashier() {
		return web.RedirectRoute("salon.walkins.index")
	}

	today := models.SalonToday(r)

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	appointments, err := model.Query[models.SalonAppointment]().
		WhereEq("appointment_date", today).
		With("stylist").
		OrderBy("start_min").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Las señas que esperan revisión son lo primero que mira la dueña: mientras
	// nadie las verifique, la clienta no sabe si su horario quedó reservado.
	reviews, err := model.Query[models.SalonPayment]().
		WhereEq("status", models.SalonPaymentReview).
		With("appointment").
		Oldest("created_at").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stylists, err := model.Query[models.SalonStylist]().WhereEq("active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Los números del día: cobrado, comisiones y utilidad, para abrir el panel
	// y saber en un vistazo cómo va.
	report, err := actions.SalonFinanceReport(r, today, today)
	if err != nil {
		return web.Fail(err)
	}

	// Los tintes que llegaron a su mínimo, para pedirlos antes de quedarse sin.
	products, err := model.Query[models.SalonProduct]().WhereEq("active", true).OrderBy("brand").OrderBy("shade").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	low := []models.SalonProduct{}
	for _, product := range products {
		if product.IsLow() {
			low = append(low, product)
		}
	}

	return inertia.Render("Salon/Dashboard", inertia.Props{
		"lowStock":     low,
		"today":        today,
		"settings":     settings,
		"appointments": appointments,
		"reviews":      reviews,
		"stylists":     stylists,
		"report":       report,
	})
}
