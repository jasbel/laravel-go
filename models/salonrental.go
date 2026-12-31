package models

import (
	"fmt"
	"time"

	"go.laravel.com/numeric"
)

const (
	SalonRentalReserved  = "reserved"
	SalonRentalDelivered = "delivered"
	SalonRentalReturned  = "returned"
	SalonRentalCancelled = "cancelled"
)

// Los movimientos de plata de un alquiler. La garantía no es venta: entra y sale
// de la caja, y solo lo retenido queda como ingreso.
const (
	SalonRentalRent       = "rent"
	SalonRentalRefund     = "refund"
	SalonRentalDepositIn  = "deposit_in"
	SalonRentalDepositOut = "deposit_out"
)

// SalonRentalCategories son las que se proponen; la dueña puede escribir otra.
var SalonRentalCategories = []string{"Vestidos", "Accesorios"}

// SalonRentalItem es algo que el salón alquila.
type SalonRentalItem struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Category    string          `json:"category"`
	Description *string         `json:"description"`
	ImagePath   *string         `json:"image_path"`
	Price       numeric.Decimal `json:"price"`
	// Deposit es la garantía que se sugiere pedir al entregar.
	Deposit   numeric.Decimal `json:"deposit" db:",default"`
	Units     int64           `json:"units" db:",default"`
	Active    bool            `json:"active"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type SalonRental struct {
	ID              int64           `json:"id"`
	ClientID        *int64          `json:"client_id"`
	ClientName      string          `json:"client_name"`
	ClientPhone     string          `json:"client_phone"`
	PickupDate      string          `json:"pickup_date"`
	DueDate         string          `json:"due_date"`
	DeliveredDate   *string         `json:"delivered_date"`
	ReturnedDate    *string         `json:"returned_date"`
	Status          string          `json:"status"`
	Total           numeric.Decimal `json:"total"`
	PaidAmount      numeric.Decimal `json:"paid_amount" db:",default"`
	RefundedAmount  numeric.Decimal `json:"refunded_amount" db:",default"`
	DepositReceived numeric.Decimal `json:"deposit_received" db:",default"`
	DepositReturned numeric.Decimal `json:"deposit_returned" db:",default"`
	RetainedAmount  numeric.Decimal `json:"retained_amount" db:",default"`
	RetainedReason  *string         `json:"retained_reason"`
	Notes           *string         `json:"notes"`
	CreatedByID     *int64          `json:"created_by_id"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Lines    []SalonRentalLine    `json:"lines,omitzero" model:"has_many,foreign_key=rental_id"`
	Payments []SalonRentalPayment `json:"payments,omitzero" model:"has_many,foreign_key=rental_id"`
}

func (r SalonRental) Code() string {
	return fmt.Sprintf("ALQ-%06d", r.ID)
}

// Balance es lo que falta pagar del alquiler; la garantía va aparte.
func (r SalonRental) Balance() numeric.Decimal {
	balance := r.Total.Sub(r.PaidAmount)
	if r.Status == SalonRentalCancelled || balance.Sign() < 0 {
		return numeric.Decimal{}
	}

	return balance
}

// Refundable es lo pagado del alquiler que todavía se puede devolver.
func (r SalonRental) Refundable() numeric.Decimal {
	left := r.PaidAmount.Sub(r.RefundedAmount)
	if left.Sign() < 0 {
		return numeric.Decimal{}
	}

	return left
}

// Late reporta si la clienta se pasó de la fecha y todavía no devolvió.
func (r SalonRental) Late(today string) bool {
	return r.Status == SalonRentalDelivered && r.DueDate < today
}

type SalonRentalLine struct {
	ID        int64           `json:"id"`
	RentalID  int64           `json:"rental_id"`
	ItemID    *int64          `json:"item_id"`
	ItemName  string          `json:"item_name"`
	Quantity  int64           `json:"quantity"`
	Price     numeric.Decimal `json:"price"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type SalonRentalPayment struct {
	ID          int64           `json:"id"`
	RentalID    int64           `json:"rental_id"`
	Kind        string          `json:"kind"`
	Amount      numeric.Decimal `json:"amount"`
	Method      string          `json:"method"`
	Note        *string         `json:"note"`
	PaidDate    string          `json:"paid_date"`
	CreatedByID *int64          `json:"created_by_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to"`
}

// Incoming reporta si el movimiento es plata que entra.
func (p SalonRentalPayment) Incoming() bool {
	return p.Kind == SalonRentalRent || p.Kind == SalonRentalDepositIn
}
