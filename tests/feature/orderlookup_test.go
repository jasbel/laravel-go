package feature_test

import (
	"testing"
	"time"

	"app/actions"
	"app/handlers/orderlookup"
	"app/models"
	"app/tests"
)

type foundOrder struct {
	ID    int64  `json:"id"`
	Token string `json:"token"`
}

type refusal struct {
	Message string `json:"message"`
}

// code is the order's code as the customer reads it on the page.
func code(order placedOrder) string {
	return models.Order{ID: order.Order.ID}.Code()
}

// A customer who bought with no email and lost the tab finds the order again
// with the number they bought with and the code the store gave them.
func TestACustomerFindsTheirOrderByPhone(t *testing.T) {
	client := tests.New(t)
	variant := shirt(client)
	placed := checkout(client, map[string]any{"name": "Rosa Quispe", "phone": "70712345"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	found := client.PostJSON("/api/orders/find", map[string]any{
		"phone": "+591 707 12345",
		"code":  code(placed),
	}).AssertOK().JSON[foundOrder]()

	if found.ID != placed.Order.ID || found.Token == "" {
		t.Fatalf("got %+v, want the order %d with a token", found, placed.Order.ID)
	}

	client.WithHeader("X-Order-Token", found.Token).GetJSON(orderPath(placed, "")).AssertOK()

	// The store only ever kept the hash of the old token, so finding the order
	// means handing out a new key and retiring the one that was out there.
	client.WithHeader("X-Order-Token", placed.Token).GetJSON(orderPath(placed, "")).AssertForbidden()
}

func TestFindingAnOrderTellsNothingAboutStrangers(t *testing.T) {
	client := tests.New(t)
	variant := shirt(client)
	placed := checkout(client, map[string]any{"name": "Rosa Quispe", "phone": "70712345"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	wrongPhone := client.PostJSON("/api/orders/find", map[string]any{
		"phone": "70799999",
		"code":  code(placed),
	}).AssertNotFound().JSON[refusal]()

	unknownCode := client.PostJSON("/api/orders/find", map[string]any{
		"phone": "70712345",
		"code":  "PED-009999",
	}).AssertNotFound().JSON[refusal]()

	if wrongPhone.Message != unknownCode.Message {
		t.Errorf("the two failures answer differently (%q and %q), which tells whose number is whose", wrongPhone.Message, unknownCode.Message)
	}

	// The order that was not found keeps the token it was born with.
	client.WithHeader("X-Order-Token", placed.Token).GetJSON(orderPath(placed, "")).AssertOK()
}

func TestOldOrdersAreNotFound(t *testing.T) {
	client := tests.New(t)
	variant := shirt(client)
	placed := checkout(client, map[string]any{"name": "Rosa Quispe", "phone": "70712345"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	client.Travel(orderlookup.Window + time.Hour)

	client.PostJSON("/api/orders/find", map[string]any{
		"phone": "70712345",
		"code":  code(placed),
	}).AssertNotFound()
}

func TestFindingAnOrderNeedsBothFields(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/orders/find", map[string]any{"code": "PED-000001"}).
		AssertUnprocessable().AssertInvalid("phone")

	client.PostJSON("/api/orders/find", map[string]any{"phone": "70712345"}).
		AssertUnprocessable().AssertInvalid("code")
}
