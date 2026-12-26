// Package salonsalevoids anula las ventas de mostrador mal anotadas.
package salonsalevoids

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

type VoidForm struct {
	Reason string `json:"reason"`
}

func (f *VoidForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rules.Required, rules.MaxChars(400)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	sale, err := model.FromRoute[models.SalonSale](r, "sale")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[VoidForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.VoidSalonSale(r, sale, actions.SalonSaleVoid{
		Reason:    form.Reason,
		By:        models.CurrentUser(r),
		IP:        r.IP(),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Venta anulada: los productos volvieron al estante y quedó en la bitácora.")

	return web.Back()
}
