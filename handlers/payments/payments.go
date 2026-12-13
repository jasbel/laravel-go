package payments

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type Filters struct {
	Status models.PaymentStatus `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(
			"",
			models.PaymentPending,
			models.PaymentReview,
			models.PaymentPaid,
			models.PaymentRejected,
			models.PaymentExpired,
		)),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Status: models.PaymentReview}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	apparelOrders := model.Query[models.Order]().WhereEq("section", models.SectionApparel).Select("id")
	payments, err := model.Query[models.Payment]().
		WhereEq("status", filters.Status).
		WhereIn("order_id", apparelOrders).
		With("order").
		Oldest("created_at").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payments/Index", inertia.Props{
		"payments": payments,
		"status":   filters.Status,
		"sandbox":  services.From(r).Sandbox != nil,
	})
}

func Show(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}

	// A payment waiting for the bank may have been paid since the page was last opened.
	if err := actions.Reconcile(r, &payment); err != nil {
		return web.Fail(err)
	}

	payment, err = model.Query[models.Payment]().
		WithQuery("order.items.product.images", models.ImagesInOrder).
		With("order.payments.reviewed_by", "reviewed_by", "payment_method").
		Find(r, payment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payments/Show", inertia.Props{
		"payment":    payment,
		"hasVoucher": payment.HasVoucher(),
		"sandbox":    services.From(r).Sandbox != nil,
	})
}

func Voucher(r *web.Request) *web.Response {
	payment, err := model.FromRoute[models.Payment](r, "payment")
	if err != nil {
		return web.Fail(err)
	}
	if !payment.HasVoucher() {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *payment.VoucherPath)
}
