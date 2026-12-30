package bankqrs

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Row struct {
	models.Payment
	Cancellable bool `json:"cancellable"`
}

// Index lista los QR que la tienda generó, del más nuevo al más viejo.
func Index(r *web.Request) *web.Response {
	payments, err := model.Query[models.Payment]().
		WhereNotNull("qr_reference").
		With("order").
		Latest("id").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]Row, 0, len(payments))
	for _, payment := range payments {
		// La imagen de cada QR pesa y la lista no la muestra.
		payment.QRPayload = nil
		rows = append(rows, Row{Payment: payment, Cancellable: actions.CanCancelQR(r, payment)})
	}

	return inertia.Render("Bank/QRs", inertia.Props{"qrs": rows})
}
