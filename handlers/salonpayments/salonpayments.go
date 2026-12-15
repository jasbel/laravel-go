// Package salonpayments revisa los comprobantes de las señas: los mira, los da
// por buenos o los rechaza diciendo por qué.
package salonpayments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

// Voucher sirve la captura que subió la clienta. Vive en el disco privado, así
// que solo sale por aquí, para quien administra el salón.
func Voucher(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.SalonPayment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	if !payment.HasVoucher() {
		return web.Abort(404)
	}

	return web.DiskFile(storage.Use("local"), *payment.VoucherPath)
}

func Verify(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.SalonPayment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.VerifySalonPayment(r, &payment, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Seña verificada y cita confirmada.")

	return web.Back()
}

type RejectionForm struct {
	Reason string `json:"reason"`
}

func (f *RejectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rules.Required, rules.MaxChars(255)).Label("el motivo"),
	)
}

func Reject(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.SalonPayment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RejectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RejectSalonPayment(r, &payment, form.Reason, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Comprobante rechazado. La clienta tiene más tiempo para mandar el correcto.")

	return web.Back()
}
