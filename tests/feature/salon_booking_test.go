package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type bookedAppointment struct {
	Appointment struct {
		Code            string `json:"code"`
		Status          string `json:"status"`
		Date            string `json:"date"`
		Start           string `json:"start"`
		StylistName     string `json:"stylist_name"`
		Total           string `json:"total"`
		DepositRequired string `json:"deposit_required"`
		NeedsDeposit    bool   `json:"needs_deposit"`
	} `json:"appointment"`
	Token string `json:"token"`
}

// bookSalon reserva desde la vitrina, como lo hace una clienta que llegó de un anuncio.
func bookSalon(client *laraveltest.Client, body map[string]any) *webtest.Response {
	return client.PostJSON("/api/salon/appointments", body)
}

func TestSalonPublicBookingTakesDepositAndTracksCampaign(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "20.00")
	stylist := salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	// La configuración pública trae el servicio pero no el costo de insumo ni la
	// comisión, que son cuentas de la dueña.
	config := client.GetJSON("/api/salon/config").AssertOK()
	if !strings.Contains(config.Body, "Corte") {
		t.Fatalf("el servicio no salió en la configuración pública: %s", config.Body)
	}
	for _, secret := range []string{"material_cost", "commission_rate", "phone"} {
		if strings.Contains(config.Body, secret) {
			t.Fatalf("/api/salon/config filtró %q: %s", secret, config.Body)
		}
	}

	slots := client.GetJSON(fmt.Sprintf("/api/salon/availability?date=%s&services=%d", day, cut.ID)).AssertOK()
	if !strings.Contains(slots.Body, "09:00") {
		t.Fatalf("no se ofreció el primer horario del día: %s", slots.Body)
	}

	placed := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "09:00",
		"name":     "Ana Pérez",
		"phone":    "+591 707 12345",
		"source":   "tiktok",
		"campaign": "promo-diciembre",
	}).AssertCreated().JSON[bookedAppointment]()

	if placed.Appointment.Status != string(models.SalonPendingDeposit) {
		t.Fatalf("una reserva con seña debía quedar esperando el pago, quedó %q", placed.Appointment.Status)
	}
	if !placed.Appointment.NeedsDeposit {
		t.Fatal("la cita no le pidió la seña a la clienta")
	}
	if placed.Token == "" {
		t.Fatal("la reserva no devolvió el token de su enlace")
	}

	stored, err := model.Query[models.SalonAppointment]().With("items").Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.Source != models.SalonSourceTikTok || stored.Campaign == nil || *stored.Campaign != "promo-diciembre" {
		t.Fatalf("no se guardó la atribución de la campaña: %q / %v", stored.Source, stored.Campaign)
	}
	if stored.ClientPhone != "70712345" {
		t.Fatalf("el celular debía guardarse normalizado, quedó %q", stored.ClientPhone)
	}
	if stored.StylistID != stylist.ID {
		t.Fatalf("la cita no se asignó a la única especialista libre: %d", stored.StylistID)
	}
	if stored.EndMin != 10*60 {
		t.Fatalf("la cita debía terminar a las 10:00, termina en el minuto %d", stored.EndMin)
	}
	if len(stored.Items) != 1 || stored.Items[0].ServiceName != "Corte" {
		t.Fatalf("la cita no guardó copia de su servicio: %+v", stored.Items)
	}

	// La clienta quedó registrada, así que su segunda reserva se cuenta aparte.
	salonClient, err := model.Query[models.SalonClient]().WhereEq("phone", "70712345").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if salonClient.FirstSource != models.SalonSourceTikTok {
		t.Fatalf("la clienta no guardó de dónde llegó: %q", salonClient.FirstSource)
	}

	// Su cita se abre solo con el token del enlace.
	path := "/api/salon/appointments/" + placed.Appointment.Code
	client.GetJSON(path).AssertNotFound()
	client.GetJSON(path + "?token=" + url.QueryEscape(placed.Token)).AssertOK()
	client.WithHeader("X-Appointment-Token", placed.Token).GetJSON(path).AssertOK()
}

