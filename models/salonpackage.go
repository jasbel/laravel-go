package models

import (
	"fmt"
	"time"

	"go.laravel.com/numeric"
)

// SalonBride es la persona principal de un paquete; las demás son acompañantes.
const SalonBride = "Novia"

const (
	SalonPackageBooked    = "booked"
	SalonPackageCancelled = "cancelled"
)

// SalonPackage es un paquete del catálogo: un precio por la novia y otro por
// cada acompañante, con los servicios que incluye cada una.
type SalonPackage struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	ImagePath   *string         `json:"image_path"`
	BasePrice   numeric.Decimal `json:"base_price"`
	PersonPrice numeric.Decimal `json:"person_price" db:",default"`
	Active      bool            `json:"active"`
	Public      bool            `json:"public"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Services    []SalonPackageService    `json:"services,omitzero" model:"has_many,foreign_key=package_id"`
	Commissions []SalonPackageCommission `json:"commissions,omitzero" model:"has_many,foreign_key=package_id"`
}

type SalonPackageService struct {
	ID           int64     `json:"id"`
	PackageID    int64     `json:"package_id"`
	ServiceID    int64     `json:"service_id"`
	ForCompanion bool      `json:"for_companion" db:",default"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Service *SalonService `json:"service,omitzero" model:"belongs_to"`
}

// SalonPackageCommission es el monto fijo que una especialista gana por un
// servicio dentro del paquete. Sin monto, gana en proporción.
type SalonPackageCommission struct {
	ID        int64           `json:"id"`
	PackageID int64           `json:"package_id"`
	ServiceID int64           `json:"service_id"`
	StylistID int64           `json:"stylist_id"`
	Amount    numeric.Decimal `json:"amount"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// SalonPackageBooking es la reserva de un paquete para un evento. La deuda vive
// aquí: sus citas no deben nada por separado.
type SalonPackageBooking struct {
	ID             int64           `json:"id"`
	PackageID      *int64          `json:"package_id"`
	PackageName    string          `json:"package_name"`
	ClientID       *int64          `json:"client_id"`
	ClientName     string          `json:"client_name"`
	ClientPhone    string          `json:"client_phone"`
	EventDate      string          `json:"event_date"`
	Source         string          `json:"source"`
	Companions     int64           `json:"companions" db:",default"`
	BasePrice      numeric.Decimal `json:"base_price"`
	PersonPrice    numeric.Decimal `json:"person_price"`
	Total          numeric.Decimal `json:"total"`
	PaidAmount     numeric.Decimal `json:"paid_amount" db:",default"`
	RefundedAmount numeric.Decimal `json:"refunded_amount" db:",default"`
	Status         string          `json:"status"`
	Notes          *string         `json:"notes"`
	CreatedByID    *int64          `json:"created_by_id"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	Lines        []SalonPackageLine    `json:"lines,omitzero" model:"has_many,foreign_key=booking_id"`
	Payments     []SalonPackagePayment `json:"payments,omitzero" model:"has_many,foreign_key=booking_id"`
	Appointments []SalonAppointment    `json:"appointments,omitzero" model:"has_many,foreign_key=package_booking_id"`
}

func (b SalonPackageBooking) Code() string {
	return fmt.Sprintf("PAQ-%06d", b.ID)
}

// Balance es lo que falta pagar del paquete.
func (b SalonPackageBooking) Balance() numeric.Decimal {
	balance := b.Total.Sub(b.PaidAmount)
	if b.Status == SalonPackageCancelled || balance.Sign() < 0 {
		return numeric.Decimal{}
	}

	return balance
}

// Refundable es lo que todavía se puede devolver.
func (b SalonPackageBooking) Refundable() numeric.Decimal {
	left := b.PaidAmount.Sub(b.RefundedAmount)
	if left.Sign() < 0 {
		return numeric.Decimal{}
	}

	return left
}

// SalonPackageLine es un servicio de una persona del paquete, con su parte del
// precio ya calculada. Mientras no tenga cita, está por agendar.
type SalonPackageLine struct {
	ID            int64           `json:"id"`
	BookingID     int64           `json:"booking_id"`
	Person        string          `json:"person"`
	ServiceID     *int64          `json:"service_id"`
	ServiceName   string          `json:"service_name"`
	Price         numeric.Decimal `json:"price"`
	IsExtra       bool            `json:"is_extra" db:",default"`
	AppointmentID *int64          `json:"appointment_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// SalonPackagePayment es plata de un paquete: un pago o una devolución.
type SalonPackagePayment struct {
	ID          int64           `json:"id"`
	BookingID   int64           `json:"booking_id"`
	Amount      numeric.Decimal `json:"amount"`
	Method      string          `json:"method"`
	IsRefund    bool            `json:"is_refund" db:",default"`
	Note        *string         `json:"note"`
	PaidDate    string          `json:"paid_date"`
	CreatedByID *int64          `json:"created_by_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to"`
}
