// Package mails holds the emails the store sends its customers and its own
// administrators.
package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

// PaymentOption es una forma de pagar como la lee un correo, ya con la URL de
// su QR: una plantilla no sabe en qué disco vive la imagen.
type PaymentOption struct {
	models.PaymentMethod
	ImageURL string
}

// OrderPlaced confirms an order to its customer, with the link that pays it.
// The link carries the order's secret token: the customer has no account, so
// this email is the only durable copy of their key to the order.
type OrderPlaced struct {
	Order models.Order
	Token string
	// Options son las cuentas y los QR a los que el cliente puede pagar por su
	// cuenta. Van en el correo para que pueda transferir sin volver a la página.
	Options  []PaymentOption
	StoreURL string
}

func (m OrderPlaced) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{{Name: m.Order.CustomerName, Email: m.Order.CustomerEmail}},
		Subject: fmt.Sprintf("Tu pedido %s está confirmado", m.Order.Code()),
		View:    "mails.order-placed",
		Data:    m,
	}
}

// OrderReceived le avisa a la tienda de un pedido nuevo, que todavía no está
// pagado. Sin este aviso un pedido pendiente no le llega a nadie: mantiene su
// stock reservado hasta que caduca, y nadie puede escribirle al cliente para
// terminar la venta.
type OrderReceived struct {
	Order models.Order
	// AdminEmail es donde la tienda lee sus avisos; vacío no manda nada.
	AdminEmail string
}

func (m OrderReceived) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{{Email: m.AdminEmail}},
		Subject: fmt.Sprintf("Pedido nuevo %s, esperando el pago", m.Order.Code()),
		View:    "mails.order-received",
		Data:    m,
	}
}

// OrderPaid tells the customer their payment was confirmed. It links to the
// orders page rather than to the order itself: the secret token was handed
// out only once, in the confirmation email.
type OrderPaid struct {
	Order    models.Order
	StoreURL string
}

func (m OrderPaid) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{{Name: m.Order.CustomerName, Email: m.Order.CustomerEmail}},
		Subject: fmt.Sprintf("Recibimos el pago del pedido %s", m.Order.Code()),
		View:    "mails.order-paid",
		Data:    m,
	}
}
