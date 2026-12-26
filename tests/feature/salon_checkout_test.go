package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// readySalonAppointment deja una cita agendada sin seña, como la que abre la
// administradora desde la agenda para cobrarla.
func readySalonAppointment(t *testing.T, client *laraveltest.Client) (models.SalonAppointment, models.SalonService, models.SalonStylist) {
	t.Helper()

	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	placed := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     salonTomorrow(client),
		"start":    "09:00",
		"name":     "Ana Pérez",
		"phone":    "70711234",
		"source":   "whatsapp",
	}).AssertCreated().JSON[bookedAppointment]()

	// La atención se cobra el día de la cita, así que el reloj avanza hasta ahí.
	client.Travel(24 * time.Hour)

	return storedAppointment(t, client, placed.Appointment.Code), cut, rosa
}

// chargedSalonAppointment recarga una cita con sus líneas, como la acción las
// dejó tras el cobro.
func chargedSalonAppointment(t *testing.T, client *laraveltest.Client, id int64) models.SalonAppointment {
	t.Helper()

	appointment, err := model.Query[models.SalonAppointment]().
		With("items").
		WhereEq("id", id).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

// salonCommissionRow busca el estado de cuenta de una especialista en un rango.
func salonCommissionRow(t *testing.T, client *laraveltest.Client, stylistID int64, from, to string) actions.SalonCommissionRow {
	t.Helper()

	rows, err := actions.SalonCommissions(client.Context(), from, to)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Stylist.ID == stylistID {
			return row
		}
	}

	t.Fatalf("la especialista %d no apareció en el estado de cuenta", stylistID)

	return actions.SalonCommissionRow{}
}

func TestSalonCheckoutTakesMixedPaymentsAndFreezesNetCommission(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	appointment, cut, rosa := readySalonAppointment(t, client)
	path := fmt.Sprintf("/salon/appointments/%d", appointment.ID)

	client.ActingAs(&owner).From(path).Post(path+"/checkout", url.Values{
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"30.00"},
		"payments[1][method]":  {models.SalonQR},
		"payments[1][amount]":  {"40.00"},
		"discount":             {"10.00"},
		"discount_reason":      {"Clienta fija"},
	}).AssertRedirect("/salon/agenda?date=" + appointment.AppointmentDate)

	done := chargedSalonAppointment(t, client, appointment.ID)
	if done.Status != models.SalonCompleted || done.CompletedAt == nil {
		t.Fatalf("la cita no quedó cobrada: %+v", done)
	}
	if done.Subtotal.Cmp(numeric.MustParse("80")) != 0 || done.Total.Cmp(numeric.MustParse("70")) != 0 {
		t.Fatalf("el total de la cita quedó mal: subtotal %s, total %s", done.Subtotal, done.Total)
	}
	if done.DiscountReason == nil || *done.DiscountReason != "Clienta fija" {
		t.Fatalf("el descuento no guardó su motivo: %v", done.DiscountReason)
	}
	if done.PaidAmount.Cmp(numeric.MustParse("70")) != 0 {
		t.Fatalf("los pagos mixtos no cubrieron la cuenta: %s", done.PaidAmount)
	}
	if done.EndMin != done.StartMin+60 {
		t.Fatalf("la duración de la atención no quedó en la agenda: termina %d", done.EndMin)
	}

	// La comisión se congela al cobrar: 40 % de lo cobrado, no del precio de lista.
	if len(done.Items) != 1 {
		t.Fatalf("la atención debía quedar con su servicio, tiene %d", len(done.Items))
	}
	item := done.Items[0]
	if item.StylistID != rosa.ID || item.NetPrice.Cmp(numeric.MustParse("70")) != 0 {
		t.Fatalf("la línea no quedó como se cobró: %+v", item)
	}
	if item.CommissionRate.Cmp(numeric.MustParse("40")) != 0 || item.CommissionAmount.Cmp(numeric.MustParse("28")) != 0 {
		t.Fatalf("la comisión congelada quedó mal: %s al %s %%", item.CommissionAmount, item.CommissionRate)
	}

	payments, err := model.Query[models.SalonPayment]().WhereEq("appointment_id", done.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(payments) != 2 {
		t.Fatalf("el pago mixto debía registrar dos filas, registró %d", len(payments))
	}
	for _, payment := range payments {
		if payment.Status != models.SalonPaymentPaid || payment.IsDeposit || payment.PaidDate != models.SalonToday(client.Context()) {
			t.Fatalf("un pago de caja quedó mal: %+v", payment)
		}
	}

	// La clienta cuenta su visita, que es lo que arma la base de clientas fijas.
	salonClient, err := model.Find[models.SalonClient](client.Context(), *done.ClientID)
	if err != nil {
		t.Fatal(err)
	}
	if salonClient.VisitsCount != 1 || salonClient.LastVisitAt == nil {
		t.Fatalf("la visita no quedó en la ficha de la clienta: %+v", salonClient)
	}

	// El estado de cuenta del día de la atención ya le debe su comisión.
	day := done.AppointmentDate
	if row := salonCommissionRow(t, client, rosa.ID, day, day); row.Earned.Cmp(numeric.MustParse("28")) != 0 || row.Balance.Cmp(numeric.MustParse("28")) != 0 {
		t.Fatalf("el estado de cuenta no refleja la comisión: %+v", row)
	}

	// Una cita cobrada no se vuelve a cobrar.
	client.ActingAs(&owner).From(path).Post(path+"/checkout", url.Values{
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"70.00"},
	}).AssertStatus(409)
}

