package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func salonQRFile() webtest.File {
	return webtest.FakeImage("qr_image", "qr.png", 240, 240)
}

func salonAdmin(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.SalonAdmin))
}

// salonService crea un servicio del catálogo con su duración, precio y seña.
func salonService(client *laraveltest.Client, name string, minutes int64, price, deposit string) models.SalonService {
	return client.Create(factories.SalonService, func(service *models.SalonService) {
		service.Name = name
		service.DurationMinutes = minutes
		service.Price = numeric.MustParse(price)
		service.DepositAmount = numeric.MustParse(deposit)
	})
}

// salonStylist crea una especialista que atiende de lunes a domingo entre las horas
// dadas, que es lo que necesita el motor de disponibilidad para tener turnos.
func salonStylist(client *laraveltest.Client, name string, startMin, endMin int64) models.SalonStylist {
	stylist := client.Create(factories.SalonStylist, func(s *models.SalonStylist) {
		s.Name = name
	})

	var hours []models.SalonStylistHours
	for weekday := int64(0); weekday <= 6; weekday++ {
		hours = append(hours, models.SalonStylistHours{
			StylistID: stylist.ID,
			Weekday:   weekday,
			StartMin:  startMin,
			EndMin:    endMin,
			Active:    true,
		})
	}
	if err := model.InsertMany(client.Context(), hours); err != nil {
		panic(err)
	}

	return stylist
}

// salonTomorrow es el día que usan las pruebas de agenda: mañana nunca choca con
// la regla de que un turno de hoy que ya pasó no se ofrece.
func salonTomorrow(client *laraveltest.Client) string {
	return models.SalonDate(client.Now().Add(24 * time.Hour))
}

func TestSalonAvailabilityRespectsHoursBreaksBlocksAndBookings(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "0")
	stylist := salonStylist(client, "Rosa", 9*60, 13*60)

	// Corta de 11:00 a 12:00, así que ese turno no se ofrece.
	if _, err := model.Query[models.SalonStylistHours]().
		WhereEq("stylist_id", stylist.ID).
		Update(client.Context(), db.Values{"break_start_min": 11 * 60, "break_end_min": 12 * 60}); err != nil {
		t.Fatal(err)
	}

	day := salonTomorrow(client)
	available, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Turno de 9 a 13 con una hora de corte al mediodía deja 09:00, 09:30, 10:00
	// y 12:00: los de 10:30 en adelante pisan el almuerzo.
	if got := slotStarts(available.Slots); !equalMinutes(got, []int64{540, 570, 600, 720}) {
		t.Fatalf("horarios inesperados con descanso: %v", got)
	}

	// Una cita viva a las 09:00 tapa los turnos que la pisan.
	client.Create(factories.SalonClient)
	bookSalonAppointment(t, client, stylist.ID, day, 540, 600, models.SalonConfirmed)

	available, err = actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := slotStarts(available.Slots); !equalMinutes(got, []int64{600, 720}) {
		t.Fatalf("una cita confirmada no liberó bien la agenda: %v", got)
	}

	// Un bloqueo de todo el salón deja el día sin un solo turno.
	client.Create(factories.SalonStylist)
	if err := model.Create(client.Context(), &models.SalonBlock{BlockDate: day, Reason: strptr("Feriado")}); err != nil {
		t.Fatal(err)
	}

	available, err = actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(available.Slots) != 0 {
		t.Fatalf("un feriado del salón dejó turnos abiertos: %v", slotStarts(available.Slots))
	}
}

func TestSalonAvailabilityAddsUpServicesAndBalancesStylists(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "20.00")
	color := salonService(client, "Color", 90, "250.00", "50.00")

	busy := salonStylist(client, "Ana", 9*60, 18*60)
	free := salonStylist(client, "Beatriz", 9*60, 18*60)

	day := salonTomorrow(client)

	// Ana ya tiene una cita del día, así que el reparto parejo manda los turnos
	// libres a Beatriz.
	bookSalonAppointment(t, client, busy.ID, day, 15*60, 16*60, models.SalonConfirmed)

	available, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID, color.ID},
	})
	if err != nil {
		t.Fatal(err)
	}

	if available.TotalDuration != 150 {
		t.Fatalf("la duración de dos servicios debía sumar 150 minutos, sumó %d", available.TotalDuration)
	}
	if available.Subtotal.String() != "330" && available.Subtotal.String() != "330.00" {
		t.Fatalf("el subtotal de dos servicios debía ser 330, fue %s", available.Subtotal)
	}
	if available.DepositRequired.String() != "70" && available.DepositRequired.String() != "70.00" {
		t.Fatalf("la seña de dos servicios debía ser 70, fue %s", available.DepositRequired)
	}
	if len(available.Slots) == 0 {
		t.Fatal("no se ofreció ningún horario con dos especialistas libres")
	}
	for _, slot := range available.Slots {
		if slot.StylistID != free.ID {
			t.Fatalf("el turno de las %s se asignó a la especialista con más citas", slot.Start)
		}
	}

	// Pedir una especialista concreta ignora el reparto y usa solo su agenda.
	only, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID},
		StylistID:  busy.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range only.Slots {
		if slot.StylistID != busy.ID {
			t.Fatalf("pedir a una especialista devolvió el turno de otra: %d", slot.StylistID)
		}
		if slot.StartMin < 16*60 && slot.EndMin > 15*60 {
			t.Fatalf("se ofreció un turno encima de su cita de las 15:00: %s", slot.Start)
		}
	}
}

