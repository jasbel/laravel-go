// Package salonpackagelines suma y quita acompañantes y extras de una reserva.
package salonpackagelines

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// LineForm sin servicio suma una acompañante; con servicio, un extra.
type LineForm struct {
	Person    string `json:"person"`
	ServiceID int64  `json:"service_id"`
}

func Store(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[LineForm]()
	if err != nil {
		return web.Fail(err)
	}

	message := "Acompañante agregada."
	if form.ServiceID > 0 {
		err, message = actions.AddSalonPackageExtra(r, &booking, form.Person, form.ServiceID), "Extra agregado."
	} else {
		err = actions.AddSalonPackageCompanion(r, &booking)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", message)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	booking, err := model.FromRoute[models.SalonPackageBooking](r, "booking")
	if err != nil {
		return web.Fail(err)
	}
	line, err := model.FromRoute[models.SalonPackageLine](r, "line")
	if err != nil {
		return web.Fail(err)
	}
	if line.BookingID != booking.ID {
		return web.Fail(web.Errorf(404, "Ese servicio no es de esta reserva."))
	}
	if err := actions.RemoveSalonPackageLine(r, &booking, line); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Quitado de la reserva.")

	return web.Back()
}