func TestSalonCheckoutCommissionBaseCanBeGross(t *testing.T) {
	client := tests.New(t)

	settings, err := models.LoadSalonSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	settings.CommissionBase = models.SalonCommissionGross
	if err := models.SaveSalonSettings(client.Context(), settings); err != nil {
		t.Fatal(err)
	}

	appointment, cut, rosa := readySalonAppointment(t, client)

	err = actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("70.00"), Method: models.SalonCash},
		},
		Discount:       numeric.MustParse("10.00"),
		DiscountReason: "Promo TikTok",
	})
	if err != nil {
		t.Fatal(err)
	}

	done := chargedSalonAppointment(t, client, appointment.ID)
	// Sobre bruto, la comisión mira el precio de lista aunque se haya rebajado.
	item := done.Items[0]
	if item.CommissionAmount.Cmp(numeric.MustParse("32")) != 0 {
		t.Fatalf("la comisión sobre bruto quedó mal: %s", item.CommissionAmount)
	}
}

func TestSalonCheckoutReassignsItemsAndAddsExtras(t *testing.T) {
	client := tests.New(t)

	appointment, cut, rosa := readySalonAppointment(t, client)
	marta := salonStylist(client, "Marta", 9*60, 18*60)

	// La ampolla la hace Rosa pero paga distinto: el servicio fija su propio %.
	rate := numeric.MustParse("60.00")
	ampolla := client.Create(factories.SalonService, func(service *models.SalonService) {
		service.Name = "Ampolla"
		service.DurationMinutes = 30
		service.Price = numeric.MustParse("30.00")
		service.DepositAmount = numeric.MustParse("0")
		service.DefaultCommissionRate = &rate
	})

	err := actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{
			{ServiceID: cut.ID, StylistID: marta.ID},
			{ServiceID: ampolla.ID, StylistID: rosa.ID},
		},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("110.00"), Method: models.SalonCash},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	done := chargedSalonAppointment(t, client, appointment.ID)
	if done.Total.Cmp(numeric.MustParse("110")) != 0 {
		t.Fatalf("los servicios extra no entraron a la cuenta: %s", done.Total)
	}
	if done.EndMin != done.StartMin+90 {
		t.Fatalf("la agenda no sumó la duración del extra: termina %d", done.EndMin)
	}

	byStylist := map[int64]numeric.Decimal{}
	for _, item := range done.Items {
		byStylist[item.StylistID] = item.CommissionAmount
	}
	if byStylist[marta.ID].Cmp(numeric.MustParse("32")) != 0 {
		t.Fatalf("el corte reasignado no le pagó a Marta: %s", byStylist[marta.ID])
	}
	if byStylist[rosa.ID].Cmp(numeric.MustParse("18")) != 0 {
		t.Fatalf("la ampolla no usó el %% del servicio: %s", byStylist[rosa.ID])
	}

	// Y el estado de cuenta le atribuye a cada una lo suyo.
	day := done.AppointmentDate
	if row := salonCommissionRow(t, client, marta.ID, day, day); row.Earned.Cmp(numeric.MustParse("32")) != 0 {
		t.Fatalf("Marta no vio su corte reasignado: %+v", row)
	}
	if row := salonCommissionRow(t, client, rosa.ID, day, day); row.Earned.Cmp(numeric.MustParse("18")) != 0 {
		t.Fatalf("Rosa no vio su ampolla: %+v", row)
	}
}