func TestSalonAvailabilityIgnoresCancelledAndPastSlots(t *testing.T) {
	client := tests.New(t)

	cut := salonService(client, "Corte", 60, "80.00", "0")
	stylist := salonStylist(client, "Rosa", 9*60, 12*60)
	day := salonTomorrow(client)

	// Lo cancelado, lo vencido y el plantón devuelven el horario a la agenda.
	bookSalonAppointment(t, client, stylist.ID, day, 540, 600, models.SalonCancelled)
	bookSalonAppointment(t, client, stylist.ID, day, 600, 660, models.SalonExpired)
	bookSalonAppointment(t, client, stylist.ID, day, 660, 720, models.SalonNoShow)

	available, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       day,
		ServiceIDs: []int64{cut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := slotStarts(available.Slots); !equalMinutes(got, []int64{540, 570, 600, 630, 660}) {
		t.Fatalf("los estados que liberan agenda no devolvieron sus horarios: %v", got)
	}

	// Un día que ya pasó no ofrece nada.
	past, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       models.SalonDate(client.Now().Add(-48 * time.Hour)),
		ServiceIDs: []int64{cut.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(past.Slots) != 0 {
		t.Fatalf("un día pasado ofreció horarios: %v", slotStarts(past.Slots))
	}
}

func TestSalonBackofficeAccessIsScopedToSalonSection(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	apparel := admin(client)
	buyer := client.Create(factories.User)

	// Quien solo administra el salón entra a / y va a parar a su panel.
	client.ActingAs(&owner).Get("/").AssertRedirect("/salon")
	client.ActingAs(&owner).Get("/salon").AssertOK().AssertInertia("Salon/Dashboard")
	client.ActingAs(&owner).Get("/salon/services").AssertOK().AssertInertia("Salon/Services/Index")
	client.ActingAs(&owner).Get("/salon/stylists").AssertOK().AssertInertia("Salon/Stylists/Index")
	client.ActingAs(&owner).Get("/salon/settings").AssertOK().AssertInertia("Salon/Settings/Index")

	// Y no entra a la tienda ni a perfumería.
	client.ActingAs(&owner).Get("/products").AssertForbidden()
	client.ActingAs(&owner).Get("/orders").AssertForbidden()
	client.ActingAs(&owner).Get("/perfumes").AssertForbidden()

	// El administrador con alcance completo sí entra al salón.
	client.ActingAs(&apparel).Get("/salon").AssertOK().AssertInertia("Salon/Dashboard")

	// Un cliente no entra al backoffice.
	client.ActingAs(&buyer).Get("/salon").AssertForbidden()
	client.Get("/salon").AssertRedirect("/login")
}

func TestSalonSettingsSaveTheirOwnQRAndRules(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	client.ActingAs(&owner).Upload("/salon/settings", url.Values{
		"_method":              {"patch"},
		"name":                 {"Studio Belleza"},
		"address":              {"Av. Ballivián 1234"},
		"whatsapp":             {"+591 707 12345"},
		"qr_bank":              {"Banco Unión"},
		"qr_holder":            {"María Quispe"},
		"qr_note":              {"Pon tu código de cita"},
		"slot_step_minutes":    {"15"},
		"deposit_hold_minutes": {"45"},
		"commission_base":      {"gross"},
	}, salonQRFile()).AssertRedirect("/salon/settings")

	settings, err := models.LoadSalonSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if settings.Name != "Studio Belleza" {
		t.Fatalf("el nombre del salón no se guardó: %q", settings.Name)
	}
	if settings.WhatsApp != "70712345" {
		t.Fatalf("el WhatsApp debía normalizarse a ocho dígitos, quedó %q", settings.WhatsApp)
	}
	if settings.QRImagePath == "" {
		t.Fatal("el QR propio del salón no quedó guardado")
	}
	if settings.SlotStep() != 15 || settings.DepositHoldMinutes != 45 {
		t.Fatalf("las reglas de la agenda no se guardaron: paso %d, espera %d", settings.SlotStep(), settings.DepositHoldMinutes)
	}
	if settings.CommissionBase != models.SalonCommissionGross {
		t.Fatalf("la base de la comisión no se guardó: %q", settings.CommissionBase)
	}

	// Un WhatsApp que no es un número boliviano no pasa.
	client.ActingAs(&owner).Patch("/salon/settings", url.Values{
		"name":                 {"Studio Belleza"},
		"whatsapp":             {"123"},
		"slot_step_minutes":    {"30"},
		"deposit_hold_minutes": {"60"},
		"commission_base":      {"net"},
	}).AssertInvalid("whatsapp")
}

func TestSalonStylistHoursReplaceTheWholeWeek(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	stylist := client.Create(factories.SalonStylist, func(s *models.SalonStylist) { s.Name = "Rosa" })

	hoursPath := fmt.Sprintf("/salon/stylists/%d/hours", stylist.ID)

	client.ActingAs(&owner).PatchJSON(hoursPath, map[string]any{
		"days": []map[string]any{
			{"weekday": 1, "active": true, "start_min": "09:00", "end_min": "18:00", "break_start_min": "13:00", "break_end_min": "14:00"},
			{"weekday": 2, "active": true, "start_min": "10:00", "end_min": "19:00"},
			{"weekday": 0, "active": false, "start_min": "09:00", "end_min": "18:00"},
		},
	}).AssertRedirect("/salon/stylists")

	hours, err := model.Query[models.SalonStylistHours]().WhereEq("stylist_id", stylist.ID).OrderBy("weekday").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(hours) != 2 {
		t.Fatalf("debían quedar dos días cargados, quedaron %d", len(hours))
	}
	if hours[0].Weekday != 1 || hours[0].StartMin != 540 || hours[0].EndMin != 1080 {
		t.Fatalf("el lunes no se guardó como minutos del día: %+v", hours[0])
	}
	if hours[0].BreakStartMin == nil || *hours[0].BreakStartMin != 780 {
		t.Fatalf("el descanso del lunes no se guardó: %+v", hours[0])
	}
	if hours[1].BreakStartMin != nil {
		t.Fatalf("el martes no tenía descanso y quedó con uno: %+v", hours[1])
	}

	// Un turno que cierra antes de abrir se rechaza con su mensaje.
	client.ActingAs(&owner).PatchJSON(hoursPath, map[string]any{
		"days": []map[string]any{
			{"weekday": 3, "active": true, "start_min": "18:00", "end_min": "09:00"},
		},
	}).AssertInvalid("days")

	// Un descanso fuera del turno tampoco.
	client.ActingAs(&owner).PatchJSON(hoursPath, map[string]any{
		"days": []map[string]any{
			{"weekday": 3, "active": true, "start_min": "09:00", "end_min": "18:00", "break_start_min": "20:00", "break_end_min": "21:00"},
		},
	}).AssertInvalid("days")
}

// bookSalonAppointment deja una cita cargada directamente en la agenda, que es
// lo que necesitan las pruebas del motor de disponibilidad.
func bookSalonAppointment(t *testing.T, client *laraveltest.Client, stylistID int64, day string, start, end int64, status models.SalonAppointmentStatus) models.SalonAppointment {
	t.Helper()

	_, hash := models.NewToken()
	appointment := models.SalonAppointment{
		TokenHash:       hash,
		ClientName:      "Ana",
		ClientPhone:     "70712345",
		StylistID:       stylistID,
		AppointmentDate: day,
		StartMin:        start,
		EndMin:          end,
		Status:          status,
		Source:          models.SalonSourceWhatsApp,
		Subtotal:        numeric.MustParse("80.00"),
		Total:           numeric.MustParse("80.00"),
	}
	if err := model.Create(client.Context(), &appointment); err != nil {
		t.Fatal(err)
	}
	appointment.Code = models.NewSalonCode(appointment.ID)
	if err := model.Save(client.Context(), &appointment); err != nil {
		t.Fatal(err)
	}

	return appointment
}

func slotStarts(slots []actions.SalonSlot) []int64 {
	starts := make([]int64, len(slots))
	for i, slot := range slots {
		starts[i] = slot.StartMin
	}

	return starts
}

func equalMinutes(got, want []int64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}

	return true
}

func strptr(value string) *string {
	return &value
}
