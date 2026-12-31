package storefront

import (
	"context"
	"time"

	"go.laravel.com/numeric"

	"app/models"
	"app/services"
)

// SalonServiceCard es un servicio como lo ve quien está reservando. No expone el
// costo del insumo ni el porcentaje de comisión, que son cuentas de la dueña.
type SalonServiceCard struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Category        string          `json:"category"`
	Description     *string         `json:"description"`
	Image           *string         `json:"image"`
	DurationMinutes int64           `json:"duration_minutes"`
	Price           numeric.Decimal `json:"price"`
	DepositAmount   numeric.Decimal `json:"deposit_amount"`
}

func NewSalonService(ctx context.Context, service models.SalonService) SalonServiceCard {
	card := SalonServiceCard{
		ID:              service.ID,
		Name:            service.Name,
		Category:        service.Category,
		Description:     service.Description,
		DurationMinutes: service.DurationMinutes,
		Price:           service.Price,
		DepositAmount:   service.DepositAmount,
	}
	if service.ImagePath != nil {
		url := services.Asset(ctx, *service.ImagePath)
		card.Image = &url
	}

	return card
}

func NewSalonPackage(ctx context.Context, pack models.SalonPackage) SalonPackageCard {
	card := SalonPackageCard{
		ID:          pack.ID,
		Name:        pack.Name,
		Description: pack.Description,
		Price:       pack.BasePrice,
		PersonPrice: pack.PersonPrice,
	}
	if pack.ImagePath != nil {
		url := services.Asset(ctx, *pack.ImagePath)
		card.Image = &url
	}

	return card
}

// SalonStylistCard es una especialista como la elige la clienta: su nombre y lo que
// hace mejor. El celular y la comisión se quedan adentro.
type SalonStylistCard struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Specialty *string `json:"specialty"`
	Color     string  `json:"color"`
	// ServiceIDs son los servicios que hace; vacío es que hace todos.
	ServiceIDs []int64 `json:"service_ids"`
}

func NewSalonStylist(stylist models.SalonStylist) SalonStylistCard {
	services := make([]int64, len(stylist.Services))
	for i, terms := range stylist.Services {
		services[i] = terms.ServiceID
	}

	return SalonStylistCard{
		ServiceIDs: services,
		ID:         stylist.ID,
		Name:       stylist.Name,
		Specialty:  stylist.Specialty,
		Color:      stylist.Color,
	}
}

// SalonConfig es lo que la página de reservas necesita saber del salón antes de
// mostrar el primer paso.
type SalonConfig struct {
	Name     string             `json:"name"`
	Address  string             `json:"address"`
	WhatsApp string             `json:"whatsapp"`
	Services []SalonServiceCard `json:"services"`
	Stylists []SalonStylistCard `json:"stylists"`
	// SlotStepMinutes y BookingDays dicen cada cuánto hay turnos y hasta cuántos
	// días adelante se puede reservar.
	SlotStepMinutes int64 `json:"slot_step_minutes"`
	BookingDays     int64 `json:"booking_days"`
	// MinDeposit es el anticipo más chico con el que se reserva.
	MinDeposit numeric.Decimal `json:"min_deposit"`
	// Packages son los paquetes que se muestran; se reservan por WhatsApp.
	Packages []SalonPackageCard `json:"packages"`
}

// SalonPackageCard es un paquete como lo ve la clienta.
type SalonPackageCard struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Image       *string         `json:"image"`
	Price       numeric.Decimal `json:"price"`
	PersonPrice numeric.Decimal `json:"person_price"`
}

// SalonQR son los datos con los que la clienta paga su seña. Es información
// pública: una imagen de QR y el nombre de un banco no prueban nada por sí solos.
type SalonQR struct {
	Image  *string `json:"image"`
	Bank   string  `json:"bank"`
	Holder string  `json:"holder"`
	Note   string  `json:"note"`
}

func NewSalonQR(ctx context.Context, settings models.SalonSettings) SalonQR {
	qr := SalonQR{Bank: settings.QRBank, Holder: settings.QRHolder, Note: settings.QRNote}
	if settings.QRImagePath != "" {
		url := services.Asset(ctx, settings.QRImagePath)
		qr.Image = &url
	}

	return qr
}

