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
