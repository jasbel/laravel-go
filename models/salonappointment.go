package models

import (
	"context"
	"crypto/subtle"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type SalonAppointmentStatus string

const (
	// SalonPendingDeposit espera la seña: reserva el horario hasta que vence.
	SalonPendingDeposit SalonAppointmentStatus = "pending_deposit"
	// SalonPending está agendada y no pidió seña; falta que el salón la confirme.
	SalonPending    SalonAppointmentStatus = "pending"
	SalonConfirmed  SalonAppointmentStatus = "confirmed"
	SalonInProgress SalonAppointmentStatus = "in_progress"
	SalonCompleted  SalonAppointmentStatus = "completed"
	SalonNoShow     SalonAppointmentStatus = "no_show"
	SalonCancelled  SalonAppointmentStatus = "cancelled"
	SalonExpired    SalonAppointmentStatus = "expired"
)

// SalonBusyStatuses son los estados que ocupan la agenda: mientras una cita esté
// en uno de ellos, nadie más puede tomar ese rato.
var SalonBusyStatuses = []SalonAppointmentStatus{
	SalonPendingDeposit,
	SalonPending,
	SalonConfirmed,
	SalonInProgress,
	SalonCompleted,
}

// De dónde llegó la clienta. Es lo que mide si la plata puesta en TikTok o
// Facebook volvió en citas.
const (
	SalonSourceTikTok    = "tiktok"
	SalonSourceFacebook  = "facebook"
	SalonSourceInstagram = "instagram"
	SalonSourceWhatsApp  = "whatsapp"
	SalonSourceWalkIn    = "walkin"
	SalonSourceRepeat    = "repeat"
	SalonSourceOther     = "other"
)

var SalonSources = []string{
	SalonSourceTikTok,
	SalonSourceFacebook,
	SalonSourceInstagram,
	SalonSourceWhatsApp,
	SalonSourceWalkIn,
	SalonSourceRepeat,
	SalonSourceOther,
}

// SalonSourceLabels nombra cada origen como lo lee la dueña en el balance.
var SalonSourceLabels = map[string]string{
	SalonSourceTikTok:    "TikTok",
	SalonSourceFacebook:  "Facebook",
	SalonSourceInstagram: "Instagram",
	SalonSourceWhatsApp:  "WhatsApp",
	SalonSourceWalkIn:    "Llegó al salón",
	SalonSourceRepeat:    "Clienta fija",
	SalonSourceOther:     "Otro",
}

// Los motivos de descuento que la caja ofrece. El motivo es obligatorio cuando
// hay rebaja, para que el balance diga por qué se dejó de cobrar.
var SalonDiscountReasons = []string{
	"Promo TikTok",
	"Clienta fija",
	"Combo",
	"Cortesía",
	"Otro",
}

// Por dónde entra o sale la plata. Separar efectivo de banco es lo que permite
// arquear la caja al cierre del día.
const (
	SalonCash     = "cash"
	SalonQR       = "qr"
	SalonTransfer = "transfer"
	SalonCard     = "card"
)

var SalonPaymentMethods = []string{SalonCash, SalonQR, SalonTransfer, SalonCard}

var SalonMethodLabels = map[string]string{
	SalonCash:     "Efectivo",
	SalonQR:       "QR",
	SalonTransfer: "Transferencia",
	SalonCard:     "Tarjeta",
}

// SalonOutflowMethods son las formas en que el salón paga: no cobra con tarjeta
// hacia afuera.
var SalonOutflowMethods = []string{SalonCash, SalonQR, SalonTransfer}

type SalonPaymentStatus string

const (
	// SalonPaymentReview es un comprobante de seña esperando que alguien lo mire.
	SalonPaymentReview   SalonPaymentStatus = "review"
	SalonPaymentPaid     SalonPaymentStatus = "paid"
	SalonPaymentRejected SalonPaymentStatus = "rejected"
)

// SalonClient es una clienta del salón, reconocida por su celular: con eso se
// arma sola la base de clientas fijas y su ficha técnica.
type SalonClient struct {
	ID           int64      `json:"id"`
	Name         string     `json:"name"`
	Phone        string     `json:"phone"`
	Notes        *string    `json:"notes"`
	FirstSource  string     `json:"first_source" db:",default"`
	VisitsCount  int64      `json:"visits_count" db:",default"`
	NoShowsCount int64      `json:"no_shows_count" db:",default"`
	LastVisitAt  *time.Time `json:"last_visit_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (c SalonClient) WhatsApp() string {
	return WhatsAppLink(c.Phone)
}

// SalonClientBook son las clientas que el buscador de la caja ofrece, las que
// vinieron hace menos primero. Un salón junta unos cientos, así que viajan todas
// y la pantalla filtra sin volver al servidor en cada tecla.
func SalonClientBook(ctx context.Context) ([]SalonClient, error) {
	return model.Query[SalonClient]().
		OrderByDesc("last_visit_at").
		OrderByDesc("id").
		Limit(2000).
		Get(ctx)
}

// SalonAppointment es un rato reservado con una especialista: lo que se va a hacer,
// cuánto cuesta y cuánto se cobró.
type SalonAppointment struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	TokenHash string `json:"-"`
	ClientID  *int64 `json:"client_id"`
	// El nombre y el celular quedan copiados en la cita: la ficha de la clienta
	// puede cambiar después y la cita debe seguir diciendo con quién fue.
	ClientName      string                 `json:"client_name"`
	ClientPhone     string                 `json:"client_phone"`
	StylistID       int64                  `json:"stylist_id"`
	AppointmentDate string                 `json:"appointment_date"`
	StartMin        int64                  `json:"start_min"`
	EndMin          int64                  `json:"end_min"`
	Status          SalonAppointmentStatus `json:"status"`
	Source          string                 `json:"source"`
	Campaign        *string                `json:"campaign"`
	DepositRequired numeric.Decimal        `json:"deposit_required" db:",default"`
	DepositExpires  *time.Time             `json:"deposit_expires_at" db:"deposit_expires_at"`
	Subtotal        numeric.Decimal        `json:"subtotal"`
	DiscountAmount  numeric.Decimal        `json:"discount_amount" db:",default"`
	DiscountReason  *string                `json:"discount_reason"`
	Total           numeric.Decimal        `json:"total"`
	PaidAmount      numeric.Decimal        `json:"paid_amount" db:",default"`
	RefundedAmount  numeric.Decimal        `json:"refunded_amount" db:",default"`
	Notes           *string                `json:"notes"`
	CompletedAt     *time.Time             `json:"completed_at"`
	CancelledAt     *time.Time             `json:"cancelled_at"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	// PackageBookingID marca una sesión de paquete: se cobra por el paquete.
	PackageBookingID *int64  `json:"package_booking_id"`
	PersonLabel      *string `json:"person_label"`
	// Las marcas de los avisos; vacías mientras falte mirar o mandar.
	SeenAt             *time.Time `json:"seen_at"`
	ReminderSentAt     *time.Time `json:"reminder_sent_at"`
	StylistNotifiedAt  *time.Time `json:"stylist_notified_at"`
	MovedFromStylistID *int64     `json:"moved_from_stylist_id"`

	Client  *SalonClient  `json:"client,omitzero" model:"belongs_to"`
	Stylist *SalonStylist `json:"stylist,omitzero" model:"belongs_to"`
	// MovedFrom es quien tenía la cita antes de moverla.
	MovedFrom *SalonStylist `json:"moved_from,omitzero" model:"belongs_to,foreign_key=moved_from_stylist_id"`
	// Outing existe cuando la cita es a domicilio.
	Outing   *SalonOuting           `json:"outing,omitzero" model:"has_one,foreign_key=appointment_id"`
	Items    []SalonAppointmentItem `json:"items,omitzero" model:"has_many,foreign_key=appointment_id"`
	Payments []SalonPayment         `json:"payments,omitzero" model:"has_many,foreign_key=appointment_id"`
}

func NewSalonCode(id int64) string {
	return fmt.Sprintf("CIT-%06d", id)
}

// SalonAppointmentID lee el número de una cita como sea que lo haya copiado la
// clienta: «CIT-000123», «cit 123» o «123». Cero significa que no nombra a ninguna.
func SalonAppointmentID(code string) int64 {
	id, err := strconv.ParseInt(onlyDigits(code), 10, 64)
	if err != nil {
		return 0
	}

	return id
}

func (a *SalonAppointment) TokenMatches(token string) bool {
	return token != "" && subtle.ConstantTimeCompare([]byte(HashToken(token)), []byte(a.TokenHash)) == 1
}

func (a SalonAppointment) WhatsApp() string {
	return WhatsAppLink(a.ClientPhone)
}

// StartsAt es la hora de inicio como la lee una persona: «09:30».
func (a SalonAppointment) StartsAt() string {
	return SalonClock(a.StartMin)
}

func (a SalonAppointment) EndsAt() string {
	return SalonClock(a.EndMin)
}

// Refundable es lo que todavía se le puede devolver a la clienta.
func (a SalonAppointment) Refundable() numeric.Decimal {
	left := a.PaidAmount.Sub(a.RefundedAmount)
	if left.Sign() < 0 {
		return numeric.Decimal{}
	}

	return left
}

// SalonRefund es anticipo devuelto a una clienta que no se atendió.
type SalonRefund struct {
	ID            int64           `json:"id"`
	AppointmentID int64           `json:"appointment_id"`
	Amount        numeric.Decimal `json:"amount"`
	Method        string          `json:"method"`
	Reason        string          `json:"reason"`
	RefundDate    string          `json:"refund_date"`
	CreatedByID   *int64          `json:"created_by_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to"`
}

// Balance es lo que falta cobrar de la cita.
func (a SalonAppointment) Balance() numeric.Decimal {
	// La deuda de una sesión de paquete vive en la reserva del paquete.
	if a.PackageBookingID != nil {
		return numeric.Decimal{}
	}
	balance := a.Total.Sub(a.PaidAmount)
	if balance.Sign() < 0 {
		return numeric.Decimal{}
	}

	return balance
}

// OccupiesAgenda reporta si la cita sigue tomando su rato en la agenda.
func (a SalonAppointment) OccupiesAgenda() bool {
	for _, status := range SalonBusyStatuses {
		if a.Status == status {
			return true
		}
	}

	return false
}

// IsOpen reporta si la cita todavía está por atenderse, que es lo que la agenda
// del día muestra con sus botones de cobro y recordatorio.
func (a SalonAppointment) IsOpen() bool {
	switch a.Status {
	case SalonPendingDeposit, SalonPending, SalonConfirmed, SalonInProgress:
		return true
	default:
		return false
	}
}

// SalonBusy acota una consulta a las citas que ocupan la agenda.
func SalonBusy(q *model.Builder[SalonAppointment]) *model.Builder[SalonAppointment] {
	return q.WhereIn("status", SalonBusyStatuses)
}

// SalonAppointmentItem es un servicio dentro de una atención. Guarda copia del
// precio, del costo de insumo y de la comisión, porque el balance de un día
// cerrado no debe cambiar si mañana sube el precio de lista.
type SalonAppointmentItem struct {
	ID              int64           `json:"id"`
	AppointmentID   int64           `json:"appointment_id"`
	ServiceID       *int64          `json:"service_id"`
	StylistID       int64           `json:"stylist_id"`
	ServiceName     string          `json:"service_name"`
	DurationMinutes int64           `json:"duration_minutes"`
	ListPrice       numeric.Decimal `json:"list_price"`
	DiscountAmount  numeric.Decimal `json:"discount_amount" db:",default"`
	NetPrice        numeric.Decimal `json:"net_price"`
	MaterialCost    numeric.Decimal `json:"material_cost" db:",default"`
	CommissionRate  numeric.Decimal `json:"commission_rate" db:",default"`
	// CommissionAmount es la comisión en bolivianos ya calculada. Se congela al
	// cobrar para que una liquidación pasada siga cuadrando.
	CommissionAmount numeric.Decimal `json:"commission_amount" db:",default"`
	PayoutID         *int64          `json:"payout_id"`
	// LineGroup une la línea de la principal con las de sus asistentes: el
	// precio del servicio se reparte entre ellas.
	LineGroup   int64 `json:"line_group" db:",default"`
	IsAssistant bool  `json:"is_assistant" db:",default"`
	// IsModel es una atención que no se cobra pero igual paga a la especialista.
	IsModel bool `json:"is_model" db:",default"`
	// CommissionFixed manda sobre el porcentaje cuando la línea paga bolivianos.
	CommissionFixed *numeric.Decimal `json:"commission_fixed"`
	CreatedAt       *time.Time       `json:"created_at"`

	Appointment *SalonAppointment `json:"appointment,omitzero" model:"belongs_to"`
	Service     *SalonService     `json:"service,omitzero" model:"belongs_to"`
	Stylist     *SalonStylist     `json:"stylist,omitzero" model:"belongs_to"`
}

// SalonPayment es plata que entró por una cita: la seña por QR, lo que se cobró
// en efectivo en el mostrador o una transferencia.
type SalonPayment struct {
	ID            int64              `json:"id"`
	AppointmentID int64              `json:"appointment_id"`
	Amount        numeric.Decimal    `json:"amount"`
	Method        string             `json:"method"`
	IsDeposit     bool               `json:"is_deposit" db:",default"`
	Status        SalonPaymentStatus `json:"status"`
	VoucherPath   *string            `json:"-"`
	ReferenceNote *string            `json:"reference_note"`
	RejectionNote *string            `json:"rejection_reason" db:"rejection_reason"`
	// PaidDate es con qué día de caja entra el ingreso, en hora de Bolivia.
	PaidDate     string     `json:"paid_date"`
	PaidAt       *time.Time `json:"paid_at"`
	ReviewedByID *int64     `json:"reviewed_by_id"`
	CreatedByID  *int64     `json:"created_by_id"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Appointment *SalonAppointment `json:"appointment,omitzero" model:"belongs_to"`
	ReviewedBy  *User             `json:"reviewed_by,omitzero" model:"belongs_to"`
	CreatedBy   *User             `json:"created_by,omitzero" model:"belongs_to"`
}

func (p SalonPayment) HasVoucher() bool {
	return p.VoucherPath != nil
}

// IsBank reporta si el pago entró por el banco y no por la caja de efectivo.
func (p SalonPayment) IsBank() bool {
	return p.Method != SalonCash
}
