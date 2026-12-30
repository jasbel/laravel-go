package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func salonDye(client *laraveltest.Client) models.SalonProduct {
	return client.Create(factories.SalonDye)
}

func storedProduct(t *testing.T, client *laraveltest.Client, id int64) models.SalonProduct {
	t.Helper()

	product, err := model.Find[models.SalonProduct](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return product
}

func TestOwnerAddsADyeCountedInGrams(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	cashier := salonCashier(client)

	dye := url.Values{
		"category":      {models.SalonProductDyes},
		"brand":         {"Igora Royal"},
		"shade":         {"6.0"},
		"name":          {"Rubio oscuro"},
		"unit":          {models.SalonUnitGram},
		"package_size":  {"60"},
		"package_cost":  {"45.00"},
		"package_price": {"70.00"},
		"sellable":      {"1"},
		"min_stock":     {"60"},
		"stock":         {"3"},
		"active":        {"1"},
	}

	client.ActingAs(&cashier).Post("/salon/products", dye).AssertForbidden()
	client.ActingAs(&owner).Post("/salon/products", dye).AssertRedirect("/salon/products")

	product, err := model.Query[models.SalonProduct]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if product.Stock.Cmp(numeric.MustParse("180")) != 0 {
		t.Fatalf("tres tubos de 60 g debían ser 180 g, quedó %s", product.Stock)
	}
	if initial, err := model.Query[models.SalonStockMovement]().WhereEq("product_id", product.ID).First(client.Context()); err != nil || initial.Quantity.Cmp(numeric.MustParse("180")) != 0 {
		t.Fatalf("el stock inicial debía quedar en el historial: %+v, %v", initial, err)
	}
	if product.Label() != "Igora Royal 6.0 Rubio oscuro" {
		t.Fatalf("el nombre del tinte quedó mal: %q", product.Label())
	}

	// La cajera ve el inventario, pero no lo que costó.
	client.ActingAs(&cashier).Get("/salon/products").AssertOK().
		AssertInertia("Salon/Products/Index").
		AssertProp("products.0.package_cost", "0").
		AssertPropMissing("stockValue")
	client.ActingAs(&owner).Get("/salon/products").AssertOK().AssertProp("stockValue", "135.00")
}

func TestCashierReceivesStockAndThePaymentBecomesAnExpense(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	product := salonDye(client)
	path := fmt.Sprintf("/salon/products/%d", product.ID)

	client.ActingAs(&cashier).From(path).Post(path+"/entries", url.Values{
		"packages": {"4"},
		"paid":     {"200.00"},
		"method":   {models.SalonCash},
	}).AssertRedirectBack()

	received := storedProduct(t, client, product.ID)
	if received.Stock.Cmp(numeric.MustParse("360")) != 0 {
		t.Fatalf("cuatro tubos debían sumar 240 g a los 120: %s", received.Stock)
	}
	if received.PackageCost.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("el costo del tubo debía actualizarse a lo pagado: %s", received.PackageCost)
	}

	expense, err := model.Query[models.SalonExpense]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if expense.Category != models.SalonExpenseSupplies || expense.Amount.Cmp(numeric.MustParse("200")) != 0 || expense.Method != models.SalonCash {
		t.Fatalf("lo pagado no quedó como gasto de insumos: %+v", expense)
	}

	// Sin pago, solo suma al estante.
	client.ActingAs(&cashier).From(path).Post(path+"/entries", url.Values{"packages": {"1"}}).AssertRedirectBack()
	if count, _ := model.Query[models.SalonExpense]().Count(client.Context()); count != 1 {
		t.Fatalf("una entrada sin pago no debía crear gasto, hay %d", count)
	}

	client.ActingAs(&cashier).Get(path).AssertOK().AssertInertia("Salon/Products/Show").AssertProp("movements.0.kind", models.SalonStockPurchase)
}

