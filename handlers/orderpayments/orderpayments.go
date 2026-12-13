// Package orderpayments anota los abonos que la tienda cobra ella misma: la
// plata en efectivo o en mano que recibe cuando entrega en el viaje.
package orderpayments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type RecordPayment struct {
	Amount numeric.Decimal `json:"amount"`
	// Method es a dónde entró la plata, de las formas de pago de la tienda.
	// Vacío es efectivo o cualquier otro camino que la nota explique.
	Method *int64  `json:"payment_method_id"`
	Note   *string `json:"note"`
}

func (f *RecordPayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rules.Required).Label("el monto"),
		rule.Field(&f.Method, model.Exists[models.PaymentMethod]()).Label("la forma de pago"),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RecordPayment]()
	if err != nil {
		return web.Fail(err)
	}

	payment, err := actions.RecordPayment(r, &order, form.Amount, form.Method, form.Note, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Refresh(r, &order); err != nil {
		return web.Fail(err)
	}

	if order.IsSettled() {
		inertia.Flash(r, "toast", "Abono de Bs "+payment.Amount.String()+" anotado: el pedido quedó pagado.")
	} else {
		inertia.Flash(r, "toast", "Abono de Bs "+payment.Amount.String()+" anotado. Saldo: Bs "+models.Bolivianos(order.Balance()).String()+".")
	}

	return web.RedirectRoute("orders.show", "order", &order)
}