func TestSalonBookingAlwaysAsksTheMinimumDeposit(t *testing.T) {
	client := tests.New(t)

	brows := salonService(client, "Cejas", 30, "40.00", "0")
	cut := salonService(client, "Corte", 60, "80.00", "20.00")
	salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	placed := bookSalon(client, map[string]any{
		"services": []int64{brows.ID},
		"date":     day,
		"start":    "10:00",
		"name":     "Lucía",
		"phone":    "70700001",
		"source":   "facebook",
	}).AssertCreated().JSON[bookedAppointment]()

	// Sin seña propia y más barato que el mínimo: el anticipo es la cuenta entera.
	if placed.Appointment.Status != string(models.SalonPendingDeposit) || !placed.Appointment.NeedsDeposit {
		t.Fatalf("toda reserva debía esperar su anticipo, quedó %q", placed.Appointment.Status)
	}
	if stored := storedAppointment(t, client, placed.Appointment.Code); stored.DepositRequired.Cmp(numeric.MustParse("40")) != 0 {
		t.Fatalf("el anticipo de un servicio más barato que el mínimo es su precio, quedó %s", stored.DepositRequired)
	}

	// Con seña propia menor al mínimo, manda el mínimo del salón.
	placed = bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "14:00",
		"name":     "Lucía",
		"phone":    "70700001",
		"source":   "facebook",
	}).AssertCreated().JSON[bookedAppointment]()
	if stored := storedAppointment(t, client, placed.Appointment.Code); stored.DepositRequired.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("el anticipo no respetó el mínimo de 50 Bs: %s", stored.DepositRequired)
	}
}

func TestSalonBookingRejectsASlotThatWasJustTaken(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "0")
	salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	body := func(phone string) map[string]any {
		return map[string]any{
			"services": []int64{cut.ID},
			"date":     day,
			"start":    "09:00",
			"name":     "Ana",
			"phone":    phone,
			"source":   "whatsapp",
		}
	}

	// La primera clienta se lleva el horario; la segunda, que lo eligió de una
	// lista que ya no vale, recibe el aviso en lugar de una cita encima.
	client.PostJSON("/api/salon/appointments", body("70700002")).AssertCreated()
	client.NewBrowser().PostJSON("/api/salon/appointments", body("70700003")).AssertStatus(409)

	taken, err := model.Query[models.SalonAppointment]().Scope(models.SalonBusy).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if taken != 1 {
		t.Fatalf("debía quedar una sola cita en la agenda, quedaron %d", taken)
	}

	// La comprobación que corre dentro de la transacción es la que protege del
	// choque real: con el horario tomado, ya no lo da por libre.
	free, err := actions.SalonSlotIsFree(client.Context(), taken2StylistID(t, client), day, 9*60, 10*60, 0)
	if err != nil {
		t.Fatal(err)
	}
	if free {
		t.Fatal("el motor dio por libre un horario que ya tiene una cita viva")
	}
}

func taken2StylistID(t *testing.T, client *laraveltest.Client) int64 {
	t.Helper()

	appointment, err := model.Query[models.SalonAppointment]().Scope(models.SalonBusy).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return appointment.StylistID
}

func TestSalonDepositExpiresUnlessAVoucherArrives(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "20.00")
	salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	abandoned := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "09:00",
		"name":     "Ana",
		"phone":    "70700004",
		"source":   "tiktok",
	}).AssertCreated().JSON[bookedAppointment]()

	paying := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "11:00",
		"name":     "Lucía",
		"phone":    "70700005",
		"source":   "tiktok",
	}).AssertCreated().JSON[bookedAppointment]()

	// La segunda manda su comprobante antes de que venza el plazo.
	client.WithHeader("X-Appointment-Token", paying.Token).
		Upload("/api/salon/appointments/"+paying.Appointment.Code+"/voucher", url.Values{"note": {"Op. 99281"}}, voucherFile()).
		AssertCreated()

	// Pasa el tiempo de espera y corre el barrido.
	client.TravelTo(client.Now().Add(2 * time.Hour))
	if err := actions.ExpireSalonDeposits(client.Context()); err != nil {
		t.Fatal(err)
	}

	gone := storedAppointment(t, client, abandoned.Appointment.Code)
	if gone.Status != models.SalonExpired {
		t.Fatalf("la reserva sin seña debía vencer, quedó %q", gone.Status)
	}

	kept := storedAppointment(t, client, paying.Appointment.Code)
	if kept.Status != models.SalonPendingDeposit {
		t.Fatalf("la reserva con comprobante en revisión no debía vencer, quedó %q", kept.Status)
	}

	// Y el horario que se liberó vuelve a ofrecerse.
	available, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	var freed bool
	for _, slot := range available.Slots {
		if slot.StartMin == 9*60 {
			freed = true
		}
	}
	if !freed {
		t.Fatal("el horario de la reserva vencida no volvió a la agenda")
	}
}

