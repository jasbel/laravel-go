package qrwebhooks

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/services"
)

type Notification struct {
	Reference string `json:"reference"`
}

func (f *Notification) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rules.Required).Label("la referencia"))
}

// Store receives the acquirer's call about a charge. The call is no proof of
// payment: it only names the charge, which the application then asks the
// acquirer about before changing anything.
func Store(r *web.Request) *web.Response {
	if secret := services.From(r).WebhookSecret; secret != "" {
		got := r.Header.Get("X-QR-Webhook-Secret")
		if subtle.ConstantTimeCompare([]byte(got), []byte(secret)) != 1 {
			return web.Abort(http.StatusForbidden)
		}
	}

	form, err := r.Validate[Notification]()
	if err != nil {
		return web.Fail(err)
	}

	payment, err := model.Query[models.Payment]().WhereEq("qr_reference", form.Reference).Latest("id").First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Reconcile(r, &payment); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"status": string(payment.Status)})
}
