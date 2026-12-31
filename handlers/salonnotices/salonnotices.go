// Package salonnotices es la lista de avisos pendientes del salón.
package salonnotices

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

type NoticeForm struct {
	Kind string `json:"kind"`
}

func (f *NoticeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rules.Required, rules.OneOf(actions.SalonNoticeKinds...)).Label("el aviso"),
	)
}

func Index(r *web.Request) *web.Response {
	notices, err := actions.PendingSalonNotices(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.LoadSalonSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Notices/Index", backoffice.SalonProps(r, inertia.Props{
		"notices": notices,
		"salon":   settings.Name,
	}))
}

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NoticeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MarkSalonNotice(r, &appointment, form.Kind); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
