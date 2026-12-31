// Package salonrentaldeliveries entrega lo alquilado.
package salonrentaldeliveries

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// DeliveryForm trae lo que se cobra al entregar: alquiler y garantía, los dos
// opcionales.
type DeliveryForm struct {
	Amount        numeric.Decimal `json:"amount"`
	Method        string          `json:"method"`
	DepositAmount numeric.Decimal `json:"deposit_amount"`
	DepositMethod string          `json:"deposit_method"`
}

func Store(r *web.Request) *web.Response {
	rental, err := model.FromRoute[models.SalonRental](r, "rental")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[DeliveryForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = actions.DeliverSalonRental(r, &rental,
		actions.SalonRentalMoney{Amount: form.Amount, Method: form.Method},
		actions.SalonRentalMoney{Amount: form.DepositAmount, Method: form.DepositMethod},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Entregado.")

	return web.Back()
}
