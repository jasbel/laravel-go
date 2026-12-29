package qrcancellations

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

	if err := actions.CancelQR(r, &payment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "QR anulado: ya nadie puede pagarlo.")

	return web.RedirectRoute("bank.qrs.index")
}