func TestOnlyTheOwnerAdjustsTheCount(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	cashier := salonCashier(client)
	product := salonDye(client)
	path := fmt.Sprintf("/salon/products/%d", product.ID)

	client.ActingAs(&cashier).Post(path+"/counts", url.Values{"counted": {"100"}, "note": {"conteo"}}).AssertForbidden()
	client.ActingAs(&owner).From(path).Post(path+"/counts", url.Values{"counted": {"100"}}).AssertInvalid("note")
	client.ActingAs(&owner).From(path).Post(path+"/counts", url.Values{"counted": {"100"}, "note": {"Conteo de fin de mes"}}).AssertRedirectBack()

	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("100")) != 0 {
		t.Fatalf("el stock debía quedar en lo contado: %s", stock)
	}
	movement, err := model.Query[models.SalonStockMovement]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if movement.Kind != models.SalonStockAdjust || movement.Quantity.Cmp(numeric.MustParse("-20")) != 0 {
		t.Fatalf("el faltante debía quedar anotado: %+v", movement)
	}
}

func TestWalkInDiscountsTheDyeUsedInGrams(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	dyeService := salonService(client, "Tinte completo", 120, "250.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	product := salonDye(client)

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Ana"},
		"source":               {models.SalonSourceWalkIn},
		"items[0][service_id]": {fmt.Sprint(dyeService.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"uses[0][product_id]":  {fmt.Sprint(product.ID)},
		"uses[0][quantity]":    {"45"},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"250.00"},
	}).AssertRedirect("/salon/walkins")

	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("75")) != 0 {
		t.Fatalf("45 g usados debían dejar 75 g de 120: %s", stock)
	}

	appointment := lastWalkIn(t, client)
	use, err := model.Query[models.SalonStockMovement]().WhereEq("appointment_id", appointment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	// 45 g de un tubo de 60 g que costó 45 Bs: 0,75 Bs el gramo.
	if use.Kind != models.SalonStockUse || use.UnitCost.Cmp(numeric.MustParse("0.75")) != 0 {
		t.Fatalf("el gasto de tinte no quedó con su costo: %+v", use)
	}
}

func TestDashboardWarnsAboutDyesRunningOut(t *testing.T) {
	client := tests.New(t)
	owner := salonAdmin(client)
	low := client.Create(factories.SalonDye, func(p *models.SalonProduct) {
		p.Stock = numeric.MustParse("30")
	})
	salonDye(client)

	client.ActingAs(&owner).Get("/salon").AssertOK().
		AssertProp("lowStock.0.id", low.ID).
		AssertPropMissing("lowStock.1")
}

func TestWalkInSellsTubesOnTopOfTheServices(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	cut := salonService(client, "Corte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	product := salonDye(client)

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Ana"},
		"source":               {models.SalonSourceWalkIn},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"discount":             {"10.00"},
		"discount_reason":      {"Clienta fija"},
		"sales[0][product_id]": {fmt.Sprint(product.ID)},
		"sales[0][packages]":   {"1"},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"140.00"},
	}).AssertRedirect("/salon/walkins")

	// 80 del corte − 10 de descuento + 70 del tubo.
	done := lastWalkIn(t, client)
	if done.Total.Cmp(numeric.MustParse("140")) != 0 || done.Subtotal.Cmp(numeric.MustParse("150")) != 0 {
		t.Fatalf("el tubo vendido debía sumar a la cuenta: subtotal %s, total %s", done.Subtotal, done.Total)
	}
	// La comisión es del servicio: 40 % de los 70 cobrados por el corte.
	if done.Items[0].CommissionAmount.Cmp(numeric.MustParse("28")) != 0 {
		t.Fatalf("el producto no debía pagar comisión: %s", done.Items[0].CommissionAmount)
	}
	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("60")) != 0 {
		t.Fatalf("un tubo vendido debía restar 60 g: %s", stock)
	}

	report, err := actions.SalonFinanceReport(client.Context(), done.AppointmentDate, done.AppointmentDate)
	if err != nil {
		t.Fatal(err)
	}
	if report.ProductSales.Cmp(numeric.MustParse("70")) != 0 || report.SoldCost.Cmp(numeric.MustParse("45")) != 0 {
		t.Fatalf("el balance debía mostrar la venta del tubo y su costo: %s, %s", report.ProductSales, report.SoldCost)
	}
}

