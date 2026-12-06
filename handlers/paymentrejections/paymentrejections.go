package paymentrejections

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

type Rejection struct {
	Reason string `json:"reason"`
}

func (f *Rejection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rules.Required, rules.MaxChars(500)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Rejection]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RejectPayment(r, &payment, models.CurrentUser(r), form.Reason); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pago rechazado: el cliente puede volver a intentar.")

	return web.RedirectRoute("payments.index")
}
