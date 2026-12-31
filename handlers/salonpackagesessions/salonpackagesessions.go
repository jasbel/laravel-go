// Package salonpackagesessions agenda las sesiones de un paquete.
package salonpackagesessions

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

type SessionForm struct {
	Lines       []int64    `json:"lines"`
	StylistID   int64      `json:"stylist_id"`
	Date        string     `json:"date"`
	Start       string     `json:"start"`
	Notes       *string    `json:"notes"`
	Commissions []Override `json:"commissions"`
}

// Override cambia el monto fijo que la especialista gana por una línea.
type Override struct {
	LineID int64           `json:"line_id"`
	Amount numeric.Decimal `json:"amount"`
}

func (f *SessionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Lines, rules.Required).Label("los servicios"),
		rule.Field(&f.StylistID, rules.Required, model.Exists[models.SalonStylist]()).Label("la especialista"),
		rule.Field(&f.Date, rules.Required, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Start, rules.Required, rules.MaxChars(5)).Label("la hora"),
		rule.Field(&f.Notes, rules.MaxChars(400)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SessionForm]()
	if err != nil {
		return web.Fail(err)
	}
	start, ok := models.SalonMinutes(form.Start)
	if !ok {
		return web.Invalid("start", "Escribe la hora, como 09:30.")
	}
	overrides := map[int64]numeric.Decimal{}
	// El monto de una sesión lo escribe solo la administradora.
	if !models.CurrentUser(r).IsSalonCashier() {
		for _, override := range form.Commissions {
			overrides[override.LineID] = override.Amount
		}
	}

	appointment, err := actions.ScheduleSalonPackageSession(r, &booking, actions.SalonPackageSession{
		LineIDs:     form.Lines,
		StylistID:   form.StylistID,
		Date:        form.Date,
		StartMin:    start,
		Commissions: overrides,
		Notes:       form.Notes,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sesión "+appointment.Code+" agendada.")

	return web.Back()
}