func TestSalonCheckoutRefusesDiscountsAndOvercharges(t *testing.T) {
	client := tests.New(t)

	appointment, cut, rosa := readySalonAppointment(t, client)

	err := actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items:    []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{{Amount: numeric.MustParse("80.00"), Method: models.SalonCash}},
		Discount: numeric.MustParse("10.00"),
	})
	if err == nil {
		t.Fatal("un descuento sin motivo pasó tranquilo")
	}

	err = actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("50.00"), Method: models.SalonCash},
			{Amount: numeric.MustParse("50.00"), Method: models.SalonQR},
		},
	})
	if err == nil {
		t.Fatal("se pudo cobrar más de lo que sumaba la atención")
	}

	if still := storedAppointmentByID(t, client, appointment.ID); still.Status != appointment.Status {
		t.Fatalf("un cobro rechazado no debía cerrar la cita, quedó %q", still.Status)
	}
}

func TestSalonCommissionsTrackAdvancesAndSettlements(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	// Rosa hace dos atenciones: el corte de 32 y una ampolla de 18, para ver
	// cómo la liquidación va marcando las líneas que cubre. Las dos se reservan
	// antes de adelantar el reloj: un turno de hoy ya no se ofrece cuando su
	// hora pasó, y el segundo caería en ese caso por las tardes.
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	placed := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     salonTomorrow(client),
		"start":    "09:00",
		"name":     "Ana Pérez",
		"phone":    "70711234",
		"source":   "whatsapp",
	}).AssertCreated().JSON[bookedAppointment]()

	ampolla := salonService(client, "Ampolla", 30, "30.00", "0")
	second := bookSalon(client, map[string]any{
		"services": []int64{ampolla.ID},
		"date":     placed.Appointment.Date,
		"start":    "11:00",
		"name":     "Lucía",
		"phone":    "70711235",
		"source":   "whatsapp",
	}).AssertCreated().JSON[bookedAppointment]()

	// La atención se cobra el día de la cita, así que el reloj avanza hasta ahí.
	client.Travel(24 * time.Hour)

	first := storedAppointment(t, client, placed.Appointment.Code)
	err := actions.CheckoutSalonAppointment(client.Context(), &first, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("80.00"), Method: models.SalonCash},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	charged := storedAppointment(t, client, second.Appointment.Code)
	err = actions.CheckoutSalonAppointment(client.Context(), &charged, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: ampolla.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("30.00"), Method: models.SalonQR},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// La página del panel carga con el rango del mes, y con cualquier cosa en
	// el query también: el rango cae en el mes en curso.
	client.ActingAs(&owner).Get("/salon/commissions").AssertOK().AssertInertia("Salon/Commissions/Index")
	client.ActingAs(&owner).Get("/salon/commissions?from=nada&to=menos").AssertOK()

	day := first.AppointmentDate
	if row := salonCommissionRow(t, client, rosa.ID, day, day); row.EarnedTotal.Cmp(numeric.MustParse("44")) != 0 || row.Balance.Cmp(numeric.MustParse("44")) != 0 || row.Unsettled.Cmp(numeric.MustParse("44")) != 0 {
		t.Fatalf("el saldo inicial quedó mal: %+v", row)
	}

	// El adelanto entrega plata antes de ganarla: baja el saldo, no marca líneas.
	advance := actions.SalonPayoutRequest{
		StylistID: rosa.ID,
		Kind:      models.SalonPayoutAdvance,
		Amount:    numeric.MustParse("10.00"),
		Method:    models.SalonCash,
	}
	if _, err := actions.PaySalonCommissions(client.Context(), advance); err != nil {
		t.Fatal(err)
	}

	if row := salonCommissionRow(t, client, rosa.ID, day, day); row.Balance.Cmp(numeric.MustParse("34")) != 0 || row.Unsettled.Cmp(numeric.MustParse("44")) != 0 {
		t.Fatalf("el adelanto no descontó bien: %+v", row)
	}

	// La liquidación se registra desde el panel y cuadra el saldo.
	client.ActingAs(&owner).Post("/salon/commissions", url.Values{
		"stylist_id": {fmt.Sprint(rosa.ID)},
		"kind":       {models.SalonPayoutCommission},
		"amount":     {"34.00"},
		"method":     {models.SalonQR},
		"note":       {"Hasta hoy"},
	}).AssertRedirect("/salon/commissions")

	if row := salonCommissionRow(t, client, rosa.ID, day, day); !row.Balance.IsZero() {
		t.Fatalf("la liquidación no cuadró el saldo: %+v", row)
	}

	// La traza de líneas es aproximada: cubre las más viejas hasta donde alcanza
	// el monto, así que la ampolla de 12 todavía no quedó marcada.
	done := chargedSalonAppointment(t, client, first.ID)
	if len(done.Items) != 1 || done.Items[0].PayoutID == nil {
		t.Fatalf("la liquidación no marcó la línea que cubrió: %+v", done.Items)
	}
	extra := chargedSalonAppointment(t, client, charged.ID)
	if len(extra.Items) != 1 || extra.Items[0].PayoutID != nil {
		t.Fatalf("marcó una línea que el pago no alcanzó a cubrir: %+v", extra.Items)
	}
}

