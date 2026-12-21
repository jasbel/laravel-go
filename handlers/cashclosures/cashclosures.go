// Package cashclosures cierra la caja de un día con el arqueo del efectivo.
package cashclosures

import (
	"strconv"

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
	register, err := model.FromRoute[models.CashRegister](r, "register")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ClosureForm]()
	if err != nil {
		return web.Fail(err)
	}

	day := form.ClosureDate
	if !models.IsSalonDate(day) {
		day = models.SalonToday(r)
	}

	closure, err := actions.CloseCashDay(r, register, actions.CashCount{
		Day:         day,
		OpeningCash: form.OpeningCash,
		CountedCash: form.CountedCash,
		Notes:       form.Notes,
		ClosedBy:    models.CurrentUser(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Caja de «"+register.Name+"» del "+closure.ClosureDate+" cerrada.")

	return web.Redirect("/cash/" + strconv.FormatInt(register.ID, 10) + "?from=" + day + "&to=" + day)
}
