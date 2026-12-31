package models

import (
	"slices"
	"time"
)

// SalonOuting es una salida a domicilio: mientras dura, nadie del equipo está
// disponible, ni en el salón ni para otra salida.
type SalonOuting struct {
	ID         int64  `json:"id"`
	OutingDate string `json:"outing_date"`
	// FromMin y ToMin son la salida del salón y el regreso, con el viaje incluido.
	FromMin int64  `json:"from_min"`
	ToMin   int64  `json:"to_min"`
	Address string `json:"address"`
	// Una salida viene de una cita suelta o de una reserva de paquete.
	AppointmentID    *int64    `json:"appointment_id"`
	PackageBookingID *int64    `json:"package_booking_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Stylists       []SalonOutingStylist `json:"stylists,omitzero" model:"has_many,foreign_key=outing_id"`
	Appointment    *SalonAppointment    `json:"appointment,omitzero" model:"belongs_to"`
	PackageBooking *SalonPackageBooking `json:"package_booking,omitzero" model:"belongs_to,foreign_key=package_booking_id"`
}

type SalonOutingStylist struct {
	ID        int64     `json:"id"`
	OutingID  int64     `json:"outing_id"`
	StylistID int64     `json:"stylist_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Stylist *SalonStylist `json:"stylist,omitzero" model:"belongs_to"`
}

func (o SalonOuting) Includes(stylistID int64) bool {
	return slices.ContainsFunc(o.Stylists, func(member SalonOutingStylist) bool {
		return member.StylistID == stylistID
	})
}

// Active reporta si la salida sigue en pie: una cita caída o un paquete
// cancelado dejan libre al equipo.
func (o SalonOuting) Active() bool {
	if o.Appointment != nil {
		return o.Appointment.OccupiesAgenda()
	}

	return o.PackageBooking == nil || o.PackageBooking.Status != SalonPackageCancelled
}
