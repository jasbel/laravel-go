package models

import "time"

// PaymentMethodKind distingue las dos formas de pagar que la tienda atiende a
// mano: un QR fijo que sube una vez y queda público, y una cuenta bancaria que
// el cliente guarda en la app de su banco para transferir.
type PaymentMethodKind string

const (
	PaymentMethodQR   PaymentMethodKind = "qr"
	PaymentMethodBank PaymentMethodKind = "bank"
)

// AccountKinds son los tipos de cuenta que ofrecen los bancos del país.
var AccountKinds = []string{"Caja de ahorro", "Cuenta corriente"}

// PaymentMethod es una forma de pago que nadie confirma con el banco: el
// cliente paga por fuera y manda su comprobante, y una persona lo verifica.
type PaymentMethod struct {
	ID   int64             `json:"id"`
	Kind PaymentMethodKind `json:"kind"`
	Bank string            `json:"bank"`
	// Holder es el titular, y Document su NIT o CI: la app del banco los pide
	// para dar de alta la cuenta.
	Holder      string  `json:"holder"`
	Document    *string `json:"document"`
	Account     *string `json:"account"`
	AccountKind *string `json:"account_kind"`
	// ImagePath es la imagen del QR en el disco público, porque un QR simple no
	// tiene nada secreto que esconder.
	ImagePath *string   `json:"image_path"`
	Note      *string   `json:"note"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Label nombra la forma de pago en una pantalla o en un correo.
func (m *PaymentMethod) Label() string {
	if m.Kind == PaymentMethodQR {
		return "QR " + m.Bank
	}
	if m.Account != nil {
		return m.Bank + " " + *m.Account
	}

	return m.Bank
}