func TestSalonDepositReviewConfirmsOrReopensTheAppointment(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	cut := salonService(client, "Corte", 60, "80.00", "20.00")
	salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	placed := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "09:00",
		"name":     "Ana",
		"phone":    "70700006",
		"source":   "tiktok",
	}).AssertCreated().JSON[bookedAppointment]()

	client.WithHeader("X-Appointment-Token", placed.Token).
		Upload("/api/salon/appointments/"+placed.Appointment.Code+"/voucher", url.Values{}, voucherFile()).
		AssertCreated()

	appointment := storedAppointment(t, client, placed.Appointment.Code)
	payment, err := model.Query[models.SalonPayment]().WhereEq("appointment_id", appointment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !payment.IsDeposit || payment.Status != models.SalonPaymentReview || !payment.HasVoucher() {
		t.Fatalf("el comprobante no quedó en revisión: %+v", payment)
	}

	// El comprobante vive en el disco privado: solo sale por el panel.
	appointmentPath := fmt.Sprintf("/salon/appointments/%d", appointment.ID)
	voucherPath := fmt.Sprintf("/salon/payments/%d/voucher", payment.ID)
	client.Get(voucherPath).AssertRedirect("/login")
	client.ActingAs(&owner).Get(voucherPath).AssertOK()

	// Rechazarlo devuelve la cita a esperar su seña, con plazo nuevo.
	client.ActingAs(&owner).From(appointmentPath).Post(fmt.Sprintf("/salon/payments/%d/rejection", payment.ID), url.Values{
		"reason": {"El monto no coincide"},
	}).AssertRedirectBack()

	rejected := storedAppointment(t, client, placed.Appointment.Code)
	if rejected.Status != models.SalonPendingDeposit || rejected.DepositExpires == nil {
		t.Fatalf("el rechazo no reabrió el plazo de la seña: %+v", rejected)
	}

	// La clienta manda el correcto y ahora sí se verifica.
	client.WithHeader("X-Appointment-Token", placed.Token).
		Upload("/api/salon/appointments/"+placed.Appointment.Code+"/voucher", url.Values{}, voucherFile()).
		AssertCreated()

	good, err := model.Query[models.SalonPayment]().
		WhereEq("appointment_id", appointment.ID).
		WhereEq("status", models.SalonPaymentReview).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From(appointmentPath).Post(fmt.Sprintf("/salon/payments/%d/verification", good.ID), url.Values{}).
		AssertRedirectBack()

	confirmed := storedAppointment(t, client, placed.Appointment.Code)
	if confirmed.Status != models.SalonConfirmed {
		t.Fatalf("verificar la seña debía confirmar la cita, quedó %q", confirmed.Status)
	}
	if confirmed.PaidAmount.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("la seña verificada no se sumó a lo cobrado: %s", confirmed.PaidAmount)
	}
	if confirmed.DepositExpires != nil {
		t.Fatal("una cita confirmada no debería seguir con un plazo corriendo")
	}
}

