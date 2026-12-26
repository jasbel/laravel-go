// Package salonstockentries anota la mercadería que llega al salón: la cajera
// recibe los tubos y, si se pagaron de la caja, el gasto se anota solo.
package salonstockentries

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

type EntryForm struct {
	Packages numeric.Decimal `json:"packages"`
	Paid     numeric.Decimal `json:"paid"`
	Method   string          `json:"method"`
	Note     *string         `json:"note"`
}

func (f *EntryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rules.MaxChars(255)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.SalonProduct](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EntryForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ReceiveSalonStock(r, &product, actions.SalonStockEntry{
		Packages: form.Packages,
		Paid:     form.Paid,
		Method:   form.Method,
		Note:     form.Note,
		Receiver: models.CurrentUser(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Entrada de "+product.Label()+" anotada.")

	return web.Back()
}
