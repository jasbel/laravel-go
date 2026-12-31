package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
	"app/tests"
)

type salonWedding struct {
	booking  models.SalonPackageBooking
	makeup   models.SalonService
	hair     models.SalonService
	rosa     models.SalonStylist
	lia      models.SalonStylist
	packaged models.SalonPackage
}

// salonWeddingBooking reserva un paquete de 500 la novia (maquillaje 200 y
// peinado 100 de lista) y 150 por una acompañante que lleva peinado. Lía tiene
// monto fijo en el peinado.
func salonWeddingBooking(t *testing.T, client *laraveltest.Client) salonWedding {
	t.Helper()

	w := salonWedding{
		makeup: salonService(client, "Maquillaje", 60, "200.00", "0"),
		hair:   salonService(client, "Peinado", 60, "100.00", "0"),
		rosa:   salonStylist(client, "Rosa", 0, 24*60),
		lia:    salonStylist(client, "Lía", 0, 24*60),
	}
	ctx := client.Context()
	w.packaged = models.SalonPackage{Name: "Boda", BasePrice: numeric.MustParse("500"), PersonPrice: numeric.MustParse("150"), Active: true}
	if err := model.Create(ctx, &w.packaged); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []models.SalonPackageService{
		{ServiceID: w.makeup.ID},
		{ServiceID: w.hair.ID},
		{ServiceID: w.hair.ID, ForCompanion: true},
	} {
		entry.PackageID = w.packaged.ID
		if err := model.Create(ctx, &entry); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Create(ctx, &models.SalonPackageCommission{
		PackageID: w.packaged.ID, ServiceID: w.hair.ID, StylistID: w.lia.ID, Amount: numeric.MustParse("45"),
	}); err != nil {
		t.Fatal(err)
	}

	booking, err := actions.BookSalonPackage(ctx, actions.SalonPackageOrder{
		PackageID: w.packaged.ID, Name: "Carla", Phone: "70712345",
		EventDate: models.SalonToday(ctx), Source: models.SalonSourceWalkIn, Companions: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	w.booking = booking

	return w
}

func salonPackageLines(t *testing.T, client *laraveltest.Client, booking models.SalonPackageBooking) []models.SalonPackageLine {
	t.Helper()

	lines, err := model.Query[models.SalonPackageLine]().WhereEq("booking_id", booking.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return lines
}

func salonSession(t *testing.T, client *laraveltest.Client, w salonWedding, stylist int64, start int64, lines ...int64) models.SalonAppointment {
	t.Helper()

	appointment, err := actions.ScheduleSalonPackageSession(client.Context(), &w.booking, actions.SalonPackageSession{
		LineIDs: lines, StylistID: stylist, Date: models.SalonToday(client.Context()), StartMin: start,
	})
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestSalonPackageSplitsThePriceAndPaysEachSpecialist(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	w := salonWeddingBooking(t, client)
	salonAmount(t, "total del paquete", w.booking.Total, "650")

	lines := salonPackageLines(t, client, w.booking)
	if len(lines) != 3 {
		t.Fatalf("debían quedar tres líneas: %+v", lines)
	}
	salonAmount(t, "parte del maquillaje", lines[0].Price, "333.33")
	salonAmount(t, "parte del peinado", lines[1].Price, "166.67")
	salonAmount(t, "acompañante", lines[2].Price, "150")

	bride := salonSession(t, client, w, w.rosa.ID, 9*60, lines[0].ID, lines[1].ID)
	companion := salonSession(t, client, w, w.lia.ID, 9*60, lines[2].ID)
	for _, id := range []int64{bride.ID, companion.ID} {
		client.ActingAs(&admin).Post(fmt.Sprintf("/salon/appointments/%d/completion", id), url.Values{}).AssertStatus(302)
	}

	done := chargedSalonAppointment(t, client, bride.ID)
	if done.Status != models.SalonCompleted || done.Balance().Sign() != 0 {
		t.Fatalf("la sesión debía quedar hecha y sin deuda: %s %s", done.Status, done.Balance())
	}
	// Proporcional: 40 % de Rosa sobre su parte.
	salonAmount(t, "comisión del maquillaje", done.Items[0].CommissionAmount, "133.33")
	// Monto fijo propuesto por el paquete para Lía.
	salonAmount(t, "comisión fija", chargedSalonAppointment(t, client, companion.ID).Items[0].CommissionAmount, "45")

	report, err := actions.SalonFinanceReport(client.Context(), done.AppointmentDate, done.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "ventas", report.NetSales, "650")
	salonAmount(t, "sin pagos todavía", report.CashIn, "0")
}

func TestSalonPackagePaymentsAndRefund(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	w := salonWeddingBooking(t, client)
	base := fmt.Sprintf("/salon/packages/%d", w.booking.ID)

	client.ActingAs(&admin).Post(base+"/payments", url.Values{"amount": {"700"}, "method": {models.SalonCash}}).AssertInvalid("amount")
	client.ActingAs(&admin).Post(base+"/payments", url.Values{"amount": {"200"}, "method": {models.SalonCash}}).AssertStatus(302)

	lines := salonPackageLines(t, client, w.booking)
	session := salonSession(t, client, w, w.rosa.ID, 9*60, lines[0].ID)

	client.ActingAs(&admin).Post(base+"/refunds", url.Values{"amount": {"50"}, "method": {models.SalonCash}, "note": {"se canceló la boda"}}).AssertStatus(409)
	client.ActingAs(&admin).Post(base+"/cancellation", url.Values{}).AssertStatus(302)
	client.ActingAs(&admin).Post(base+"/refunds", url.Values{"amount": {"300"}, "method": {models.SalonCash}, "note": {"se canceló la boda"}}).AssertInvalid("amount")
	client.ActingAs(&admin).Post(base+"/refunds", url.Values{"amount": {"50"}, "method": {models.SalonCash}, "note": {"se canceló la boda"}}).AssertStatus(302)

	if status := chargedSalonAppointment(t, client, session.ID).Status; status != models.SalonCancelled {
		t.Fatalf("la sesión debía cancelarse: %s", status)
	}
	today := models.SalonToday(client.Context())
	report, err := actions.SalonFinanceReport(client.Context(), today, today)
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "entró", report.CashIn, "200")
	salonAmount(t, "salió", report.CashOut, "50")
	salonAmount(t, "retenido", report.RetainedDeposits, "150")
}

func TestSalonPackageSessionCannotBeChargedAndCanBeReopened(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	w := salonWeddingBooking(t, client)
	lines := salonPackageLines(t, client, w.booking)
	session := salonSession(t, client, w, w.rosa.ID, 9*60, lines[0].ID)

	// La misma línea no se agenda dos veces.
	if _, err := actions.ScheduleSalonPackageSession(client.Context(), &w.booking, actions.SalonPackageSession{
		LineIDs: []int64{lines[0].ID}, StylistID: w.lia.ID, Date: session.AppointmentDate, StartMin: 15 * 60,
	}); err == nil {
		t.Fatal("la línea ya tenía cita")
	}
	if err := actions.TakeSalonAdvance(client.Context(), &session, actions.SalonCheckoutPayment{Amount: numeric.MustParse("10"), Method: models.SalonCash}); err == nil {
		t.Fatal("una sesión de paquete no recibe pagos")
	}

	complete := fmt.Sprintf("/salon/appointments/%d/completion", session.ID)
	client.ActingAs(&admin).Post(complete, url.Values{
		"lines[0][item_id]":                   {fmt.Sprint(chargedSalonAppointment(t, client, session.ID).Items[0].ID)},
		"lines[0][assistants][0][stylist_id]": {fmt.Sprint(w.lia.ID)},
		"lines[0][assistants][0][amount]":     {"100"},
	}).AssertStatus(302)
	if items := chargedSalonAppointment(t, client, session.ID).Items; len(items) != 2 {
		t.Fatalf("debía quedar la asistente: %+v", items)
	}

	client.ActingAs(&admin).Post(fmt.Sprintf("/salon/appointments/%d/reopening", session.ID), url.Values{}).AssertStatus(302)
	reopened := chargedSalonAppointment(t, client, session.ID)
	if reopened.Status != models.SalonConfirmed || len(reopened.Items) != 1 {
		t.Fatalf("no se reabrió: %+v", reopened)
	}
	salonAmount(t, "la parte vuelve entera", reopened.Items[0].NetPrice, "333.33")
}

func TestSalonPackageExtrasAndCompanions(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	w := salonWeddingBooking(t, client)
	base := fmt.Sprintf("/salon/packages/%d", w.booking.ID)

	client.ActingAs(&admin).Post(base+"/lines", url.Values{}).AssertStatus(302)
	client.ActingAs(&admin).Post(base+"/lines", url.Values{"person": {models.SalonBride}, "service_id": {fmt.Sprint(w.hair.ID)}}).AssertStatus(302)

	booking, err := model.Find[models.SalonPackageBooking](client.Context(), w.booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "total con otra acompañante y un extra", booking.Total, "900")
	if booking.Companions != 2 {
		t.Fatalf("acompañantes: %d", booking.Companions)
	}

	lines := salonPackageLines(t, client, booking)
	extra := lines[len(lines)-1]
	client.ActingAs(&admin).Delete(fmt.Sprintf("%s/lines/%d", base, extra.ID)).AssertStatus(302)
	client.ActingAs(&admin).Delete(fmt.Sprintf("%s/lines/%d", base, lines[2].ID)).AssertStatus(302)

	booking, err = model.Find[models.SalonPackageBooking](client.Context(), w.booking.ID)
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "total al quitarlos", booking.Total, "650")
}

func TestSalonPackageIsBookedFromThePanel(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	w := salonWeddingBooking(t, client)

	client.ActingAs(&admin).Post("/salon/packages", url.Values{
		"package_id": {fmt.Sprint(w.packaged.ID)},
		"name":       {"Lucía"},
		"phone":      {"71234567"},
		"event_date": {models.SalonToday(client.Context())},
		"source":     {models.SalonSourceWhatsApp},
		"companions": {"0"},
	}).AssertRedirect(fmt.Sprintf("/salon/packages/%d", w.booking.ID+1))

	client.ActingAs(&admin).Get(fmt.Sprintf("/salon/packages/%d", w.booking.ID)).AssertOK()
	client.ActingAs(&admin).Get("/salon/packages").AssertOK()
	client.ActingAs(&admin).Post("/salon/package-catalog", url.Values{
		"name":                       {"Fiesta"},
		"base_price":                 {"300"},
		"person_price":               {"0"},
		"active":                     {"on"},
		"services[0][service_id]":    {fmt.Sprint(w.hair.ID)},
		"services[0][for_companion]": {"0"},
		"commissions[0][service_id]": {fmt.Sprint(w.hair.ID)},
		"commissions[0][stylist_id]": {fmt.Sprint(w.lia.ID)},
		"commissions[0][amount]":     {"30"},
	}).AssertRedirect("/salon/package-catalog")
}

func TestSalonPackageCatalogIsOnlyForTheOwner(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	cashier := salonCashier(client)

	client.ActingAs(&cashier).Get("/salon/packages").AssertOK()
	client.ActingAs(&cashier).Get("/salon/package-catalog").AssertForbidden()
}
