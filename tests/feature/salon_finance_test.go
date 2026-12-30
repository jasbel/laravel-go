package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestSalonSeederLeavesTheDemoShopReady(t *testing.T) {
	client := tests.New(t, laraveltest.SeedOnce("salon"))

	settings, err := models.LoadSalonSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if settings.Name != "Salón Estilo" {
		t.Fatalf("el seeder no configuró el salón: %q", settings.Name)
	}

	stylists, err := model.Query[models.SalonStylist]().With("hours").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(stylists) != 3 {
		t.Fatalf("el seeder debía dejar tres especialistas, dejó %d", len(stylists))
	}
	for _, stylist := range stylists {
		if len(stylist.Hours) != 7 {
			t.Fatalf("%s quedó sin su horario de la semana: %+v", stylist.Name, stylist.Hours)
		}
	}

	services, err := model.Query[models.SalonService]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if services != 8 {
		t.Fatalf("el seeder debía dejar ocho servicios, dejó %d", services)
	}

	completed, err := model.Query[models.SalonAppointment]().WhereEq("status", models.SalonCompleted).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if completed < 3 {
		t.Fatalf("el seeder debía dejar atenciones cobradas, dejó %d", completed)
	}

	expenses, err := model.Query[models.SalonExpense]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if expenses < 3 {
		t.Fatalf("el seeder debía dejar egresos, dejó %d", expenses)
	}

	// El cierre de ayer guarda congelados los mismos números que el balance
	// vuelve a calcular: el arqueo cuadró a la perfección.
	yesterday := models.SalonDate(client.Now().AddDate(0, 0, -1))
	closure, err := model.Query[models.SalonCashClosure]().WhereEq("closure_date", yesterday).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !closure.CashDifference.IsZero() {
		t.Fatalf("el cierre demo no cuadró: %+v", closure)
	}

	report, err := actions.SalonFinanceReport(client.Context(), yesterday, yesterday)
	if err != nil {
		t.Fatal(err)
	}
	if closure.CashIn.Cmp(report.CashIn) != 0 || closure.CashOut.Cmp(report.CashOut) != 0 || closure.NetProfit.Cmp(report.NetProfit) != 0 {
		t.Fatalf("el cierre guardado no cuadra con el balance recalculado: %+v vs %+v", closure, report)
	}

	// Y el panel del salón abre con todo esto cargado.
	owner := salonAdmin(client)
	client.ActingAs(&owner).Get("/salon").AssertOK().AssertInertia("Salon/Dashboard")
	client.ActingAs(&owner).Get("/salon/agenda").AssertOK().AssertInertia("Salon/Agenda/Index")
	client.ActingAs(&owner).Get("/salon/balance?from=" + yesterday + "&to=" + yesterday).AssertOK().AssertInertia("Salon/Balance/Index")
	client.ActingAs(&owner).Get("/salon/commissions").AssertOK().AssertInertia("Salon/Commissions/Index")
	client.ActingAs(&owner).Get("/salon/clients").AssertOK().AssertInertia("Salon/Clients/Index")
}

func receiptFile() webtest.File {
	return webtest.FakeImage("receipt", "recibo.png", 320, 480)
}