func TestSalonAdvanceGoesToTodaysTillAndTheChargeWaitsForTheDay(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)

	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	placed := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     salonTomorrow(client),
		"start":    "09:00",
		"name":     "Ana Pérez",
		"phone":    "70711234",
		"source":   "whatsapp",
	}).AssertCreated().JSON[bookedAppointment]()
	appointment := storedAppointment(t, client, placed.Appointment.Code)
	paidDay := models.SalonToday(client.Context())
	advances := fmt.Sprintf("/salon/appointments/%d/payments", appointment.ID)

	// Antes del día no se la puede dar por atendida.
	err := actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
	})
	if err == nil {
		t.Fatal("una cita de mañana no debía poder cobrarse como atendida hoy")
	}

	// Pero sí adelantar plata, sin pasarse del total.
	client.ActingAs(&cashier).Post(advances, url.Values{"amount": {"90"}, "method": {"cash"}}).AssertInvalid("amount")
	client.ActingAs(&cashier).Post(advances, url.Values{"amount": {"50"}, "method": {"cash"}}).AssertValid()

	appointment = storedAppointment(t, client, placed.Appointment.Code)
	if appointment.Status != models.SalonConfirmed || appointment.PaidAmount.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("el adelanto no quedó en la cita: %s, %s", appointment.Status, appointment.PaidAmount)
	}

	// El día de la cita se cobra el saldo y se da por atendida.
	client.Travel(24 * time.Hour)
	err = actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items:    []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{{Amount: numeric.MustParse("30"), Method: models.SalonQR}},
	})
	if err != nil {
		t.Fatal(err)
	}

	// La caja de cada día tiene lo que entró ese día; la venta es del día atendido.
	before, err := actions.SalonFinanceReport(client.Context(), paidDay, paidDay)
	if err != nil {
		t.Fatal(err)
	}
	if before.CashIn.Cmp(numeric.MustParse("50")) != 0 || before.Completed != 0 {
		t.Fatalf("la caja del adelanto quedó mal: %+v", before)
	}
	served, err := actions.SalonFinanceReport(client.Context(), appointment.AppointmentDate, appointment.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	if served.CashIn.Sign() != 0 || served.QRIn.Cmp(numeric.MustParse("30")) != 0 || served.NetSales.Cmp(numeric.MustParse("80")) != 0 {
		t.Fatalf("el día de la atención quedó mal: %+v", served)
	}

	attendances, err := actions.SalonAttendances(client.Context(), appointment.AppointmentDate, appointment.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	want := "Efectivo (seña) 50.00 el " + paidDay[8:10] + "/" + paidDay[5:7] + " + QR 30.00"
	if len(attendances) != 1 || attendances[0].Payments != want {
		t.Fatalf("la lista no dice cuándo entró cada pago: %+v", attendances)
	}

	client.ActingAs(&cashier).Post(advances, url.Values{"amount": {"10"}, "method": {"cash"}}).AssertConflict()
}
