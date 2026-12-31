package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func salonNotices(t *testing.T, client *laraveltest.Client) actions.SalonNotices {
	t.Helper()
	notices, err := actions.PendingSalonNotices(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return notices
}

func TestSalonNoticesFollowAnAppointment(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	service := salonService(client, "Corte", 60, "100.00", "0")
	rosa := salonStylist(client, "Rosa", 0, 24*60)
	lia := salonStylist(client, "Lía", 0, 24*60)
	ctx := client.Context()

	today, err := time.Parse(time.DateOnly, models.SalonToday(ctx))
	if err != nil {
		t.Fatal(err)
	}
	tomorrow := today.AddDate(0, 0, 1).Format(time.DateOnly)

	// Una reserva de la vitrina: nadie la vio y espera su seña.
	appointment, _, err := actions.BookSalonAppointment(ctx, actions.SalonBooking{
		ServiceIDs: []int64{service.ID}, StylistID: rosa.ID, Date: tomorrow, StartMin: 10 * 60,
		Name: "Carla", Phone: "70712345", Source: models.SalonSourceTikTok,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Sin seña todavía no es firme: solo es una reserva nueva.
	notices := salonNotices(t, client)
	if len(notices.NewBookings) != 1 || len(notices.Reminders) != 0 || len(notices.Stylists) != 0 {
		t.Fatalf("esperando seña: %+v", notices)
	}
	if err := model.Update(ctx, &appointment, db.Values{"status": models.SalonConfirmed}); err != nil {
		t.Fatal(err)
	}

	notices = salonNotices(t, client)
	if len(notices.NewBookings) != 1 || len(notices.Reminders) != 1 || len(notices.Stylists) != 1 {
		t.Fatalf("faltan avisos: %+v", notices)
	}

	path := fmt.Sprintf("/salon/appointments/%d/notices", appointment.ID)
	for _, kind := range []string{"seen", "reminder", "stylist"} {
		client.ActingAs(&admin).Post(path, url.Values{"kind": {kind}}).AssertStatus(302)
	}
	client.ActingAs(&admin).Post(path, url.Values{"kind": {"otro"}}).AssertInvalid("kind")
	if count := salonNotices(t, client).Count(); count != 0 {
		t.Fatalf("debía quedar al día: %d", count)
	}

	// Moverla a otra especialista reinicia el recordatorio y avisa a las dos.
	moved := chargedSalonAppointment(t, client, appointment.ID)
	if err := actions.RescheduleSalonAppointment(ctx, &moved, actions.SalonReschedule{Date: tomorrow, StartMin: 15 * 60, StylistID: lia.ID, By: &admin}); err != nil {
		t.Fatal(err)
	}
	notices = salonNotices(t, client)
	if len(notices.Reminders) != 1 || len(notices.Stylists) != 1 || len(notices.Released) != 1 || len(notices.NewBookings) != 0 {
		t.Fatalf("avisos al mover: %+v", notices)
	}
	if notices.Released[0].MovedFrom == nil || notices.Released[0].MovedFrom.Name != "Rosa" {
		t.Fatalf("debía avisarse a Rosa: %+v", notices.Released[0])
	}
	client.ActingAs(&admin).Post(path, url.Values{"kind": {"released"}}).AssertStatus(302)
	client.ActingAs(&admin).Post(path, url.Values{"kind": {"stylist"}}).AssertStatus(302)

	// Cancelada, la especialista tiene que saberlo y ya no se recuerda.
	cancelled := chargedSalonAppointment(t, client, appointment.ID)
	if err := actions.CancelSalonAppointment(ctx, &cancelled); err != nil {
		t.Fatal(err)
	}
	notices = salonNotices(t, client)
	if len(notices.Stylists) != 1 || len(notices.Reminders) != 0 || len(notices.Released) != 0 {
		t.Fatalf("avisos al cancelar: %+v", notices)
	}

	client.ActingAs(&admin).Get("/salon/notices").AssertOK().AssertProp("salonNotices", 1)
	cashier := salonCashier(client)
	client.ActingAs(&cashier).Get("/salon/notices").AssertOK()
}