func TestSalonAgendaLoadsTheDayAndTakesManualBookings(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	cut := salonService(client, "Corte", 60, "80.00", "20.00")
	stylist := salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	client.ActingAs(&owner).Get("/salon/agenda").AssertOK().AssertInertia("Salon/Agenda/Index")

	booking := url.Values{
		"services[]": {fmt.Sprint(cut.ID)},
		"stylist_id": {fmt.Sprint(stylist.ID)},
		"date":       {day},
		"start":      {"14:30"},
		"name":       {"Carmen"},
		"phone":      {"70700007"},
		"source":     {"whatsapp"},
	}

	// Sin anticipo, o con menos del mínimo, no se agenda.
	client.ActingAs(&owner).From("/salon/agenda").Post("/salon/appointments", booking).AssertInvalid("deposit_amount")
	booking.Set("deposit_amount", "30.00")
	booking.Set("deposit_method", models.SalonQR)
	client.ActingAs(&owner).From("/salon/agenda").Post("/salon/appointments", booking).AssertInvalid("deposit_amount")

	// La cajera cobra el anticipo al agendar: la cita nace confirmada.
	booking.Set("deposit_amount", "50.00")
	client.ActingAs(&owner).Post("/salon/appointments", booking).AssertRedirect("/salon/agenda?date=" + day)

	manual, err := model.Query[models.SalonAppointment]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if manual.Status != models.SalonConfirmed || manual.PaidAmount.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("la cita del mostrador debía quedar confirmada con su anticipo: %q, %s", manual.Status, manual.PaidAmount)
	}
	deposit, err := model.Query[models.SalonPayment]().WhereEq("appointment_id", manual.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !deposit.IsDeposit || deposit.Status != models.SalonPaymentPaid || deposit.Method != models.SalonQR || deposit.PaidDate != models.SalonToday(client.Context()) {
		t.Fatalf("el anticipo no entró a la caja de hoy: %+v", deposit)
	}
	if manual.StartMin != 870 || manual.EndMin != 930 {
		t.Fatalf("la hora del mostrador no se guardó como minutos: %d–%d", manual.StartMin, manual.EndMin)
	}
	if manual.Code == "" {
		t.Fatal("la cita no recibió su código")
	}

	// Anotar un plantón es una acción de un toque.
	path := fmt.Sprintf("/salon/appointments/%d", manual.ID)
	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Salon/Appointments/Show")

	client.ActingAs(&owner).From(path).Patch(path, url.Values{"status": {"no_show"}}).AssertRedirectBack()
	noShow := storedAppointmentByID(t, client, manual.ID)
	if noShow.Status != models.SalonNoShow {
		t.Fatalf("la cita no quedó como plantón, quedó %q", noShow.Status)
	}

	salonClient, err := model.Query[models.SalonClient]().WhereEq("phone", "70700007").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if salonClient.NoShowsCount != 1 {
		t.Fatalf("el plantón no se anotó en la ficha de la clienta: %d", salonClient.NoShowsCount)
	}

	// Un horario que una cita viva ya tomó no se agenda dos veces desde el panel.
	client.ActingAs(&owner).Post("/salon/appointments", url.Values{
		"services[]":     {fmt.Sprint(cut.ID)},
		"stylist_id":     {fmt.Sprint(stylist.ID)},
		"date":           {day},
		"start":          {"09:00"},
		"name":           {"Daniela"},
		"phone":          {"70700008"},
		"source":         {"walkin"},
		"deposit_amount": {"50.00"},
		"deposit_method": {"cash"},
	}).AssertRedirect("/salon/agenda?date=" + day)

	client.ActingAs(&owner).Post("/salon/appointments", url.Values{
		"services[]":     {fmt.Sprint(cut.ID)},
		"stylist_id":     {fmt.Sprint(stylist.ID)},
		"date":           {day},
		"start":          {"09:30"},
		"name":           {"Elena"},
		"phone":          {"70700009"},
		"source":         {"walkin"},
		"deposit_amount": {"50.00"},
		"deposit_method": {"cash"},
	}).AssertInvalidMessage("start", "Rosa ya tiene a Daniela de 09:00 a 10:00. Elige otra hora u otra especialista.")

	// Fuera del turno, la cajera ve el horario de la especialista.
	client.ActingAs(&owner).Post("/salon/appointments", url.Values{
		"services[]":     {fmt.Sprint(cut.ID)},
		"stylist_id":     {fmt.Sprint(stylist.ID)},
		"date":           {day},
		"start":          {"17:30"},
		"name":           {"Elena"},
		"phone":          {"70700009"},
		"source":         {"walkin"},
		"deposit_amount": {"50.00"},
		"deposit_method": {"cash"},
	}).AssertInvalidMessage("start", "La cita va de 17:30 a 18:30 y Rosa atiende de 09:00 a 18:00.")
}

