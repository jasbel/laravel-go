package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/tests"
)

type ordersView struct {
	Orders []struct {
		ID       int64  `json:"id"`
		Code     string `json:"code"`
		Status   string `json:"status"`
		Total    string `json:"total"`
		Units    int64  `json:"units"`
		PlacedAt string `json:"placed_at"`
	} `json:"orders"`
}

func myOrders(client *laraveltest.Client, session sessionView) ordersView {
	return asAccount(client, session).GetJSON("/api/account/orders").AssertOK().JSON[ordersView]()
}

func TestBuyingSignedInLeavesTheOrderInTheAccount(t *testing.T) {
	client := tests.New(t)
	session := register(client, "ana@example.com")
	variant := shirt(client)

	order := placeOrder(asAccount(client, session), actions.Line{VariantID: variant.ID, Quantity: 2})

	stored := storedOrder(t, client, order.Order.ID)
	if stored.UserID == nil {
		t.Fatal("el pedido no quedó en ninguna cuenta")
	}
	// El carnet y la ciudad viajan con el pedido, para la factura que vendrá.
	if stored.CustomerCI == nil || *stored.CustomerCI != "7654321" || stored.CustomerCity == nil {
		t.Errorf("el pedido copió el carnet %v y la ciudad %v", stored.CustomerCI, stored.CustomerCity)
	}

	mine := myOrders(client, session)
	if len(mine.Orders) != 1 || mine.Orders[0].ID != order.Order.ID || mine.Orders[0].Units != 2 {
		t.Errorf("la cuenta lista %+v", mine.Orders)
	}
}

// Comprar sin cuenta sigue funcionando, y ese pedido no es de nadie todavía.
func TestBuyingAsAGuestLeavesTheOrderWithoutAnAccount(t *testing.T) {
	client := tests.New(t)
	variant := shirt(client)

	order := placeOrder(client, actions.Line{VariantID: variant.ID, Quantity: 1})

	if stored := storedOrder(t, client, order.Order.ID); stored.UserID != nil {
		t.Errorf("un pedido de invitado quedó en la cuenta %d", *stored.UserID)
	}
}

func TestTheAccountListsOnlyItsOwnOrders(t *testing.T) {
	client := tests.New(t)
	mine := register(client, "ana@example.com")
	theirs := client.PostJSON("/api/account", registration("otra@example.com", func(form map[string]any) {
		form["ci"] = "1234567"
	})).AssertCreated().JSON[sessionView]()
	variant := shirt(client)

	placeOrder(asAccount(client, mine), actions.Line{VariantID: variant.ID, Quantity: 1})
	placeOrder(asAccount(client, theirs), actions.Line{VariantID: variant.ID, Quantity: 1})

	if listed := myOrders(client, mine).Orders; len(listed) != 1 {
		t.Errorf("la cuenta lista %d pedidos, se esperaba 1", len(listed))
	}
}

// La cuenta vale tanto como el enlace secreto, así que «Mis pedidos» abre un
// pedido sin arrastrar el token, pero solo los propios.
func TestAnAccountOpensItsOrderWithoutTheSecretToken(t *testing.T) {
	client := tests.New(t)
	mine := register(client, "ana@example.com")
	theirs := client.PostJSON("/api/account", registration("otra@example.com", func(form map[string]any) {
		form["ci"] = "1234567"
	})).AssertCreated().JSON[sessionView]()
	variant := shirt(client)

	order := placeOrder(asAccount(client, mine), actions.Line{VariantID: variant.ID, Quantity: 1})
	path := orderPath(order, "")

	client.GetJSON(path).AssertForbidden()
	asAccount(client, theirs).GetJSON(path).AssertForbidden()
	asAccount(client, mine).GetJSON(path).AssertOK().AssertJSONPath("id", order.Order.ID)
}
