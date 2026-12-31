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

func salonAmount(t *testing.T, what string, got numeric.Decimal, want string) {
	t.Helper()

	if got.Cmp(numeric.MustParse(want)) != 0 {
		t.Fatalf("%s: quería %s y quedó %s", what, want, got)
	}
}

// salonWalkIn registra y cobra en efectivo una atención de la caja.
func salonWalkIn(t *testing.T, client *laraveltest.Client, paid string, items ...actions.SalonCheckoutItem) models.SalonAppointment {
	t.Helper()

	walkIn := actions.SalonWalkIn{Name: "Ana", Source: models.SalonSourceWalkIn, Items: items}
	if paid != "" {
		walkIn.Payments = []actions.SalonCheckoutPayment{{Amount: numeric.MustParse(paid), Method: models.SalonCash}}
	}
	appointment, err := actions.RegisterSalonWalkIn(client.Context(), walkIn)
	if err != nil {
		t.Fatal(err)
	}

	return chargedSalonAppointment(t, client, appointment.ID)
}

func TestSalonAssistantTakesPartOfThePriceAtHerOwnRate(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	color := salonService(client, "Color", 90, "300.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	lia := salonStylist(client, "Lía", 9*60, 18*60)

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                                     {"Ana"},
		"source":                                   {models.SalonSourceWalkIn},
		"items[0][service_id]":                     {fmt.Sprint(color.ID)},
		"items[0][stylist_id]":                     {fmt.Sprint(rosa.ID)},
		"items[0][assistants][0][stylist_id]":      {fmt.Sprint(lia.ID)},
		"items[0][assistants][0][amount]":          {"100"},
		"items[0][assistants][0][commission_rate]": {"30"},
		"payments[0][method]":                      {models.SalonCash},
		"payments[0][amount]":                      {"300"},
	}).AssertRedirect("/salon/walkins")

	appointment, err := model.Query[models.SalonAppointment]().With("items", "payments").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(appointment.Items) != 2 {
		t.Fatalf("debían quedar dos líneas: %+v", appointment.Items)
	}
	principal, assistant := appointment.Items[0], appointment.Items[1]
	salonAmount(t, "parte de la principal", principal.NetPrice, "200")
	salonAmount(t, "comisión de la principal", principal.CommissionAmount, "80")
	salonAmount(t, "comisión de la asistente", assistant.CommissionAmount, "30")
	salonAmount(t, "total", appointment.Total, "300")
	if !assistant.IsAssistant || assistant.DurationMinutes != 0 || assistant.LineGroup != principal.LineGroup {
		t.Fatalf("la línea de la asistente quedó mal: %+v", assistant)
	}
	if by := appointment.Payments[0].CreatedByID; by == nil || *by != cashier.ID {
		t.Fatalf("el pago no anotó quién cobró: %v", by)
	}

	report, err := actions.SalonFinanceReport(client.Context(), appointment.AppointmentDate, appointment.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.ByCashier) != 1 || report.ByCashier[0].Label != cashier.FullName() {
		t.Fatalf("el cobro por cajera quedó mal: %+v", report.ByCashier)
	}
}

