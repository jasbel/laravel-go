package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
	"app/tests"
)

// chargedWalkIn deja cobrada hoy una atención de 80 Bs en efectivo, como la
// registra la cajera en el mostrador.
func chargedWalkIn(t *testing.T, client *laraveltest.Client, cashier models.User) (models.SalonAppointment, models.SalonService, models.SalonStylist) {
	t.Helper()

	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Ana Pérez"},
		"phone":                {"70711234"},
		"source":               {models.SalonSourceWhatsApp},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"80.00"},
	}).AssertRedirect("/salon/walkins")

	return lastWalkIn(t, client), cut, rosa
}

func correctionBody(appointment models.SalonAppointment, cut models.SalonService, stylist models.SalonStylist, method, amount, reason string) url.Values {
	return url.Values{
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(stylist.ID)},
		"payments[0][id]":      {fmt.Sprint(appointment.Payments[0].ID)},
		"payments[0][method]":  {method},
		"payments[0][amount]":  {amount},
		"reason":               {reason},
	}
}

func TestOwnerCorrectsAChargedAttendanceAndItIsLogged(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	owner := salonAdmin(client)
	appointment, cut, rosa := chargedWalkIn(t, client, cashier)
	today := appointment.AppointmentDate
	path := fmt.Sprintf("/salon/appointments/%d/correction", appointment.ID)

	if _, err := actions.CloseSalonDay(client.Context(), actions.SalonCashCount{Day: today, CountedCash: numeric.MustParse("80")}); err != nil {
		t.Fatal(err)
	}

	// Sin motivo, o sin cambiar nada, no hay corrección.
	client.ActingAs(&owner).Post(path, correctionBody(appointment, cut, rosa, models.SalonQR, "80", "")).AssertInvalid("reason")
	client.ActingAs(&owner).Post(path, correctionBody(appointment, cut, rosa, models.SalonCash, "80", "Revisando")).AssertInvalid("reason")

	client.ActingAs(&owner).
		WithHeader("User-Agent", "Chrome de la dueña").
		Post(path, correctionBody(appointment, cut, rosa, models.SalonQR, "80", "Pagó por QR, no en efectivo")).
		AssertValid()

	payment, err := model.Find[models.SalonPayment](client.Context(), appointment.Payments[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if payment.Method != models.SalonQR || payment.PaidDate != today {
		t.Fatalf("el pago no se corrigió en su día: %+v", payment)
	}

	report, err := actions.SalonFinanceReport(client.Context(), today, today)
	if err != nil {
		t.Fatal(err)
	}
	if report.CashIn.Sign() != 0 || report.QRIn.Cmp(numeric.MustParse("80")) != 0 {
		t.Fatalf("el balance no tomó la corrección: %+v", report)
	}

	// El cierre ya contado quedó a revisar.
	closure, err := model.Query[models.SalonCashClosure]().WhereEq("closure_date", today).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if closure.StaleAt == nil {
		t.Fatal("el cierre del día corregido debía quedar a revisar")
	}

	log, err := model.Query[models.AuditLog]().WhereEq("subject_id", appointment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if log.UserID == nil || *log.UserID != owner.ID || log.UserEmail != owner.Email || log.Reason != "Pagó por QR, no en efectivo" {
		t.Fatalf("la bitácora no dice quién ni por qué: %+v", log)
	}
	if log.UserAgent == nil || *log.UserAgent != "Chrome de la dueña" || log.IPAddress == nil {
		t.Fatalf("la bitácora no dice desde dónde: %+v", log)
	}
	var before, after struct {
		Payments []struct{ Method string } `json:"payments"`
	}
	if err := json.Unmarshal([]byte(log.Before), &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(log.After), &after); err != nil {
		t.Fatal(err)
	}
	if before.Payments[0].Method != models.SalonCash || after.Payments[0].Method != models.SalonQR {
		t.Fatalf("la bitácora no guardó el antes y el después: %s → %s", log.Before, log.After)
	}

	client.ActingAs(&owner).Get(fmt.Sprintf("/salon/appointments/%d", appointment.ID)).AssertOK().
		AssertProp("corrections.0.reason", "Pagó por QR, no en efectivo").
		AssertProp("correctionBlock", "")
	client.ActingAs(&owner).Get("/salon/corrections").AssertOK().AssertProp("corrections.0.user_email", owner.Email)
	client.ActingAs(&owner).Get("/salon/balance?from="+today+"&to="+today).AssertOK().AssertProp("attendances.0.corrections", 1)
	client.ActingAs(&cashier).Get("/salon/corrections").AssertForbidden()

	// Volver a cerrar el día deja el cierre al día.
	if _, err := actions.CloseSalonDay(client.Context(), actions.SalonCashCount{Day: today}); err != nil {
		t.Fatal(err)
	}
	closure, err = model.Query[models.SalonCashClosure]().WhereEq("closure_date", today).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if closure.StaleAt != nil || closure.CashIn.Sign() != 0 {
		t.Fatalf("el nuevo cierre debía cuadrar con la corrección: %+v", closure)
	}
}

func TestCashierCorrectsOnlyTodayWhileTheTillIsOpen(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	owner := salonAdmin(client)
	appointment, cut, rosa := chargedWalkIn(t, client, cashier)
	path := fmt.Sprintf("/salon/appointments/%d/correction", appointment.ID)

	client.ActingAs(&cashier).Post(path, correctionBody(appointment, cut, rosa, models.SalonQR, "80", "Me equivoqué de botón")).AssertValid()

	// Con la caja cerrada, ya no.
	if _, err := actions.CloseSalonDay(client.Context(), actions.SalonCashCount{Day: appointment.AppointmentDate}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cashier).Post(path, correctionBody(appointment, cut, rosa, models.SalonCash, "80", "Otra vez")).AssertForbidden()
	client.ActingAs(&cashier).Get(fmt.Sprintf("/salon/appointments/%d", appointment.ID)).AssertOK().
		AssertProp("correctionBlock", "La caja de hoy ya se cerró: pide a la administradora que la corrija.")

	// Ni al día siguiente; la administradora sí.
	client.Travel(24 * time.Hour)
	client.ActingAs(&cashier).Post(path, correctionBody(appointment, cut, rosa, models.SalonCash, "80", "Otra vez")).AssertForbidden()
	client.ActingAs(&owner).Post(path, correctionBody(appointment, cut, rosa, models.SalonCash, "80", "Era efectivo al final")).AssertValid()
}

func TestCorrectionAfterAPayoutLeavesTheDifferenceInTheBalance(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	owner := salonAdmin(client)
	appointment, cut, rosa := chargedWalkIn(t, client, cashier)
	commission := appointment.Items[0].CommissionAmount

	if _, err := actions.PaySalonCommissions(client.Context(), actions.SalonPayoutRequest{
		StylistID: rosa.ID,
		Kind:      models.SalonPayoutCommission,
		Amount:    commission,
		Method:    models.SalonCash,
	}); err != nil {
		t.Fatal(err)
	}

	// El corte era de 60, no de 80: la comisión baja y Rosa queda debiendo la
	// diferencia, que se descuenta de su próxima liquidación.
	body := correctionBody(appointment, cut, rosa, models.SalonCash, "60", "El corte era de 60")
	body.Set("items[0][price]", "60")
	client.ActingAs(&owner).Post(fmt.Sprintf("/salon/appointments/%d/correction", appointment.ID), body).AssertValid()

	corrected := chargedSalonAppointment(t, client, appointment.ID)
	if corrected.Total.Cmp(numeric.MustParse("60")) != 0 || corrected.Items[0].PayoutID == nil {
		t.Fatalf("la línea corregida debía seguir liquidada: %+v", corrected.Items[0])
	}

	today := appointment.AppointmentDate
	row := salonCommissionRow(t, client, rosa.ID, today, today)
	want := models.Bolivianos(corrected.Items[0].CommissionAmount.Sub(commission))
	if row.Balance.Cmp(want) != 0 || want.Sign() >= 0 || row.Unsettled.Sign() != 0 {
		t.Fatalf("el saldo de Rosa debía mostrar la diferencia %s: %+v", want, row)
	}
}
