// Package salonbalance muestra las cuentas del salón: lo que vendió, lo que
// entró a la caja, lo que salió y la utilidad; y cierra la caja del día con el
// arqueo del efectivo.
package salonbalance

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type Filters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rules.MaxChars(10)).Label("el desde"),
		rule.Field(&f.To, rules.MaxChars(10)).Label("el hasta"),
	)
}

func Show(r *web.Request) *web.Response {
	query, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	cashier := models.CurrentUser(r).IsSalonCashier()

	from, to := models.SalonRange(r, query.From, query.To)
	if cashier {
		from, to = models.SalonToday(r), models.SalonToday(r)
	}

	report, err := actions.SalonFinanceReport(r, from, to)
	if err != nil {
		return web.Fail(err)
	}
	if cashier {
		report = report.ForCashier()
	}

	// El arqueo es de un día: solo se ofrece cuando el rango es un solo día.
	var closure *models.SalonCashClosure
	if from == to {
		found, err := model.Query[models.SalonCashClosure]().WhereEq("closure_date", from).First(r)
		if err == nil {
			if cashier {
				found.CommissionsGenerated = numeric.Decimal{}
				found.NetProfit = numeric.Decimal{}
			}
			closure = &found
		}
	}

	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	// La lista de clientas con sus montos y comisiones es de la dueña.
	attendances := []actions.SalonAttendance{}
	if !cashier {
		attendances, err = actions.SalonAttendances(r, from, to)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Salon/Balance/Index", inertia.Props{
		"attendances": attendances,
		"from":        from,
		"to":          to,
		"report":      report,
		"closure":     closure,
		"settings":    settings,
		"cashier":     cashier,
	})
}

type ClosureForm struct {
	ClosureDate string          `json:"closure_date"`
	OpeningCash numeric.Decimal `json:"opening_cash"`
	CountedCash numeric.Decimal `json:"counted_cash"`
	Notes       *string         `json:"notes"`
}

func (f *ClosureForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClosureDate, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ClosureForm]()
	if err != nil {
		return web.Fail(err)
	}

	// La cajera cierra su día; rehacer un cierre viejo es cosa de la dueña.
	day := form.ClosureDate
	if !models.IsSalonDate(day) || models.CurrentUser(r).IsSalonCashier() {
		day = models.SalonToday(r)
	}

	closure, err := actions.CloseSalonDay(r, actions.SalonCashCount{
		Day:         day,
		OpeningCash: form.OpeningCash,
		CountedCash: form.CountedCash,
		Notes:       form.Notes,
		ClosedBy:    models.CurrentUser(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Caja del "+closure.ClosureDate+" cerrada.")

	return web.Redirect("/salon/balance?from=" + closure.ClosureDate + "&to=" + closure.ClosureDate)
}
