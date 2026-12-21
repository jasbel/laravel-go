package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func cashRegister(t *testing.T, client *laraveltest.Client, section models.StoreSection) models.CashRegister {
	t.Helper()

	register, err := model.Query[models.CashRegister]().WhereEq("section", section).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return register
}

func turnOn(t *testing.T, client *laraveltest.Client, register *models.CashRegister) {
	t.Helper()

	register.Enabled = true
	if err := model.Save(client.Context(), register); err != nil {
		t.Fatal(err)
	}
}

func TestCashRegistersStartOnlyWithTheSalonOn(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)

	registers, err := model.Query[models.CashRegister]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(registers) != 5 {
		t.Fatalf("debía haber una caja por sección, hay %d", len(registers))
	}
	for _, register := range registers {
		if register.Enabled != register.IsSalon() {
			t.Fatalf("solo la caja del salón nace prendida: %+v", register)
		}
	}

	client.ActingAs(&owner).Get("/cashregisters").AssertOK().AssertInertia("Cash/Registers/Index")

	// Una caja apagada no existe para el panel.
	apparel := cashRegister(t, client, models.SectionApparel)
	client.ActingAs(&owner).Get(fmt.Sprintf("/cash/%d", apparel.ID)).AssertNotFound()
}

func TestOnlyTheOwnerTogglesCashModules(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)
	stylistBoss := salonAdmin(client)
	salon := cashRegister(t, client, models.SectionSalon)

	client.ActingAs(&stylistBoss).Get("/cashregisters").AssertForbidden()
	client.ActingAs(&stylistBoss).Patch(fmt.Sprintf("/cashregisters/%d", salon.ID), url.Values{
		"name": {"Salón"}, "enabled": {"0"},
	}).AssertForbidden()

	// Con la caja del salón apagada, su balance desaparece.
	client.ActingAs(&stylistBoss).Get("/salon/balance").AssertOK()
	client.ActingAs(&owner).Patch(fmt.Sprintf("/cashregisters/%d", salon.ID), url.Values{
		"name": {"Otro nombre"}, "enabled": {"0"},
	}).AssertRedirect("/cashregisters")

	saved, err := model.Find[models.CashRegister](client.Context(), salon.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Enabled || saved.Name != salon.Name {
		t.Fatalf("la caja de una sección solo se apaga, no se renombra: %+v", saved)
	}
	client.ActingAs(&stylistBoss).Get("/salon/balance").AssertNotFound()
	client.ActingAs(&stylistBoss).Get("/salon").AssertOK()
}

func TestOwnerCreatesABusinessThatOnlyKeepsCash(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)
	perfumer := client.Create(factories.User.State(factories.PerfumeAdmin))

	client.ActingAs(&owner).Post("/cashregisters", url.Values{"name": {"Kiosko"}}).AssertRedirect("/cashregisters")

	kiosk, err := model.Query[models.CashRegister]().WhereEq("name", "Kiosko").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !kiosk.Enabled || !kiosk.IsCustom() {
		t.Fatalf("el negocio nuevo debía nacer con su caja prendida: %+v", kiosk)
	}

	path := fmt.Sprintf("/cash/%d", kiosk.ID)
	client.ActingAs(&owner).Get(path).AssertOK().AssertInertia("Cash/Show")
	// Un negocio creado a mano es del administrador general.
	client.ActingAs(&perfumer).Get(path).AssertForbidden()

	today := models.SalonToday(client.Context())
	client.ActingAs(&owner).Post(path+"/movements", url.Values{
		"direction": {"in"}, "category": {"venta"}, "description": {"Ventas del día"}, "amount": {"300"}, "method": {"cash"},
	}).AssertRedirect(path + "?from=" + today + "&to=" + today)
	client.ActingAs(&owner).Post(path+"/movements", url.Values{
		"direction": {"out"}, "category": {"mercaderia"}, "description": {"Gaseosas"}, "amount": {"120"}, "method": {"cash"},
	}).AssertRedirect(path + "?from=" + today + "&to=" + today)
	// Una categoría de egreso no sirve para un ingreso.
	client.ActingAs(&owner).From(path).Post(path+"/movements", url.Values{
		"direction": {"in"}, "category": {"mercaderia"}, "description": {"x"}, "amount": {"1"}, "method": {"cash"},
	}).AssertRedirectBack().AssertInvalid("category")

	// Fondo 50 + 300 − 120: el cajón debía tener 230 y se contaron 225.
	client.ActingAs(&owner).Post(path+"/closures", url.Values{
		"closure_date": {today}, "opening_cash": {"50"}, "counted_cash": {"225"},
	}).AssertRedirect(path + "?from=" + today + "&to=" + today)

	closure, err := model.Query[models.CashClosure]().WhereEq("cash_register_id", kiosk.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if closure.ExpectedCash.Cmp(numeric.MustParse("230")) != 0 || closure.CashDifference.Cmp(numeric.MustParse("-5")) != 0 {
		t.Fatalf("el arqueo quedó mal: %+v", closure)
	}

	// Con el día cerrado, lo anotado ya no se borra, y la caja con historia
	// tampoco: solo se apaga.
	movement, err := model.Query[models.CashMovement]().WhereEq("cash_register_id", kiosk.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&owner).From(path).Delete(fmt.Sprintf("%s/movements/%d", path, movement.ID)).AssertRedirectBack()
	client.ActingAs(&owner).From("/cashregisters").Delete(fmt.Sprintf("/cashregisters/%d", kiosk.ID)).AssertRedirectBack()
	if exists, _ := model.Query[models.CashMovement]().WhereEq("id", movement.ID).Exists(client.Context()); !exists {
		t.Fatal("se borró un movimiento de un día cerrado")
	}

	// Un movimiento de otra caja no se abre por la dirección de esta.
	apparel := cashRegister(t, client, models.SectionApparel)
	turnOn(t, client, &apparel)
	client.ActingAs(&owner).Delete(fmt.Sprintf("/cash/%d/movements/%d", apparel.ID, movement.ID)).AssertNotFound()
}