func TestSalonAssistantCannotTakeTheWholePrice(t *testing.T) {
	client := tests.New(t)
	color := salonService(client, "Color", 90, "300.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	lia := salonStylist(client, "Lía", 9*60, 18*60)

	_, err := actions.RegisterSalonWalkIn(client.Context(), actions.SalonWalkIn{
		Name:   "Ana",
		Source: models.SalonSourceWalkIn,
		Items: []actions.SalonCheckoutItem{{
			ServiceID:  color.ID,
			StylistID:  rosa.ID,
			Assistants: []actions.SalonAssistant{{StylistID: lia.ID, Amount: numeric.MustParse("300")}},
		}},
	})
	if err == nil {
		t.Fatal("la asistente no puede llevarse todo el precio")
	}
}

func TestSalonModelPaysNothingButTheSpecialistEarns(t *testing.T) {
	client := tests.New(t)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	done := salonWalkIn(t, client, "", actions.SalonCheckoutItem{ServiceID: cut.ID, StylistID: rosa.ID, IsModel: true})

	salonAmount(t, "total", done.Total, "0")
	salonAmount(t, "pago de modelo", done.Items[0].CommissionAmount, "40")
}

func TestSalonProductsRecordWhoSpentTooMuchAndWhoSold(t *testing.T) {
	client := tests.New(t)
	bun := salonService(client, "Peinado", 60, "150.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	kind := models.SalonSalePercent
	donut := client.Create(factories.SalonDye)
	donut.CommissionKind, donut.CommissionValue = &kind, numeric.MustParse("10")
	if err := model.Save(client.Context(), &donut); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SalonServiceProduct{ServiceID: bun.ID, ProductID: donut.ID, Quantity: numeric.MustParse("30")}); err != nil {
		t.Fatal(err)
	}

	appointment, err := actions.RegisterSalonWalkIn(client.Context(), actions.SalonWalkIn{
		Name:     "Ana",
		Source:   models.SalonSourceWalkIn,
		Items:    []actions.SalonCheckoutItem{{ServiceID: bun.ID, StylistID: rosa.ID}},
		Uses:     []actions.SalonProductUse{{ProductID: donut.ID, Quantity: numeric.MustParse("50")}},
		Sales:    []actions.SalonProductSale{{ProductID: donut.ID, Packages: numeric.MustParse("2"), StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{{Amount: numeric.MustParse("290"), Method: models.SalonCash}},
	})
	if err != nil {
		t.Fatal(err)
	}
	day := appointment.AppointmentDate

	usage, err := actions.SalonProductUsage(client.Context(), day, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(usage) != 1 || usage[0].Stylist != "Rosa" {
		t.Fatalf("el consumo quedó mal: %+v", usage)
	}
	salonAmount(t, "exceso", usage[0].Excess, "20")
	salonAmount(t, "costo del exceso", usage[0].ExcessCost, "15")

	row := salonCommissionRow(t, client, rosa.ID, day, day)
	salonAmount(t, "comisión por venta", row.SaleEarned, "14")
	salonAmount(t, "ganado", row.Earned, "74")
}

func TestSalonWeekPaysPreviousPendingMinusAdvances(t *testing.T) {
	client := tests.New(t)
	cut := salonService(client, "Corte", 60, "100.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	item := actions.SalonCheckoutItem{ServiceID: cut.ID, StylistID: rosa.ID}

	first := salonWalkIn(t, client, "100", item)
	client.Travel(7 * 24 * time.Hour)
	second := salonWalkIn(t, client, "100", item)

	if _, err := actions.PaySalonCommissions(client.Context(), actions.SalonPayoutRequest{
		StylistID: rosa.ID, Kind: models.SalonPayoutAdvance, Amount: numeric.MustParse("30"), Method: models.SalonCash,
	}); err != nil {
		t.Fatal(err)
	}

	from, to := models.SalonWeek(second.AppointmentDate, 1)
	row := salonCommissionRow(t, client, rosa.ID, from, to)
	salonAmount(t, "semana", row.Earned, "40")
	salonAmount(t, "pendiente anterior", row.Previous, "40")
	salonAmount(t, "adelantos", row.Advances, "30")
	salonAmount(t, "a pagar", row.Due, "50")

	if _, err := actions.PaySalonCommissions(client.Context(), actions.SalonPayoutRequest{
		StylistID: rosa.ID, Kind: models.SalonPayoutCommission, Amount: row.Due, Method: models.SalonCash, PeriodFrom: from, PeriodTo: to,
	}); err != nil {
		t.Fatal(err)
	}

	row = salonCommissionRow(t, client, rosa.ID, from, to)
	salonAmount(t, "a pagar después", row.Due, "0")
	salonAmount(t, "sin liquidar", row.Unsettled, "0")
	for _, id := range []int64{first.ID, second.ID} {
		if chargedSalonAppointment(t, client, id).Items[0].PayoutID == nil {
			t.Fatalf("la línea de la cita %d no quedó liquidada", id)
		}
	}
}

func TestSalonWeekStartsOnTheConfiguredDay(t *testing.T) {
	// El 2026-12-31 es jueves.
	if from, to := models.SalonWeek("2026-12-31", 1); from != "2026-12-28" || to != "2027-01-03" {
		t.Fatalf("semana de lunes: %s %s", from, to)
	}
	if from, to := models.SalonWeek("2026-12-31", 5); from != "2026-12-25" || to != "2026-12-31" {
		t.Fatalf("semana de viernes: %s %s", from, to)
	}
}

// noDepositBooking agenda mañana sin anticipo desde el panel.
func noDepositBooking(t *testing.T, client *laraveltest.Client, service, stylist int64, start int64) models.SalonAppointment {
	t.Helper()

	appointment, _, err := actions.BookSalonAppointment(client.Context(), actions.SalonBooking{
		ServiceIDs: []int64{service}, StylistID: stylist, Date: salonTomorrow(client), StartMin: start,
		Name: "Ana", Phone: "70711234", Source: models.SalonSourceWhatsApp, Manual: true, NoDeposit: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	return appointment
}

func TestSalonRescheduleKeepsTheAdvanceAndRejectsBusyHours(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	lia := salonStylist(client, "Lía", 9*60, 18*60)

	moving := noDepositBooking(t, client, cut.ID, rosa.ID, 9*60)
	if moving.Status != models.SalonConfirmed || !moving.DepositRequired.IsZero() {
		t.Fatalf("sin anticipo debía nacer confirmada: %+v", moving)
	}
	noDepositBooking(t, client, cut.ID, lia.ID, 11*60)
	if err := actions.TakeSalonAdvance(client.Context(), &moving, actions.SalonCheckoutPayment{Amount: numeric.MustParse("30"), Method: models.SalonCash}); err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/salon/appointments/%d", moving.ID)
	client.ActingAs(&cashier).From(path).Post(path+"/reschedule", url.Values{
		"date": {salonTomorrow(client)}, "start": {"11:00"}, "stylist_id": {fmt.Sprint(lia.ID)},
	}).AssertInvalid("start")

	client.ActingAs(&cashier).From(path).Post(path+"/reschedule", url.Values{
		"date": {salonTomorrow(client)}, "start": {"15:00"}, "stylist_id": {fmt.Sprint(lia.ID)},
	}).AssertRedirect(path)

	moved := chargedSalonAppointment(t, client, moving.ID)
	if moved.StartMin != 15*60 || moved.EndMin != 16*60 || moved.StylistID != lia.ID || moved.Items[0].StylistID != lia.ID {
		t.Fatalf("la cita no se movió bien: %+v", moved)
	}
	salonAmount(t, "anticipo", moved.PaidAmount, "30")
}

func TestSalonRefundLeavesTodaysTillAndStopsAtWhatWasPaid(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	appointment := noDepositBooking(t, client, cut.ID, rosa.ID, 9*60)
	if err := actions.TakeSalonAdvance(client.Context(), &appointment, actions.SalonCheckoutPayment{Amount: numeric.MustParse("50"), Method: models.SalonCash}); err != nil {
		t.Fatal(err)
	}
	if err := actions.CancelSalonAppointment(client.Context(), &appointment); err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/salon/appointments/%d", appointment.ID)
	refund := func(amount string) url.Values {
		return url.Values{"amount": {amount}, "method": {models.SalonCash}, "reason": {"Se enfermó"}}
	}
	client.ActingAs(&cashier).From(path).Post(path+"/refunds", refund("20")).AssertRedirect(path)
	client.ActingAs(&cashier).From(path).Post(path+"/refunds", refund("40")).AssertInvalid("amount")

	today := models.SalonToday(client.Context())
	report, err := actions.SalonFinanceReport(client.Context(), today, salonTomorrow(client))
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "devuelto", report.Refunds, "20")
	salonAmount(t, "salidas en efectivo", report.CashOut, "20")
	salonAmount(t, "retenido", report.RetainedDeposits, "30")
}

func TestSalonServiceSavesItsRecipeAndFixedCommission(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	dye := client.Create(factories.SalonDye)

	client.ActingAs(&owner).Post("/salon/services", url.Values{
		"name":                      {"Peinado"},
		"category":                  {models.SalonServiceCategories[0]},
		"duration_minutes":          {"90"},
		"price":                     {"150"},
		"default_commission_amount": {"35"},
		"products[0][product_id]":   {fmt.Sprint(dye.ID)},
		"products[0][quantity]":     {"30"},
		"active":                    {"1"},
	}).AssertRedirect("/salon/services")

	service, err := model.Query[models.SalonService]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "comisión fija", *service.DefaultCommissionAmount, "35")
	recipes, err := models.SalonServiceUses(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(recipes) != 1 || recipes[0].ServiceID != service.ID {
		t.Fatalf("la lista del servicio no se guardó: %+v", recipes)
	}
}
