package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

// El registro de deudas: un cliente por fila, con todo lo que le falta pagar de
// todos sus pedidos juntos.
func TestTheDebtRegisterAddsUpWhatEachCustomerOwes(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	variant := shirt(client)

	first := placeOrder(client, actions.Line{VariantID: variant.ID, Quantity: 2})
	second := placeOrder(client, actions.Line{VariantID: variant.ID, Quantity: 1})
	recordInstallment(t, client, user, first.Order.ID, "50.00")
	recordInstallment(t, client, user, second.Order.ID, "100.00")

	// Un pedido de otro cliente, para que las deudas no se mezclen.
	otro := checkout(client, map[string]any{"name": "Juan Mamani", "phone": "71234567"}, actions.Line{VariantID: variant.ID, Quantity: 1})
	recordInstallment(t, client, user, otro.Order.ID, "20.00")

	client.ActingAs(&user).Get("/debts").AssertOK().
		AssertInertia("Debts/Index").
		// Ana debe Bs 150 del primer pedido y nada del segundo, que quedó pagado.
		AssertProp("debts.0.phone", "70712345").
		AssertProp("debts.0.orders", 1).
		AssertProp("debts.1.phone", "71234567").
		AssertPropMissing("debts.2")

	debts, err := actions.Debts(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(debts) != 2 {
		t.Fatalf("el registro tiene %d clientes", len(debts))
	}
	if !is(debts[0].Balance, "150") || debts[0].Name != "Ana Pérez" || debts[0].LastPaymentAt == nil {
		t.Errorf("la deuda de Ana es %+v", debts[0])
	}
	if !is(debts[1].Balance, "80") {
		t.Errorf("la deuda de Juan es Bs %s", debts[1].Balance)
	}
}

// Las deudas que los clientes ya traían de antes del sistema se cargan a mano:
// sin prendas, ya entregadas, y se abonan como cualquier otra.
func TestTheStoreLoadsADebtFromBeforeTheSystem(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORDER_ABANDON_MINUTES": "30"}))
	user := admin(client)

	client.ActingAs(&user).Post("/debts", url.Values{
		"name":   {"Rosa Quispe"},
		"phone":  {"70700700"},
		"city":   {"Potosí"},
		"amount": {"500.00"},
		"note":   {"Dos docenas de camisas de octubre"},
	}).AssertRedirectToRoute("debts.index")

	order, err := model.Query[models.Order]().WhereEq("customer_phone", "70700700").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !order.IsCarryover() || !order.IsDelivered() || !is(order.Total, "500") || !order.HasDebt() {
		t.Fatalf("la deuda cargada es %+v", order)
	}

	// Una deuda cargada a mano no reserva stock, así que el barrido no la toca.
	client.Travel(31 * time.Minute)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}
	if stored := storedOrder(t, client, order.ID); stored.Status != models.OrderPending {
		t.Errorf("el barrido dejó la deuda %s", stored.Status)
	}

	recordInstallment(t, client, user, order.ID, "200.00")
	if stored := storedOrder(t, client, order.ID); !is(stored.Balance(), "300") {
		t.Errorf("el saldo de la deuda es Bs %s", stored.Balance())
	}

	debts, err := actions.Debts(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(debts) != 1 || !is(debts[0].Balance, "300") || debts[0].Name != "Rosa Quispe" {
		t.Errorf("el registro de deudas es %+v", debts)
	}

	recordInstallment(t, client, user, order.ID, "300.00")
	if stored := storedOrder(t, client, order.ID); stored.Status != models.OrderPaid {
		t.Errorf("la deuda cobrada quedó %s", stored.Status)
	}
}

// Una deuda vacía o sin teléfono no se carga: lo que se cobra tiene que ser un
// monto y alguien a quien escribirle.
func TestADebtNeedsAnAmountAndAPhone(t *testing.T) {
	client := tests.New(t)
	user := admin(client)

	client.ActingAs(&user).Post("/debts", url.Values{"name": {"Rosa"}, "phone": {"123"}, "amount": {"100"}}).
		AssertInvalid("phone")
	client.ActingAs(&user).Post("/debts", url.Values{"name": {"Rosa"}, "phone": {"70700700"}, "amount": {"0"}}).
		AssertInvalid("amount")
}

func TestOnlyAdministratorsSeeTheDebtRegister(t *testing.T) {
	client := tests.New(t)

	client.Get("/debts").AssertRedirect("/login")
	client.Post("/debts", url.Values{"name": {"Rosa"}, "phone": {"70700700"}, "amount": {"100"}}).AssertRedirect("/login")
}