func TestSalonFinanceReportSplitsCashBankAndProfit(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	appointment, cut, rosa := readySalonAppointment(t, client)
	err := actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("30.00"), Method: models.SalonCash},
			{Amount: numeric.MustParse("40.00"), Method: models.SalonQR},
		},
		Discount:       numeric.MustParse("10.00"),
		DiscountReason: "Clienta fija",
	})
	if err != nil {
		t.Fatal(err)
	}

	today := models.SalonToday(client.Context())

	// La plata que salió: insumos del cajón y publicidad del banco.
	if err := model.Create(client.Context(), &models.SalonExpense{
		ExpenseDate: today,
		Category:    models.SalonExpenseSupplies,
		Description: "Ampollas",
		Amount:      numeric.MustParse("20.00"),
		Method:      models.SalonCash,
		CreatedByID: &owner.ID,
	}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SalonExpense{
		ExpenseDate: today,
		Category:    models.SalonExpenseAds,
		Description: "TikTok",
		Amount:      numeric.MustParse("50.00"),
		Method:      models.SalonQR,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.PaySalonCommissions(client.Context(), actions.SalonPayoutRequest{
		StylistID: rosa.ID,
		Kind:      models.SalonPayoutCommission,
		Amount:    numeric.MustParse("15.00"),
		Method:    models.SalonCash,
	}); err != nil {
		t.Fatal(err)
	}

	// Lo comercial mira el día de la atención.
	sold, err := actions.SalonFinanceReport(client.Context(), appointment.AppointmentDate, appointment.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	if sold.Completed != 1 || sold.GrossSales.Cmp(numeric.MustParse("80")) != 0 || sold.NetSales.Cmp(numeric.MustParse("70")) != 0 {
		t.Fatalf("las ventas del día quedaron mal: %+v", sold)
	}
	if sold.TotalDiscounts.Cmp(numeric.MustParse("10")) != 0 || len(sold.DiscountsByReason) != 1 || sold.DiscountsByReason[0].Label != "Clienta fija" {
		t.Fatalf("los descuentos no contaron su motivo: %+v", sold.DiscountsByReason)
	}
	if sold.CommissionsGenerated.Cmp(numeric.MustParse("28")) != 0 {
		t.Fatalf("las comisiones devengadas quedaron mal: %s", sold.CommissionsGenerated)
	}
	if len(sold.Sources) != 1 || sold.Sources[0].Label != "WhatsApp" || sold.Sources[0].Amount.Cmp(numeric.MustParse("70")) != 0 {
		t.Fatalf("el rendimiento por origen quedó mal: %+v", sold.Sources)
	}

	// El flujo de caja mira el día en que la plata entró: hoy, que es cuando se
	// cobró y salieron los gastos.
	flow, err := actions.SalonFinanceReport(client.Context(), today, today)
	if err != nil {
		t.Fatal(err)
	}
	if flow.CashIn.Cmp(numeric.MustParse("30")) != 0 || flow.QRIn.Cmp(numeric.MustParse("40")) != 0 || flow.BankIn.Cmp(numeric.MustParse("40")) != 0 {
		t.Fatalf("las entradas de caja quedaron mal: %+v", flow)
	}
	if flow.CashOut.Cmp(numeric.MustParse("35")) != 0 || flow.BankOut.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("las salidas de caja quedaron mal: %+v", flow)
	}
	if flow.OperatingExpenses.Cmp(numeric.MustParse("70")) != 0 || flow.StylistPayouts.Cmp(numeric.MustParse("15")) != 0 {
		t.Fatalf("los egresos quedaron mal: %+v", flow)
	}

	// Un rango que abarca el día de la atención y el de la caja une las dos
	// miradas: 70 de ventas, 70 de gastos y 28 de comisiones.
	wide, err := actions.SalonFinanceReport(client.Context(), today, appointment.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	if wide.NetProfit.Cmp(numeric.MustParse("-28")) != 0 {
		t.Fatalf("la utilidad neta quedó mal: %s", wide.NetProfit)
	}

	// El balance del panel arma todo lo mismo.
	client.ActingAs(&owner).Get("/salon/balance?from=" + today + "&to=" + appointment.AppointmentDate).
		AssertOK().AssertInertia("Salon/Balance/Index")
}

func TestSalonCloseSalonDayCountsTheDrawer(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	appointment, cut, rosa := readySalonAppointment(t, client)
	err := actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("80.00"), Method: models.SalonCash},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// La caja del día cuenta los pagos con fecha contable de hoy, aunque la
	// atención sea de mañana.
	day := models.SalonToday(client.Context())
	if err := model.Create(client.Context(), &models.SalonExpense{
		ExpenseDate: day,
		Category:    models.SalonExpenseSupplies,
		Description: "Insumos del día",
		Amount:      numeric.MustParse("20.00"),
		Method:      models.SalonCash,
	}); err != nil {
		t.Fatal(err)
	}

	// Fondo de 50, entraron 80 en efectivo, salieron 20: el cajón debía 110.
	closure, err := actions.CloseSalonDay(client.Context(), actions.SalonCashCount{
		Day:         day,
		OpeningCash: numeric.MustParse("50.00"),
		CountedCash: numeric.MustParse("110.00"),
		ClosedBy:    &owner,
	})
	if err != nil {
		t.Fatal(err)
	}
	if closure.ExpectedCash.Cmp(numeric.MustParse("110")) != 0 || !closure.CashDifference.IsZero() {
		t.Fatalf("el arqueo no cuadró: %+v", closure)
	}
	// El cierre congela el día de caja: lo que entró y salió del cajón.
	if closure.CashIn.Cmp(numeric.MustParse("80")) != 0 || closure.CashOut.Cmp(numeric.MustParse("20")) != 0 {
		t.Fatalf("el cierre no congeló los números del día: %+v", closure)
	}

	// Volver a cerrar rehace el cierre del día, no lo duplica.
	_, err = actions.CloseSalonDay(client.Context(), actions.SalonCashCount{
		Day:         day,
		OpeningCash: numeric.MustParse("50.00"),
		CountedCash: numeric.MustParse("105.00"),
		ClosedBy:    &owner,
	})
	if err != nil {
		t.Fatal(err)
	}

	closures, err := model.Query[models.SalonCashClosure]().WhereEq("closure_date", day).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(closures) != 1 || closures[0].CountedCash.Cmp(numeric.MustParse("105")) != 0 || closures[0].CashDifference.Cmp(numeric.MustParse("-5")) != 0 {
		t.Fatalf("el segundo cierre no reemplazó al primero: %+v", closures)
	}

	// Y con la caja cerrada, el gasto de ese día ya no se puede borrar.
	expense, err := model.Query[models.SalonExpense]().WhereEq("expense_date", day).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).From("/salon/expenses").Delete(fmt.Sprintf("/salon/expenses/%d", expense.ID)).
		AssertRedirectBack()

	kept, err := model.Query[models.SalonExpense]().WhereEq("id", expense.ID).Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !kept {
		t.Fatal("se borró un gasto de un día ya cerrado")
	}
}

