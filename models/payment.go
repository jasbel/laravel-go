package models

import (
	"time"

	"go.laravel.com/numeric"
)

type PaymentStatus string

const (
	// PaymentPending waits for the customer to scan and pay the QR.
	PaymentPending PaymentStatus = "pending"
	// PaymentReview needs a person to decide: the amounts disagree or the customer sent a receipt.
	PaymentReview PaymentStatus = "review"
	PaymentPaid   PaymentStatus = "paid"
	// PaymentRejected was declined by the bank or by a reviewer, so the customer may try again.
	PaymentRejected PaymentStatus = "rejected"
	PaymentExpired  PaymentStatus = "expired"
)

// PaymentKind dice por dónde entró el abono, que es lo primero que pregunta
// quien revisa la cuenta de un cliente.
type PaymentKind string

const (
	PaymentQR      PaymentKind = "qr"
	PaymentVoucher PaymentKind = "voucher"
	// PaymentManual es la plata que la tienda cobró en mano y anotó ella misma.
	PaymentManual PaymentKind = "manual"
)

type Payment struct {
	ID      int64 `json:"id"`
	OrderID int64 `json:"order_id"`
	// Amount es el abono: lo que este pago cobra del pedido, no el total.
	Amount      numeric.Decimal `json:"amount"`
	Status      PaymentStatus   `json:"status"`
	Kind        PaymentKind     `json:"kind"`
	QRReference *string         `json:"qr_reference"`
	QRPayload   *string         `json:"qr_payload"`
	ExpiresAt   *time.Time      `json:"expires_at"`
	// QRCancelledAt es cuándo el banco anuló el QR: ya nadie puede pagarlo.
	QRCancelledAt *time.Time `json:"qr_cancelled_at"`
	// QRCollectedAt es cuándo la tienda mandó a revisión un cobro del banco:
	// quien lo resuelva después ya sabe que ese dinero entró.
	QRCollectedAt *time.Time `json:"qr_collected_at"`
	VoucherPath   *string    `json:"-"`
	// VoucherNote es el número de operación que escribió el cliente, y en un
	// abono cobrado en mano, la nota de la tienda sobre cómo lo recibió.
	VoucherNote *string `json:"voucher_note"`
	// PaymentMethodID es la cuenta o el QR al que el cliente dice haber pagado,
	// que es por dónde empieza quien revisa el comprobante.
	PaymentMethodID *int64     `json:"payment_method_id"`
	ReviewReason    *string    `json:"review_reason"`
	RejectionReason *string    `json:"rejection_reason"`
	ReviewedByID    *int64     `json:"reviewed_by_id"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	PaidAt          *time.Time `json:"paid_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Order         *Order         `json:"order,omitzero" model:"belongs_to"`
	ReviewedBy    *User          `json:"reviewed_by,omitzero" model:"belongs_to"`
	PaymentMethod *PaymentMethod `json:"payment_method,omitzero" model:"belongs_to"`
}

func (p *Payment) IsOpen() bool {
	return p.Status == PaymentPending || p.Status == PaymentReview
}

func (p *Payment) HasVoucher() bool {
	return p.VoucherPath != nil
}