// SalonAppointmentItemView es un servicio dentro de la cita, como lo lee la clienta.
type SalonAppointmentItemView struct {
	Name            string          `json:"name"`
	DurationMinutes int64           `json:"duration_minutes"`
	Price           numeric.Decimal `json:"price"`
}

// SalonAppointmentView es la cita como la ve su dueña desde el enlace secreto.
type SalonAppointmentView struct {
	Code            string                     `json:"code"`
	Status          string                     `json:"status"`
	StatusLabel     string                     `json:"status_label"`
	Date            string                     `json:"date"`
	Start           string                     `json:"start"`
	End             string                     `json:"end"`
	StylistName     string                     `json:"stylist_name"`
	ClientName      string                     `json:"client_name"`
	Items           []SalonAppointmentItemView `json:"items"`
	Total           numeric.Decimal            `json:"total"`
	DepositRequired numeric.Decimal            `json:"deposit_required"`
	PaidAmount      numeric.Decimal            `json:"paid_amount"`
	// NeedsDeposit y DepositExpiresAt son lo que mueve la pantalla: mientras sea
	// verdadero, muestra el QR y el reloj que corre.
	NeedsDeposit     bool       `json:"needs_deposit"`
	DepositExpiresAt *time.Time `json:"deposit_expires_at"`
	DepositInReview  bool       `json:"deposit_in_review"`
	RejectionReason  *string    `json:"rejection_reason"`
	QR               *SalonQR   `json:"qr"`
	WhatsApp         string     `json:"whatsapp"`
	SalonName        string     `json:"salon_name"`
	SalonAddress     string     `json:"salon_address"`
}

// SalonStatusLabels nombra cada estado como lo entiende una clienta, que no sabe
// ni quiere saber los nombres internos.
var SalonStatusLabels = map[models.SalonAppointmentStatus]string{
	models.SalonPendingDeposit: "Esperando tu seña",
	models.SalonPending:        "Reservada, te confirmamos por WhatsApp",
	models.SalonConfirmed:      "Confirmada",
	models.SalonInProgress:     "En atención",
	models.SalonCompleted:      "Atendida",
	models.SalonNoShow:         "No asististe",
	models.SalonCancelled:      "Cancelada",
	models.SalonExpired:        "Vencida por falta de seña",
}

func NewSalonAppointment(ctx context.Context, appointment *models.SalonAppointment, settings models.SalonSettings) SalonAppointmentView {
	view := SalonAppointmentView{
		Code:            appointment.Code,
		Status:          string(appointment.Status),
		StatusLabel:     SalonStatusLabels[appointment.Status],
		Date:            appointment.AppointmentDate,
		Start:           appointment.StartsAt(),
		End:             appointment.EndsAt(),
		ClientName:      appointment.ClientName,
		Total:           appointment.Total,
		DepositRequired: appointment.DepositRequired,
		PaidAmount:      appointment.PaidAmount,
		WhatsApp:        models.WhatsAppLink(settings.WhatsApp),
		SalonName:       settings.Name,
		SalonAddress:    settings.Address,
	}
	if appointment.Stylist != nil {
		view.StylistName = appointment.Stylist.Name
	}

	for _, item := range appointment.Items {
		view.Items = append(view.Items, SalonAppointmentItemView{
			Name:            item.ServiceName,
			DurationMinutes: item.DurationMinutes,
			Price:           item.ListPrice,
		})
	}

	for _, payment := range appointment.Payments {
		switch payment.Status {
		case models.SalonPaymentReview:
			view.DepositInReview = true
		case models.SalonPaymentRejected:
			// Si el último comprobante fue rechazado, la clienta tiene que saber
			// por qué para mandar el correcto.
			view.RejectionReason = payment.RejectionNote
		}
	}

	view.NeedsDeposit = appointment.Status == models.SalonPendingDeposit && !view.DepositInReview
	if appointment.Status == models.SalonPendingDeposit {
		view.DepositExpiresAt = appointment.DepositExpires
		qr := NewSalonQR(ctx, settings)
		view.QR = &qr
	}

	return view
}
