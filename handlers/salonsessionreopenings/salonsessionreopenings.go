// Package salonsessionreopenings deshace una sesión marcada por error.
package salonsessionreopenings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	appointment, err := model.FromRoute[models.SalonAppointment](r, "appointment")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ReopenSalonPackageSession(r, &appointment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sesión reabierta.")

	return web.Back()
}
