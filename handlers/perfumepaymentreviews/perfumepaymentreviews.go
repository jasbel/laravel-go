// Package perfumepaymentreviews permite revisar comprobantes de pagos QR o
// transferencias subidos a pedidos de perfumería desde el panel de la esposa.
package perfumepaymentreviews

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type VerifyForm struct {
	Amount *numeric.Decimal `json:"amount"`
}

func (f *VerifyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rules.AtLeast(0)).Label("el monto"),
	)
}

type RejectForm struct {
	Reason string `json:"reason"`
}

func (f *RejectForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rules.Required, rules.MaxChars(300)).Label("el motivo"),
	)
}

func Show(r *web.Request) *web.Response {
	payment, _, err := loadPerfumePayment(r)
	if err != nil {
		return web.Fail(err)
	}
	if !payment.HasVoucher() {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *payment.VoucherPath)
}

func Store(r *web.Request) *web.Response {
	payment, order, err := loadPerfumePayment(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[VerifyForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.VerifyPayment(r, &payment, models.CurrentUser(r), form.Amount); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pago verificado.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}

func Destroy(r *web.Request) *web.Response {
	payment, order, err := loadPerfumePayment(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RejectForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RejectPayment(r, &payment, models.CurrentUser(r), form.Reason); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Comprobante rechazado.")

	return web.RedirectRoute("perfumes.orders.show", "order", &order)
}

func loadPerfumePayment(r *web.Request) (models.Payment, models.Order, error) {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return models.Payment{}, models.Order{}, err
	}

	order, err := model.Find[models.Order](r, payment.OrderID)
	if err != nil {
		return models.Payment{}, models.Order{}, err
	}
	if !order.IsPerfumeOrder() {
		return models.Payment{}, models.Order{}, web.Errorf(http.StatusNotFound, "No encontramos ese pago.")
	}

	return payment, order, nil
}
