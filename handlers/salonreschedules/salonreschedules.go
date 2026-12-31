// Package salonreschedules mueve una cita abierta a otro día, hora o
// especialista.
package salonreschedules

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type RescheduleForm struct {
	Date      string `json:"date"`
	Start     string `json:"start"`
	StylistID int64  `json:"stylist_id"`
}

func (f *RescheduleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rules.Required, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Start, rules.Required, rules.MaxChars(5)).Label("la hora"),
		rule.Field(&f.StylistID, rule.When(f.StylistID > 0, model.Exists[models.SalonStylist]())).Label("la especialista"),
	)
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RescheduleForm]()
	if err != nil {
		return web.Fail(err)
	}
	start, ok := models.SalonMinutes(form.Start)
	if !ok {
		return web.Invalid("start", "Escribe la hora de la cita, como 09:30.")
	}

	err = actions.RescheduleSalonAppointment(r, &appointment, actions.SalonReschedule{
		Date:      form.Date,
		StartMin:  start,
		StylistID: form.StylistID,
		By:        models.CurrentUser(r),
		IP:        r.IP(),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cita reagendada.")

	return web.Back()
}