func TestManualBookingWithAnySpecialistTakesTheFreeOne(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	lia := salonStylist(client, "Lía", 9*60, 18*60)
	day := salonTomorrow(client)

	book := func(name, phone, start string) *webtest.Response {
		return client.ActingAs(&owner).From("/salon/agenda").Post("/salon/appointments", url.Values{
			"services[]":     {fmt.Sprint(cut.ID)},
			"stylist_id":     {"0"},
			"date":           {day},
			"start":          {start},
			"name":           {name},
			"phone":          {phone},
			"source":         {"whatsapp"},
			"deposit_amount": {"50.00"},
			"deposit_method": {"qr"},
		})
	}

	// Dos clientas a la misma hora (y fuera del paso de la vitrina): cada una con
	// una especialista distinta.
	book("Ana", "70700021", "10:15").AssertRedirect("/salon/agenda?date=" + day)
	book("Bea", "70700022", "10:15").AssertRedirect("/salon/agenda?date=" + day)

	booked, err := model.Query[models.SalonAppointment]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(booked) != 2 || booked[0].StylistID == booked[1].StylistID {
		t.Fatalf("las dos citas debían repartirse entre las especialistas: %+v", booked)
	}
	for _, appointment := range booked {
		if appointment.StylistID != rosa.ID && appointment.StylistID != lia.ID {
			t.Fatalf("la cita quedó con una especialista desconocida: %d", appointment.StylistID)
		}
	}

	// Con las dos ocupadas, no hay a quién darle la hora.
	book("Cata", "70700023", "10:30").AssertInvalidMessage("start", "Ninguna especialista está libre de 10:30 a 11:30. Elige otra hora.")
}

func TestSalonReturningClientIsTaggedAsRegular(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "0")
	salonStylist(client, "Rosa", 9*60, 18*60)
	day := salonTomorrow(client)

	// Una clienta con visitas y sin campaña queda etiquetada como clienta fija.
	regular := client.Create(factories.SalonClient, func(c *models.SalonClient) {
		c.Phone = "70700010"
		c.VisitsCount = 3
	})

	bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "09:00",
		"name":     regular.Name,
		"phone":    regular.Phone,
		"source":   "whatsapp",
	}).AssertCreated()

	repeat, err := model.Query[models.SalonAppointment]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if repeat.Source != models.SalonSourceRepeat {
		t.Fatalf("una clienta con visitas debía contarse como fija, se contó como %q", repeat.Source)
	}

	// Pero si vuelve por un anuncio, el origen del anuncio manda: es lo que mide
	// si la plata puesta en TikTok trajo gente de vuelta.
	bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     day,
		"start":    "11:00",
		"name":     regular.Name,
		"phone":    regular.Phone,
		"source":   "tiktok",
		"campaign": "remarketing",
	}).AssertCreated()

	fromAd, err := model.Query[models.SalonAppointment]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if fromAd.Source != models.SalonSourceTikTok {
		t.Fatalf("la atribución del anuncio se perdió: %q", fromAd.Source)
	}
}

func storedAppointment(t *testing.T, client *laraveltest.Client, code string) models.SalonAppointment {
	t.Helper()

	appointment, err := model.Query[models.SalonAppointment]().WhereEq("code", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func storedAppointmentByID(t *testing.T, client *laraveltest.Client, id int64) models.SalonAppointment {
	t.Helper()

	appointment, err := model.Find[models.SalonAppointment](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestConfirmingNeedsTheDepositPaid(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	salonStylist(client, "Rosa", 9*60, 18*60)

	placed := bookSalon(client, map[string]any{
		"services": []int64{cut.ID},
		"date":     salonTomorrow(client),
		"start":    "10:00",
		"name":     "Lucía",
		"phone":    "70700031",
		"source":   "tiktok",
	}).AssertCreated().JSON[bookedAppointment]()
	appointment := storedAppointment(t, client, placed.Appointment.Code)
	path := fmt.Sprintf("/salon/appointments/%d", appointment.ID)

	// El botón no se salta la seña.
	client.ActingAs(&cashier).From("/salon/agenda").Patch(path, url.Values{"status": {"confirmed"}}).
		AssertInvalidMessage("status", "Falta el anticipo de 50.00 Bs: regístralo en la ficha de la cita "+appointment.Code+" y se confirma sola.")
	if storedAppointmentByID(t, client, appointment.ID).Status != models.SalonPendingDeposit {
		t.Fatal("la cita no debía confirmarse sin anticipo")
	}

	// Cobrada la seña en el mostrador, la cita se confirma sola.
	client.ActingAs(&cashier).From(path).Post(path+"/payments", url.Values{
		"amount": {"50.00"},
		"method": {models.SalonCash},
	}).AssertRedirectBack()
	if storedAppointmentByID(t, client, appointment.ID).Status != models.SalonConfirmed {
		t.Fatal("el anticipo cobrado debía confirmar la cita")
	}
}
