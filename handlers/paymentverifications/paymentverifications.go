package paymentverifications

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Verify es la palabra de quien revisa. Amount corrige el monto cuando el
// comprobante muestra otro abono que el que el cliente declaró; vacío confirma
// el declarado.
type Verify struct {
	Amount *numeric.Decimal `json:"amount"`
}

func Store(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Verify]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.VerifyPayment(r, &payment, models.CurrentUser(r), form.Amount); err != nil {
		return web.Fail(err)
	}

	order, err := model.Find[models.Order](r, payment.OrderID)
	if err != nil {
		return web.Fail(err)
	}

	if order.IsSettled() {
		inertia.Flash(r, "toast", "Pago verificado: el pedido quedó pagado.")
	} else {
		inertia.Flash(r, "toast", "Abono registrado: quedan Bs "+models.Bolivianos(order.Balance()).String()+" por cobrar.")
	}

	return web.RedirectRoute("payments.show", "payment", &payment)
}
