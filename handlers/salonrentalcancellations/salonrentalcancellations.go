// Package salonrentalcancellations cancela reservas de alquiler.
package salonrentalcancellations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	rental, err := model.FromRoute[models.SalonRental](r, "rental")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.CancelSalonRental(r, &rental); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Alquiler cancelado.")

	return web.Back()
}
