// Package salonoutings reserva al equipo que va a domicilio a atender un
// paquete.
package salonoutings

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

type OutingForm struct {
	Date    string  `json:"date"`
	From    string  `json:"from"`
	To      string  `json:"to"`
	Address string  `json:"address"`
	Team    []int64 `json:"team"`
}

func (f *OutingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rules.Required, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.From, rules.Required, rules.MaxChars(5)).Label("la salida"),
		rule.Field(&f.To, rules.Required, rules.MaxChars(5)).Label("el regreso"),
		rule.Field(&f.Address, rules.Required, rules.MaxChars(255)).Label("la dirección"),
		rule.Field(&f.Team, rules.Required).Label("quiénes van"),
	)
}

func Store(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[OutingForm]()
	if err != nil {
		return web.Fail(err)
	}
	from, fromOK := models.SalonMinutes(form.From)
	to, toOK := models.SalonMinutes(form.To)
	if !fromOK || !toOK {
		return web.Invalid("from", "Escribe a qué hora salen y a qué hora vuelven.")
	}

	err = actions.ScheduleSalonPackageOuting(r, &booking, actions.SalonTeamOuting{
		Date:    form.Date,
		FromMin: from,
		ToMin:   to,
		Address: form.Address,
		Team:    form.Team,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Salida agendada.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	outing, err := model.FromRoute[models.SalonOuting](r, "outing")
	if err != nil {
		return web.Fail(err)
	}
	if outing.PackageBookingID == nil || *outing.PackageBookingID != booking.ID {
		return web.Invalid("outing", "Esa salida no es de esta reserva.")
	}
	if err := model.Delete(r, &outing); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Salida quitada.")

	return web.Back()
}
