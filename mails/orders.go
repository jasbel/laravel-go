// Package mails holds the emails the store sends its customers and its own
// administrators.
package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

// OrderPlaced confirms an order to its customer, with the link that pays it.
// The link carries the order's secret token: the customer has no account, so
// this email is the only durable copy of their key to the order.
type OrderPlaced struct {
	Order    models.Order
	Token    string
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
