package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/rules"
)

// Los avisos que se pueden marcar como hechos sobre una cita.
const (
	SalonNoticeSeen     = "seen"
	SalonNoticeReminder = "reminder"
	SalonNoticeStylist  = "stylist"
	// SalonNoticeReleased es avisar a quien ya no tiene la cita.
	SalonNoticeReleased = "released"
)

var SalonNoticeKinds = []string{SalonNoticeSeen, SalonNoticeReminder, SalonNoticeStylist, SalonNoticeReleased}

// SalonNotices es lo que alguien del salón todavía tiene que mirar o mandar.
type SalonNotices struct {
	Tomorrow    string                    `json:"tomorrow"`
	NewBookings []models.SalonAppointment `json:"new_bookings"`
	Vouchers    []models.SalonPayment     `json:"vouchers"`
	Reminders   []models.SalonAppointment `json:"reminders"`
	Stylists    []models.SalonAppointment `json:"stylists"`
	Released    []models.SalonAppointment `json:"released"`
}

func (n SalonNotices) Count() int {
	return len(n.NewBookings) + len(n.Vouchers) + len(n.Reminders) + len(n.Stylists) + len(n.Released)
}

// PendingSalonNotices junta los avisos de hoy en adelante.
func PendingSalonNotices(ctx context.Context) (SalonNotices, error) {
	var notices SalonNotices

	today := models.SalonToday(ctx)
	day, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return notices, err
	}
	notices.Tomorrow = day.AddDate(0, 0, 1).Format(time.DateOnly)

	// Una cita que espera su seña todavía no es firme: no se recuerda ni se le
	// avisa a la especialista.
	firm := []models.SalonAppointmentStatus{models.SalonPending, models.SalonConfirmed}
	upcoming := func() *model.Builder[models.SalonAppointment] {
		return model.Query[models.SalonAppointment]().
			Where("appointment_date", ">=", today).
			With("stylist", "items", "outing.stylists.stylist").
			OrderBy("appointment_date").
			OrderBy("start_min")
	}

	notices.NewBookings, err = upcoming().
		WhereNull("seen_at").
		WhereIn("status", append([]models.SalonAppointmentStatus{models.SalonPendingDeposit}, firm...)).
		Get(ctx)
	if err != nil {
		return notices, err
	}
	notices.Vouchers, err = model.Query[models.SalonPayment]().
		WhereEq("status", models.SalonPaymentReview).
		With("appointment").
		Oldest("created_at").
		Get(ctx)
	if err != nil {
		return notices, err
	}
	notices.Reminders, err = upcoming().
		WhereEq("appointment_date", notices.Tomorrow).
		WhereNull("reminder_sent_at").
		WhereIn("status", firm).
		Get(ctx)
	if err != nil {
		return notices, err
	}
	notices.Stylists, err = upcoming().
		WhereNull("stylist_notified_at").
		WhereIn("status", append([]models.SalonAppointmentStatus{models.SalonCancelled}, firm...)).
		Get(ctx)
	if err != nil {
		return notices, err
	}
	notices.Released, err = upcoming().
		WhereNotNull("moved_from_stylist_id").
		With("moved_from").
		Get(ctx)

	return notices, err
}

// MarkSalonNotice anota que ese aviso ya está atendido.
func MarkSalonNotice(ctx context.Context, appointment *models.SalonAppointment, kind string) error {
	now := date.Now(ctx)
	var values db.Values
	switch kind {
	case SalonNoticeSeen:
		values = db.Values{"seen_at": now}
	case SalonNoticeReminder:
		values = db.Values{"reminder_sent_at": now}
	case SalonNoticeStylist:
		values = db.Values{"stylist_notified_at": now}
	case SalonNoticeReleased:
		values = db.Values{"moved_from_stylist_id": nil}
	default:
		return rules.Fail("kind", "Ese aviso no existe.")
	}

	return model.Update(ctx, appointment, values)
}