func TestSalonExpensesPageTakesMobileChargesWithReceipts(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	client.ActingAs(&owner).Get("/salon/expenses").AssertOK().AssertInertia("Salon/Expenses/Index")
	client.ActingAs(&owner).Get("/salon/expenses?from=nada&to=menos").AssertOK()

	client.ActingAs(&owner).Upload("/salon/expenses", url.Values{
		"category":    {models.SalonExpenseSupplies},
		"description": {"Esmalte semipermanente"},
		"amount":      {"65.00"},
		"method":      {models.SalonCash},
	}, receiptFile()).AssertRedirect("/salon/expenses")

	expense, err := model.Query[models.SalonExpense]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if expense.ReceiptPath == nil || !expense.HasReceipt() {
		t.Fatalf("el recibo no se guardó: %+v", expense)
	}
	if expense.ExpenseDate != models.SalonToday(client.Context()) {
		t.Fatalf("un egreso sin día debía caer en hoy, quedó %q", expense.ExpenseDate)
	}

	// La foto del recibo vive en el disco privado: solo sale por el panel.
	client.Get(fmt.Sprintf("/salon/expenses/%d/receipt", expense.ID)).AssertRedirect("/login")
	client.ActingAs(&owner).Get(fmt.Sprintf("/salon/expenses/%d/receipt", expense.ID)).AssertOK()
}

func TestSalonClientsPagesSearchAndKeepTheFicha(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)

	readySalonAppointment(t, client)

	client.ActingAs(&owner).Get("/salon/clients").AssertOK().AssertInertia("Salon/Clients/Index")
	client.ActingAs(&owner).Get("/salon/clients?q=ana").AssertOK().AssertInertia("Salon/Clients/Index")
	client.ActingAs(&owner).Get("/salon/clients?q=inexistente").AssertOK()

	salonClient, err := model.Query[models.SalonClient]().WhereEq("phone", "70711234").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/salon/clients/%d", salonClient.ID)
	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Salon/Clients/Show")

	client.ActingAs(&owner).From(path).Patch(path, url.Values{
		"name":  {"Ana Pérez de Rojas"},
		"notes": {"Rubio 7, le irrita el amoniaco"},
	}).AssertRedirectBack()

	saved, err := model.Find[models.SalonClient](client.Context(), salonClient.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "Ana Pérez de Rojas" || saved.Notes == nil || *saved.Notes != "Rubio 7, le irrita el amoniaco" {
		t.Fatalf("la ficha no quedó guardada: %+v", saved)
	}

	// El historial de la ficha sale del celular, aunque la cita se haya agendado
	// antes de que la ficha existiera.
	history, err := model.Query[models.SalonAppointment]().
		WhereEq("client_phone", saved.Phone).
		Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if history != 1 {
		t.Fatalf("el historial de la clienta quedó mal: %d citas", history)
	}
}

func TestSalonBalanceListsAttendancesAndExportsThemToCSV(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	cashier := salonCashier(client)

	appointment, cut, rosa := readySalonAppointment(t, client)
	err := actions.CheckoutSalonAppointment(client.Context(), &appointment, actions.SalonCheckout{
		Items: []actions.SalonCheckoutItem{{ServiceID: cut.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{
			{Amount: numeric.MustParse("30.00"), Method: models.SalonCash},
			{Amount: numeric.MustParse("40.00"), Method: models.SalonQR},
		},
		Discount:       numeric.MustParse("10.00"),
		DiscountReason: "Clienta fija",
	})
	if err != nil {
		t.Fatal(err)
	}

	day := appointment.AppointmentDate
	query := "?from=" + day + "&to=" + day

	client.ActingAs(&owner).Get("/salon/balance"+query).AssertOK().
		AssertProp("attendances.0.client_name", "Ana Pérez").
		AssertProp("attendances.0.services", "Corte").
		AssertProp("attendances.0.specialists", "Rosa").
		AssertProp("attendances.0.total", "70.00").
		AssertProp("attendances.0.payments", "Efectivo 30.00 + QR 40.00")

	client.ActingAs(&owner).Get("/salon/balance/export" + query).AssertOK().
		AssertDownload("salon-atenciones-" + day + "-al-" + day + ".csv").
		AssertSee("Atención;" + appointment.Code + ";Ana Pérez;70711234;Corte;Rosa;80,00;0,00;10,00;Clienta fija;70,00;70,00;0,00").
		AssertSee("Total;;1 atenciones y 0 ventas")

	// La cajera no ve la lista ni la descarga: tiene los montos y comisiones.
	client.ActingAs(&cashier).Get("/salon/balance").AssertOK().AssertProp("attendances", []any{})
	client.ActingAs(&cashier).Get("/salon/balance/export" + query).AssertForbidden()
}
