package vouchers

import (
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/storefront"
)

type UploadVoucher struct {
	Voucher *web.Upload `json:"voucher"`
	Note    *string     `json:"note"`
	// Method es la forma de pago a la que el cliente dice haber pagado, de las
	// que la tienda ofrece. Llega vacía cuando pagó por otro lado.
	Method *int64 `json:"payment_method_id"`
	// Amount es cuánto abonó el cliente. Vacío es todo el saldo del pedido.
	Amount *numeric.Decimal `json:"amount"`
}

func (f *UploadVoucher) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Voucher, rules.Required, rules.Image, rules.MaxKB(5120)).Label("el comprobante"),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("la nota"),
		rule.Field(&f.Method, model.Exists[models.PaymentMethod]().Where("active", true)).Label("la forma de pago"),
	)
}

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UploadVoucher]()
	if err != nil {
		return web.Fail(err)
	}

	payment, err := actions.AttachVoucher(r, &order, form.Amount, form.Voucher, form.Note, form.Method)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(storefront.NewPayment(payment))
}

func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	payment, err := model.Related[models.Payment](&order, "payments").
		WhereNotNull("voucher_path").
		Latest("id").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r), *payment.VoucherPath)
}
