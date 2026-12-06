package paymentverifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.VerifyPayment(r, &payment, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pago verificado: el pedido pasó a pagado.")

	return web.RedirectRoute("payments.show", "payment", &payment)
}
