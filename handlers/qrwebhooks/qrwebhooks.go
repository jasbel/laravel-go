package qrwebhooks

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// Notification es el aviso del adquirente sobre un cobro. El sandbox manda
// {"reference": ...}; el Banco Económico nombra el QR que generó dentro del
// pago, {"payment": {"qrId": ...}}.
type Notification struct {
	Reference string `json:"reference"`
	Payment   struct {
		QRID string `json:"qrId"`
	} `json:"payment"`
}

// Answer lleva responseCode y message porque así espera el Banco Económico que
// le confirmen el aviso.
type Answer struct {
	Status       models.PaymentStatus `json:"status"`
	ResponseCode int                  `json:"responseCode"`
	Message      string               `json:"message"`
}

func (n *Notification) reference() string {
	if n.Reference != "" {
		return n.Reference
	}

	return n.Payment.QRID
}

// Store recibe el aviso del adquirente sobre un cobro. El aviso no prueba
// nada: solo nombra el cobro, por el que la aplicación le pregunta al
// adquirente antes de cambiar nada.
func Store(r *web.Request) *web.Response {
	secret := services.From(r).WebhookSecret
	if secret == "" && config.From(r).App.Env == config.Production {
		// Un webhook abierto deja que cualquiera concilie cualquier cobro; en
		// producción el adquirente tiene que identificarse.
		return web.Abort(http.StatusServiceUnavailable)
	}
	if secret != "" && !identified(r, secret) {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Bind[Notification]()
	if err != nil {
		return web.Fail(err)
	}
	if form.reference() == "" {
		return web.Invalid("reference", "El aviso del adquirente no trae la referencia del cobro.")
	}

	payment, err := model.Query[models.Payment]().WhereEq("qr_reference", form.reference()).Latest("id").First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Reconcile(r, &payment); err != nil {
		return web.Fail(err)
	}

	return web.JSON(Answer{Status: payment.Status})
}

// identified acepta el secreto en una cabecera, que es lo que manda un
// llamador que podemos configurar, o en la URL, que es todo lo que lleva el
// aviso del banco: el Banco Económico publica en la dirección que la tienda
// registró y no manda ninguna cabecera nuestra...
func identified(r *web.Request, secret string) bool {
	for _, sent := range []string{r.Header.Get("X-QR-Webhook-Secret"), r.PathValue("secret")} {
		if subtle.ConstantTimeCompare([]byte(sent), []byte(secret)) == 1 {
			return true
		}
	}

	return false
}
