package sandboxpayments

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/services"
)

type Simulation struct {
	Outcome string `json:"outcome"`
}

func (f *Simulation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Outcome, rules.Required, rules.OneOf("paid", "underpaid", "rejected")).Label("el resultado"),
	)
}

// Store makes the sandbox bank act as the customer's bank app would.
func Store(r *web.Request) *web.Response {
	sandbox := services.From(r).Sandbox
	if sandbox == nil {
		return web.Abort(http.StatusNotFound)
	}

	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Simulation]()
	if err != nil {
		return web.Fail(err)
	}
	if payment.Status != models.PaymentPending || payment.QRReference == nil {
		return web.Invalid("outcome", "Solo se puede simular un QR que todavía espera el pago.")
	}

	reference := *payment.QRReference
	switch form.Outcome {
	case "paid":
		err = sandbox.Pay(reference, payment.Amount)
	case "underpaid":
		short := payment.Amount.Sub(numeric.MustParse("10"))
		if short.Sign() <= 0 {
			short = numeric.MustParse("1")
		}
		err = sandbox.Pay(reference, short)
	case "rejected":
		err = sandbox.Reject(reference, "Fondos insuficientes en la cuenta del cliente.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Reconcile(r, &payment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Banco sandbox: se simuló "+simulated[form.Outcome]+".")

	return web.RedirectRoute("payments.show", "payment", &payment)
}

var simulated = map[string]string{
	"paid":      "un cobro exitoso",
	"underpaid": "un cobro por un monto menor al del pedido",
	"rejected":  "un rechazo del cobro",
}
