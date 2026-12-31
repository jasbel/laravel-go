// Package salonclients es la base de clientas del salón: la ficha técnica de
// cada una y su historial de visitas, que se arma solo cada vez que alguien
// reserva con el mismo celular.
package salonclients

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/backoffice"
	"app/models"
	"app/rules"
)

type Filters struct {
	Search string `json:"q"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rules.MaxChars(40)).Label("la búsqueda"),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	clients := model.Query[models.SalonClient]().
		OrderByDesc("last_visit_at").
		OrderByDesc("visits_count").
		Limit(60)
	if query.Search != "" {
		pattern := "%" + query.Search + "%"
		clients = clients.WhereGroup(func(q *model.Builder[models.SalonClient]) *model.Builder[models.SalonClient] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("phone", pattern, false)
		})
	}

	found, err := clients.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Clients/Index", inertia.Props{
		"q":       query.Search,
		"clients": found,
	})
}

func Show(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.SalonClient](r, "client")
	if err != nil {
		return web.Fail(err)
	}

	// El historial sale del celular, no del id: las citas de siempre cuentan
	// aunque la ficha se haya creado después.
	appointments, err := model.Query[models.SalonAppointment]().
		WhereEq("client_phone", client.Phone).
		With("stylist", "items").
		OrderByDesc("appointment_date").
		OrderByDesc("start_min").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Clients/Show", backoffice.SalonProps(r, inertia.Props{
		"client":       client,
		"appointments": appointments,
	}))
}

type ClientForm struct {
	Name  string  `json:"name"`
	Notes *string `json:"notes"`
}

func (f *ClientForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(150)).Label("el nombre"),
		rule.Field(&f.Notes, rules.MaxChars(4000)).Label("la ficha técnica"),
	)
}

func Update(r *web.Request) *web.Response {
	client, err := model.FromRoute[models.SalonClient](r, "client")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ClientForm]()
	if err != nil {
		return web.Fail(err)
	}

	client.Name = form.Name
	client.Notes = trimNotes(form.Notes)
	if err := model.Save(r, &client); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ficha de "+client.Name+" guardada.")

	return web.Back()
}

func trimNotes(notes *string) *string {
	if notes == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*notes)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}
