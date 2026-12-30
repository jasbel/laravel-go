// Package bankreconciliations acredita a pedido los QR que el banco cobró en un
// día, sin esperar a la conciliación de cada hora.
package bankreconciliations

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type Reconcile struct {
	Date string `json:"date"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Reconcile]()
	if err != nil {
		return web.Fail(err)
	}

	day, err := time.ParseInLocation(time.DateOnly, form.Date, models.SalonLocation())
	if err != nil {
		return web.Fail(rules.Fail("date", "Elige un día."))
	}

	if _, err := actions.ReconcileDay(r, day); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Día conciliado con el banco.")

	return web.Redirect("/bank/payments?date=" + day.Format(time.DateOnly))
}
