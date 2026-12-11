// Package orderlookup hands a customer back the link of an order they placed,
// which is how somebody who bought without an email finds their order again.
package orderlookup

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

// Window is how far back a customer may look for an order. Older orders are
// settled business, and leaving them out keeps this door small.
const Window = 30 * 24 * time.Hour

type Find struct {
	Phone string `json:"phone"`
	Code  string `json:"code"`
}

func (f *Find) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("el teléfono"),
		rule.Field(&f.Code, rules.Required, rules.MaxChars(20)).Label("el código del pedido"),
	)
}

// Store issues a new secret token for the order the phone and the code name.
// The old token was only ever stored as a hash, so there is nothing to resend:
// whoever proves the order this way becomes the one holding its link.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Find]()
	if err != nil {
		return web.Fail(err)
	}

	id := models.OrderID(form.Code)
	if id == 0 {
		return missing()
	}

	order, err := model.Query[models.Order]().
		WhereEq("id", id).
		WhereEq("customer_phone", models.NormalizePhone(form.Phone)).
		WhereGe("created_at", date.Now(r).Add(-Window)).
		First(r)
	if db.IsNotFound(err) {
		return missing()
	}
	if err != nil {
		return web.Fail(err)
	}

	token, err := actions.ReissueToken(r, &order)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"id": order.ID, "token": token})
}

// missing answers the same way whether the code names no order or the phone
// belongs to somebody else, so this page never confirms a stranger's number.
func missing() *web.Response {
	return web.Abortf(http.StatusNotFound, "No encontramos un pedido con esos datos. Revisa el número y el código.")
}