func TestSectionCashSplitsMixedOrderPayments(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)

	// Un pedido de la tienda con 150 de ropa y 50 de juguetes.
	shirt := client.Create(factories.Product)
	toy := client.Create(factories.Toy)
	order := client.Create(factories.Order, func(o *models.Order) {
		o.Section = models.SectionApparel
		o.Status = models.OrderPending
		o.Total = numeric.MustParse("200.00")
	})
	client.Create(factories.OrderItem.For("order", order), func(item *models.OrderItem) {
		item.ProductID = &shirt.ID
		item.UnitPrice = numeric.MustParse("150.00")
		item.Subtotal = numeric.MustParse("150.00")
	})
	client.Create(factories.OrderItem.For("order", order), func(item *models.OrderItem) {
		item.ProductID = &toy.ID
		item.UnitPrice = numeric.MustParse("50.00")
		item.Subtotal = numeric.MustParse("50.00")
	})

	// 100 cobrados en mano (efectivo) y un QR de 40 que entró al banco.
	if _, err := actions.RecordPayment(client.Context(), &order, numeric.MustParse("100"), nil, nil, &owner); err != nil {
		t.Fatal(err)
	}
	now := client.Now()
	client.Create(factories.Payment.For("order", order), func(p *models.Payment) {
		p.Amount = numeric.MustParse("40.00")
		p.Status = models.PaymentPaid
		p.Kind = models.PaymentQR
		p.PaidAt = &now
	})

	today := models.SalonToday(client.Context())
	apparel := cashRegister(t, client, models.SectionApparel)
	toys := cashRegister(t, client, models.SectionToys)
	perfumes := cashRegister(t, client, models.SectionPerfumes)

	clothes, err := actions.CashRegisterReport(client.Context(), apparel, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if clothes.CashIn.Cmp(numeric.MustParse("75")) != 0 || clothes.BankIn.Cmp(numeric.MustParse("30")) != 0 || clothes.OrderPaymentCount != 2 {
		t.Fatalf("la ropa debía quedarse con tres cuartos de cada abono: %+v", clothes)
	}

	toyCash, err := actions.CashRegisterReport(client.Context(), toys, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if toyCash.CashIn.Cmp(numeric.MustParse("25")) != 0 || toyCash.BankIn.Cmp(numeric.MustParse("10")) != 0 {
		t.Fatalf("los juguetes debían quedarse con un cuarto de cada abono: %+v", toyCash)
	}

	none, err := actions.CashRegisterReport(client.Context(), perfumes, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if !none.OrderPayments.IsZero() {
		t.Fatalf("un pedido de la tienda no entra a la caja de perfumes: %+v", none)
	}

	// Con la caja prendida, la página la arma igual.
	turnOn(t, client, &toys)
	client.ActingAs(&owner).Get(fmt.Sprintf("/cash/%d", toys.ID)).AssertOK().AssertInertia("Cash/Show")
	client.ActingAs(&owner).Get("/cash").AssertOK().AssertInertia("Cash/Index")
}
