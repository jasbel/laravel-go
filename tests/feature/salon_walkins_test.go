package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func salonCashier(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.SalonCashier))
}

// lastWalkIn trae la última atención registrada con sus líneas y pagos.
func lastWalkIn(t *testing.T, client *laraveltest.Client) models.SalonAppointment {
	t.Helper()

	appointment, err := model.Query[models.SalonAppointment]().
		With("items", "payments").
		OrderByDesc("id").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestCashierRegistersAWalkInAlreadyCharged(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	dye := salonService(client, "Tinte completo", 120, "250.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	lia := salonStylist(client, "Lía", 9*60, 18*60)

	client.ActingAs(&cashier).Get("/salon/walkins").AssertOK().AssertInertia("Salon/WalkIns/Index")

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Ana Pérez"},
		"phone":                {"707 11 234"},
		"source":               {models.SalonSourceTikTok},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"items[1][service_id]": {fmt.Sprint(dye.ID)},
		"items[1][stylist_id]": {fmt.Sprint(lia.ID)},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"200.00"},
		"payments[1][method]":  {models.SalonQR},
		"payments[1][amount]":  {"130.00"},
	}).AssertRedirect("/salon/walkins")

	done := lastWalkIn(t, client)
	if done.Status != models.SalonCompleted || done.AppointmentDate != models.SalonToday(client.Context()) {
		t.Fatalf("la atención no quedó cobrada hoy: %+v", done)
	}
	if done.Code != models.NewSalonCode(done.ID) || done.Source != models.SalonSourceTikTok {
		t.Fatalf("la atención quedó sin código o sin origen: %s, %s", done.Code, done.Source)
	}
	if done.Total.Cmp(numeric.MustParse("330")) != 0 || done.PaidAmount.Cmp(numeric.MustParse("330")) != 0 {
		t.Fatalf("el cobro quedó mal: total %s, cobrado %s", done.Total, done.PaidAmount)
	}
	if done.EndMin-done.StartMin != 180 && done.StartMin != 0 {
		t.Fatalf("la duración no quedó en la agenda: %d a %d", done.StartMin, done.EndMin)
	}
	if len(done.Items) != 2 || len(done.Payments) != 2 {
		t.Fatalf("la atención debía tener dos servicios y dos pagos: %d y %d", len(done.Items), len(done.Payments))
	}
	for _, item := range done.Items {
		if item.CommissionAmount.Sign() <= 0 {
			t.Fatalf("la comisión de %s no se congeló", item.ServiceName)
		}
	}

	salonClient, err := model.Query[models.SalonClient]().WhereEq("phone", "70711234").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if salonClient.VisitsCount != 1 || done.ClientID == nil || *done.ClientID != salonClient.ID {
		t.Fatalf("la visita no se sumó a la ficha de la clienta: %+v", salonClient)
	}

	client.ActingAs(&cashier).Get("/salon/walkins").AssertOK().
		AssertProp("totals.count", 1).
		AssertProp("totals.cash", "200").
		AssertProp("totals.qr", "130").
		AssertProp("attended.0.client_name", "Ana Pérez").
		AssertProp("clients.0.phone", "70711234")

	// El buscador de la agenda ofrece las mismas clientas.
	client.ActingAs(&cashier).Get("/salon/agenda").AssertOK().AssertProp("clients.0.name", "Ana Pérez")
}

func TestWalkInWithoutPhoneStaysOffTheClientBook(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Señora de paso"},
		"source":               {models.SalonSourceWalkIn},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"items[0][price]":      {"60.00"},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"60.00"},
	}).AssertRedirect("/salon/walkins")

	done := lastWalkIn(t, client)
	if done.ClientID != nil || done.ClientPhone != "" {
		t.Fatalf("una clienta sin celular no debía entrar a la base: %+v", done)
	}
	if done.Total.Cmp(numeric.MustParse("60")) != 0 {
		t.Fatalf("el precio cambiado en caja no se respetó: %s", done.Total)
	}

	count, err := model.Query[models.SalonClient]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("no debía crearse ninguna clienta, hay %d", count)
	}
}

func TestWalkInRejectsAnIncompleteLineWithoutSavingAnything(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	client.ActingAs(&cashier).From("/salon/walkins").Post("/salon/walkins", url.Values{
		"name":                 {"Ana"},
		"source":               {models.SalonSourceWalkIn},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {"0"},
	}).AssertInvalid("items")

	// Cobrar más de lo que suma la atención falla en el cobro, ya con la cita
	// creada: la transacción tiene que deshacerla.
	client.ActingAs(&cashier).From("/salon/walkins").Post("/salon/walkins", url.Values{
		"name":                 {"Ana"},
		"source":               {models.SalonSourceWalkIn},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"500.00"},
	}).AssertInvalid("payments")

	count, err := model.Query[models.SalonAppointment]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("una atención rechazada no debía quedar guardada, hay %d", count)
	}
}

func TestCashierStaysOutOfTheOwnersPartOfTheSalon(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	owner := salonAdmin(client)
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	client.ActingAs(&cashier).Get("/").AssertRedirect("/salon")
	client.ActingAs(&cashier).Get("/salon").AssertRedirect("/salon/walkins")

	client.ActingAs(&cashier).Get("/salon/agenda").AssertOK()
	client.ActingAs(&cashier).Get("/salon/clients").AssertOK()
	client.ActingAs(&cashier).Get("/salon/expenses").AssertOK()

	client.ActingAs(&cashier).Get("/salon/commissions").AssertForbidden()
	client.ActingAs(&cashier).Get("/salon/services").AssertForbidden()
	client.ActingAs(&cashier).Get("/salon/stylists").AssertForbidden()
	client.ActingAs(&cashier).Get("/salon/settings").AssertForbidden()
	client.ActingAs(&cashier).Patch(fmt.Sprintf("/salon/stylists/%d", rosa.ID), url.Values{"name": {"Otra"}}).AssertForbidden()
	client.ActingAs(&cashier).Get("/products").AssertForbidden()

	// La caja de la cajera es la de hoy, sin utilidad ni comisiones.
	client.ActingAs(&cashier).Get("/salon/balance?from=2026-01-01&to=2026-01-31").AssertOK().
		AssertProp("cashier", true).
		AssertProp("from", models.SalonToday(client.Context())).
		AssertProp("report.commissions_by_stylist", []any{}).
		AssertProp("report.net_profit", "0")

	client.ActingAs(&owner).Get("/salon/commissions").AssertOK()
	client.ActingAs(&owner).Get("/salon/balance").AssertOK().AssertProp("cashier", false)
}