func TestCounterSaleWithoutServiceIsPaidInFull(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	product := salonDye(client)

	sale := url.Values{
		"name":                 {"Señora de paso"},
		"source":               {models.SalonSourceWalkIn},
		"sales[0][product_id]": {fmt.Sprint(product.ID)},
		"sales[0][packages]":   {"2"},
		"sales[0][price]":      {"65.00"},
		"payments[0][method]":  {models.SalonQR},
		"payments[0][amount]":  {"100.00"},
	}
	client.ActingAs(&cashier).From("/salon/walkins").Post("/salon/walkins", sale).AssertInvalid("payments")

	sale.Set("payments[0][amount]", "130.00")
	client.ActingAs(&cashier).Post("/salon/walkins", sale).AssertRedirect("/salon/walkins")

	if count, _ := model.Query[models.SalonAppointment]().Count(client.Context()); count != 0 {
		t.Fatalf("una venta sin servicio no debía crear una cita, hay %d", count)
	}
	if stock := storedProduct(t, client, product.ID).Stock; stock.Sign() != 0 {
		t.Fatalf("dos tubos debían dejar el stock en cero: %s", stock)
	}

	today := models.SalonToday(client.Context())
	report, err := actions.SalonFinanceReport(client.Context(), today, today)
	if err != nil {
		t.Fatal(err)
	}
	if report.NetSales.Cmp(numeric.MustParse("130")) != 0 || report.QRIn.Cmp(numeric.MustParse("130")) != 0 || report.CounterSales != 1 {
		t.Fatalf("la venta de mostrador debía entrar a ventas y a la caja: %+v", report)
	}

	client.ActingAs(&cashier).Get("/salon/walkins").AssertOK().
		AssertProp("totals.qr", "130").
		AssertProp("sales.0.total", "130")

	// En la lista del balance y en la planilla, para que sumen lo mismo que la caja.
	owner := salonAdmin(client)
	query := "?from=" + today + "&to=" + today
	client.ActingAs(&owner).Get("/salon/balance"+query).AssertOK().
		AssertProp("attendances.0.kind", "sale").
		AssertProp("attendances.0.products", "130.00")
	client.ActingAs(&owner).Get("/salon/balance/export" + query).AssertOK().
		AssertSee(";Venta;VTA-000001;Señora de paso;;").
		AssertSee("Total;;0 atenciones y 1 ventas;;;;;;130,00;130,00;0,00;;130,00")

	// No vendible, no se vende.
	client.Create(factories.SalonDye, func(p *models.SalonProduct) { p.Sellable = false })
	hidden, _ := model.Query[models.SalonProduct]().WhereEq("sellable", false).First(client.Context())
	client.ActingAs(&cashier).From("/salon/walkins").Post("/salon/walkins", url.Values{
		"name":                 {"Otra"},
		"source":               {models.SalonSourceWalkIn},
		"sales[0][product_id]": {fmt.Sprint(hidden.ID)},
		"sales[0][packages]":   {"1"},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"70.00"},
	}).AssertInvalid("sales")
}

