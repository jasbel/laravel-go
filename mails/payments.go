package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

// PaymentNeedsReview warns the store's administrator that a payment waits for
// a person's decision: a voucher to confirm, or money that disagrees with the
// charge. Nobody else notices, and the order stays closed until it is resolved.
type PaymentNeedsReview struct {
	Order  models.Order
	Reason string
	// AdminEmail is where the store reads its warnings; empty sends nothing.
	AdminEmail string
}

func (m PaymentNeedsReview) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{{Email: m.AdminEmail}},
		Subject: fmt.Sprintf("El pago del pedido %s necesita tu revisión", m.Order.Code()),
		View:    "mails.payment-review",
		Data:    m,
	}
}

// OrderSold le avisa a la tienda que un pedido quedó pagado, para que la venta
// no espere a que alguien la note en el backoffice. Casi ningún cliente tiene
// correo, así que este es el único aviso que alguien recibe de un pedido pagado.
type OrderSold struct {
	Order models.Order
	// AdminEmail es donde la tienda lee sus avisos; vacío no manda nada.
	AdminEmail string
}

func (m OrderSold) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{{Email: m.AdminEmail}},
		Subject: fmt.Sprintf("Venta: el pedido %s está pagado", m.Order.Code()),
		View:    "mails.order-sold",
		Data:    m,
	}
}

// PaymentRejected tells the customer their payment was declined, and that they
// can ask for another QR from their order's page.
type PaymentRejected struct {
	Order    models.Order
	Reason   string
	StoreURL string
}

func (m PaymentRejected) Build() mail.Message {
	return mail.Message{
		To:      []mail.Address{{Name: m.Order.CustomerName, Email: m.Order.CustomerEmail}},
		Subject: fmt.Sprintf("No pudimos confirmar el pago del pedido %s", m.Order.Code()),
		View:    "mails.payment-rejected",
		Data:    m,
	}
}
