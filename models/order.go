package models

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/numeric"
)

type OrderStatus string

const (
	OrderPending   OrderStatus = "pending"
	OrderPaid      OrderStatus = "paid"
	OrderCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID                   int64           `json:"id"`
	Status               OrderStatus     `json:"status"`
	UserID               *int64          `json:"user_id"`
	CustomerName         string          `json:"customer_name"`
	CustomerEmail        string          `json:"customer_email"`
	CustomerPhone        *string         `json:"customer_phone"`
	CustomerCI           *string         `json:"customer_ci" db:"customer_ci"`
	CustomerCity         *string         `json:"customer_city"`
	DeliveryOptionID     *int64          `json:"delivery_option_id"`
	DeliveryOptionName   *string         `json:"delivery_option_name"`
	DeliveryOptionDetail *string         `json:"delivery_option_detail"`
	DeliveryNote         *string         `json:"delivery_note"`
	Total                numeric.Decimal `json:"total"`
	Currency             string          `json:"currency"`
	TokenHash            string          `json:"-"`
	PaidAt               *time.Time      `json:"paid_at"`
	CancelledAt          *time.Time      `json:"cancelled_at"`
	// DeliveredAt es cuándo el pedido llegó a las manos del cliente. La entrega
	// es en persona, así que un pedido pagado sigue pendiente hasta que alguien
	// la marca aquí.
	DeliveredAt *time.Time `json:"delivered_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User           *User           `json:"user,omitzero" model:"belongs_to"`
	DeliveryOption *DeliveryOption `json:"delivery_option,omitzero" model:"belongs_to"`
	Items          []OrderItem     `json:"items,omitzero" model:"has_many"`
	Payments       []Payment       `json:"payments,omitzero" model:"has_many"`
}

// BelongsTo reports whether the order was placed by the account of user.
func (o *Order) BelongsTo(user *User) bool {
	return user != nil && o.UserID != nil && *o.UserID == user.ID
}

func (o Order) Code() string {
	return fmt.Sprintf("PED-%06d", o.ID)
}

// OrderID reads back the order a code names, however the customer copied it:
// «PED-000123», «ped 123» or just «123». Zero means it names no order.
func OrderID(code string) int64 {
	id, err := strconv.ParseInt(onlyDigits(code), 10, 64)
	if err != nil {
		return 0
	}

	return id
}

// WhatsApp es el chat del cliente, que es por donde la tienda coordina cada
// entrega. Vacío cuando el pedido no guardó número.
func (o Order) WhatsApp() string {
	if o.CustomerPhone == nil {
		return ""
	}

	return WhatsAppLink(*o.CustomerPhone)
}

func (o *Order) IsPending() bool {
	return o.Status == OrderPending
}

// IsDelivered reporta si el pedido ya se entregó.
func (o *Order) IsDelivered() bool {
	return o.DeliveredAt != nil
}

// OpenPayment is the payment that still waits for the bank or for a review, if there is one.
func (o *Order) OpenPayment() *Payment {
	for i := range o.Payments {
		if o.Payments[i].IsOpen() {
			return &o.Payments[i]
		}
	}

	return nil
}

// NewToken creates the secret link of an order and the hash stored for it.
func NewToken() (token string, hash string) {
	token = rand.Text()

	return token, HashToken(token)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func (o *Order) TokenMatches(token string) bool {
	return token != "" && subtle.ConstantTimeCompare([]byte(HashToken(token)), []byte(o.TokenHash)) == 1
}

type OrderItem struct {
	ID          int64           `json:"id"`
	OrderID     int64           `json:"order_id"`
	ProductID   *int64          `json:"product_id"`
	VariantID   *int64          `json:"variant_id"`
	ProductName string          `json:"product_name"`
	Size        string          `json:"size"`
	UnitPrice   numeric.Decimal `json:"unit_price"`
	Quantity    int64           `json:"quantity"`
	Subtotal    numeric.Decimal `json:"subtotal"`
	// PackUnits dice de qué paquete salió la línea: una docena surtida deja
	// una línea por talla, todas con 12 aquí, y una venta por unidad lo deja
	// vacío.
	PackUnits *int64 `json:"pack_units"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
	Order   *Order   `json:"order,omitzero" model:"belongs_to"`
}
