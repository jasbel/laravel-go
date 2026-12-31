package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestSalonHomeServiceTakesTheWholeTeamOut(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	makeup := salonService(client, "Maquillaje", 120, "300.00", "0")
	hair := salonService(client, "Peinado", 120, "200.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 19*60)
	ana := salonStylist(client, "Ana", 9*60, 19*60)
	eva := salonStylist(client, "Eva", 9*60, 19*60)
	day := salonTomorrow(client)

	// Sale antes de abrir: tres horas allá y media de viaje por lado.
	client.ActingAs(&owner).From("/salon/agenda").Post("/salon/appointments", url.Values{
		"services[]": {fmt.Sprint(makeup.ID), fmt.Sprint(hair.ID)}, "date": {day}, "start": {"08:00"},
		"name": {"Novia Paz"}, "phone": {"70712345"}, "source": {"whatsapp"}, "no_deposit": {"1"},
		"at_home": {"1"}, "address": {"Av. Arce 123"},
		"team[0]": {fmt.Sprint(rosa.ID)}, "team[1]": {fmt.Sprint(ana.ID)},
		"duration": {"3:00"}, "travel_minutes": {"30"},
	}).AssertRedirect("/salon/agenda?date=" + day)

	appointment, err := model.Query[models.SalonAppointment]().With("outing.stylists").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	outing := appointment.Outing
	if outing == nil || outing.FromMin != 7*60+30 || outing.ToMin != 11*60+30 || len(outing.Stylists) != 2 {
		t.Fatalf("salida = %+v", outing)
	}
	if appointment.EndMin != 11*60 {
		t.Fatalf("fin = %d", appointment.EndMin)
	}

	// Ana no encabeza la cita, pero tampoco está en el salón.
	problem, err := actions.SalonSlotProblem(client.Context(), ana.ID, day, 10*60, 11*60, 0)
	if err != nil {
		t.Fatal(err)
	}
	if problem == "" {
		t.Fatal("Ana debería estar fuera")
	}
	available, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date: day, ServiceIDs: []int64{makeup.ID}, StylistID: ana.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(available.Slots) == 0 || available.Slots[0].StartMin < 11*60+30 {
		t.Fatalf("turnos = %+v", available.Slots)
	}
	if free, err := actions.SalonSlotIsFree(client.Context(), eva.ID, day, 10*60, 11*60, 0); err != nil || !free {
		t.Fatalf("Eva se quedó en el salón: %v %v", free, err)
	}

	// Moverla se lleva la salida; cancelarla libera al equipo.
	path := fmt.Sprintf("/salon/appointments/%d", appointment.ID)
	client.ActingAs(&owner).From(path).Post(path+"/reschedule", url.Values{
		"date": {day}, "start": {"14:00"}, "stylist_id": {fmt.Sprint(rosa.ID)},
	}).AssertRedirect(path)
	if free, _ := actions.SalonSlotIsFree(client.Context(), ana.ID, day, 15*60, 16*60, 0); free {
		t.Fatal("la salida no se movió con la cita")
	}

	client.ActingAs(&owner).From(path).Patch(path, url.Values{"status": {"cancelled"}}).AssertRedirect(path)
	if free, _ := actions.SalonSlotIsFree(client.Context(), ana.ID, day, 15*60, 16*60, 0); !free {
		t.Fatal("cancelada, Ana debería estar libre")
	}
}

func TestSalonHomeServiceRefusesABusyTeammate(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 19*60)
	ana := salonStylist(client, "Ana", 9*60, 19*60)
	day := salonTomorrow(client)
	booking := url.Values{
		"services[]": {fmt.Sprint(cut.ID)}, "date": {day}, "start": {"10:00"}, "stylist_id": {fmt.Sprint(ana.ID)},
		"name": {"Lucía"}, "phone": {"70712345"}, "source": {"whatsapp"}, "no_deposit": {"1"},
	}
	client.ActingAs(&owner).From("/salon/agenda").Post("/salon/appointments", booking).
		AssertRedirect("/salon/agenda?date=" + day)

	booking.Set("at_home", "1")
	booking.Set("address", "Calle 1")
	booking.Set("team[0]", fmt.Sprint(rosa.ID))
	booking.Set("team[1]", fmt.Sprint(ana.ID))
	client.ActingAs(&owner).From("/salon/agenda").Post("/salon/appointments", booking).AssertInvalid("team")

	client.AssertDatabaseCount("salon_outings", 0)
	client.AssertDatabaseCount("salon_appointments", 1)
}

func TestSalonPackageOutingHoldsTheTeamForItsSessions(t *testing.T) {
	client := tests.New(t)
	wedding := salonWeddingBooking(t, client)
	booking, rosa, lia := wedding.booking, wedding.rosa, wedding.lia
	day := salonTomorrow(client)
	ctx := client.Context()

	if err := actions.ScheduleSalonPackageOuting(ctx, &booking, actions.SalonTeamOuting{
		Date: day, FromMin: 6 * 60, ToMin: 9 * 60, Address: "Calle 1", Team: []int64{rosa.ID, lia.ID},
	}); err != nil {
		t.Fatal(err)
	}
	if free, err := actions.SalonSlotIsFree(ctx, lia.ID, day, 8*60, 9*60, 0); err != nil || free {
		t.Fatalf("Lía debería estar fuera: %v %v", free, err)
	}

	// La salida no estorba a las sesiones de su propio paquete.
	line, err := model.Query[models.SalonPackageLine]().WhereEq("booking_id", booking.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ScheduleSalonPackageSession(ctx, &booking, actions.SalonPackageSession{
		LineIDs: []int64{line.ID}, StylistID: rosa.ID, Date: day, StartMin: 7 * 60,
	}); err != nil {
		t.Fatal(err)
	}
}
