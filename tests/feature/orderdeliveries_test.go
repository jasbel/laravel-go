package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// La entrega es en persona, en el viaje, así que un pedido pagado todavía no
// está terminado: sigue en la lista de los que faltan llevar hasta que la
// tienda lo marca.
func TestTheStoreMarksAnOrderDelivered(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := admin(client)
	order := paidShirt(t, client)

	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/delivery", order.ID), nil).
		AssertRedirectToRoute("orders.show", "order", order.ID)

	if stored := storedOrder(t, client, order.ID); stored.DeliveredAt == nil {
		t.Error("el pedido no quedó entregado")
	}

	// Una entrega marcada por error vuelve atrás, porque en el viaje se marcan
	// varias seguidas y equivocarse de pedido es fácil.
	client.ActingAs(&user).Delete(fmt.Sprintf("/orders/%d/delivery", order.ID)).
		AssertRedirectToRoute("orders.show", "order", order.ID)

	if stored := storedOrder(t, client, order.ID); stored.DeliveredAt != nil {
		t.Errorf("la entrega no se deshizo: %v", stored.DeliveredAt)
	}
}

// Los clientes de la tienda pagan por partes: se llevan la ropa con un abono y
// pagan el saldo después, así que un pedido con deuda se entrega igual.
func TestAnOrderWithABalanceIsDelivered(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := admin(client)
	order := orderedShirt(t, client)
	recordInstallment(t, client, user, order.Order.ID, "50.00")

	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/delivery", order.Order.ID), nil).
		AssertRedirectToRoute("orders.show", "order", order.Order.ID)

	stored := storedOrder(t, client, order.Order.ID)
	if stored.DeliveredAt == nil {
		t.Error("un pedido con saldo no se pudo entregar")
	}
	if stored.Status != models.OrderPending || !stored.HasDebt() {
		t.Errorf("la deuda se perdió al entregar: %s, saldo Bs %s", stored.Status, stored.Balance())
	}
}

// Lo cancelado no se entrega: su stock volvió a la tienda.
func TestACancelledOrderIsNotDelivered(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	order := placeOrder(client, actions.Line{VariantID: shirt(client).ID, Quantity: 1})

	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/cancel", order.Order.ID), nil).AssertRedirectContains("/orders")
	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/delivery", order.Order.ID), nil).AssertConflict()

	if stored := storedOrder(t, client, order.Order.ID); stored.DeliveredAt != nil {
		t.Error("un pedido cancelado quedó entregado")
	}
}

func TestOnlyAdministratorsMarkDeliveries(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := paidShirt(t, client)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Post(fmt.Sprintf("/orders/%d/delivery", order.ID), nil).AssertForbidden()

	if stored := storedOrder(t, client, order.ID); stored.DeliveredAt != nil {
		t.Error("un cliente marcó su propio pedido como entregado")
	}
}

// La lista del viaje: lo que está pagado y todavía no llegó a su dueño.
func TestTheBackofficeListsWhatIsLeftToDeliver(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := admin(client)
	delivered := paidShirt(t, client)
	pending := paidShirt(t, client)

	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/delivery", delivered.ID), nil).AssertOK()

	client.ActingAs(&user).Get("/orders?delivery=pending").AssertOK().
		AssertInertia("Orders/Index").
		AssertProp("orders.0.id", pending.ID).
		AssertPropMissing("orders.1")

	client.ActingAs(&user).Get("/orders?delivery=done").AssertOK().
		AssertProp("orders.0.id", delivered.ID).
		AssertPropMissing("orders.1")
}

// paidShirt deja un pedido de una camisa pagado, que es desde donde empieza
// todo lo que tiene que ver con la entrega.
func paidShirt(t *testing.T, client *laraveltest.Client) models.Order {
	t.Helper()

	placed := orderedShirt(t, client)
	voucher := uploadVoucher(client, placed, "Transferencia BNB 123456")
	reviewer := admin(client)

	client.ActingAs(&reviewer).Post(fmt.Sprintf("/payments/%d/verification", voucher.ID), nil).AssertOK()

	order := storedOrder(t, client, placed.Order.ID)
	if order.Status != models.OrderPaid {
		t.Fatalf("el pedido quedó %s y no pagado", order.Status)
	}

	return order
}