func TestCorrectionFixesTheDyeUsedAndTheTubesSold(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	product := salonDye(client)
	cut := salonService(client, "Tinte", 60, "80.00", "0")
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Ana Pérez"},
		"source":               {models.SalonSourceWalkIn},
		"items[0][service_id]": {fmt.Sprint(cut.ID)},
		"items[0][stylist_id]": {fmt.Sprint(rosa.ID)},
		"uses[0][product_id]":  {fmt.Sprint(product.ID)},
		"uses[0][quantity]":    {"45"},
		"sales[0][product_id]": {fmt.Sprint(product.ID)},
		"sales[0][packages]":   {"1"},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"150.00"},
	}).AssertRedirect("/salon/walkins")
	appointment := lastWalkIn(t, client)
	show := fmt.Sprintf("/salon/appointments/%d", appointment.ID)
	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("15")) != 0 {
		t.Fatalf("45 g y un tubo de 60 g debían dejar 15 g, quedó %s", stock)
	}

	// Una corrección sin el tinte en el formulario no lo toca.
	body := correctionBody(appointment, cut, rosa, models.SalonQR, "150.00", "Pagó por QR, no en efectivo")
	client.ActingAs(&cashier).From(show).Post(show+"/correction", body).AssertRedirect(show)
	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("15")) != 0 {
		t.Fatalf("corregir el pago no debía mover el stock, quedó %s", stock)
	}

	// Eran 30 g y no se llevó el tubo.
	body = correctionBody(appointment, cut, rosa, models.SalonQR, "80.00", "Anoté un tubo que no se llevó")
	body.Set("stock", "1")
	body.Set("uses[0][product_id]", fmt.Sprint(product.ID))
	body.Set("uses[0][quantity]", "30")
	client.ActingAs(&cashier).From(show).Post(show+"/correction", body).AssertRedirect(show)

	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("90")) != 0 {
		t.Fatalf("con 30 g y sin tubo vendido debían quedar 90 g, quedó %s", stock)
	}
	fresh, err := model.Find[models.SalonAppointment](client.Context(), appointment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Total.Cmp(numeric.MustParse("80")) != 0 {
		t.Fatalf("sin el tubo la atención debía costar 80, quedó %s", fresh.Total)
	}
	last, err := model.Query[models.AuditLog]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(last.Before, `"sold":[{`) || !strings.Contains(last.After, `"sold":[]`) {
		t.Fatalf("la bitácora debía mostrar el tubo quitado: %s → %s", last.Before, last.After)
	}
}

func TestCashierVoidsAWrongCounterSaleToday(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)
	product := salonDye(client)

	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                 {"Señora de paso"},
		"source":               {models.SalonSourceWalkIn},
		"sales[0][product_id]": {fmt.Sprint(product.ID)},
		"sales[0][packages]":   {"1"},
		"payments[0][method]":  {models.SalonCash},
		"payments[0][amount]":  {"70.00"},
	}).AssertRedirect("/salon/walkins")
	sale, err := model.Query[models.SalonSale]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/salon/sales/%d/void", sale.ID)

	client.ActingAs(&cashier).From("/salon/walkins").Post(path, url.Values{"reason": {""}}).AssertInvalid("reason")

	// La de ayer ya está contada: la anula la administradora.
	yesterday := models.SalonDate(date.Now(client.Context()).AddDate(0, 0, -1))
	if err := model.Update(client.Context(), &sale, map[string]any{"sale_date": yesterday}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cashier).Post(path, url.Values{"reason": {"Anoté el tono equivocado"}}).AssertForbidden()
	if err := model.Update(client.Context(), &sale, map[string]any{"sale_date": models.SalonToday(client.Context())}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&cashier).From("/salon/walkins").Post(path, url.Values{"reason": {"Anoté el tono equivocado"}}).
		AssertRedirect("/salon/walkins")

	if stock := storedProduct(t, client, product.ID).Stock; stock.Cmp(numeric.MustParse("120")) != 0 {
		t.Fatalf("el tubo debía volver al estante, quedó %s", stock)
	}
	if count, _ := model.Query[models.SalonSalePayment]().Count(client.Context()); count != 0 {
		t.Fatalf("la plata de la venta debía salir de la caja, quedan %d pagos", count)
	}
	logged, err := model.Query[models.AuditLog]().WhereEq("subject_type", models.AuditSubjectSalonSale).First(client.Context())
	if err != nil || logged.Reason != "Anoté el tono equivocado" {
		t.Fatalf("la anulación debía quedar en la bitácora: %+v, %v", logged, err)
	}
}
