// Package salonpackagecancellations cancela reservas de paquetes.
package salonpackagecancellations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CancelSalonPackage(r, &booking); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Reserva cancelada y horarios liberados.")

	return web.Back()
}
