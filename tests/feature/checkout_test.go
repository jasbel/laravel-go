package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestACustomerPlacesAnOrder(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "S", "M")

	placed := placeOrder(client,
		actions.Line{VariantID: size(variants, "S").ID, Quantity: 2},
		actions.Line{VariantID: size(variants, "M").ID, Quantity: 1},
	)

	order := storedOrder(t, client, placed.Order.ID)
	if order.Status != models.OrderPending || models.Bolivianos(order.Total).String() != "300.00" {
		t.Errorf("got order %s for %s, want pending for 300.00", order.Status, order.Total)
	}
	if order.CustomerEmail != "ana@example.com" {
		t.Errorf("got email %q, want it lowercased", order.CustomerEmail)
	}

	items, err := model.Related[models.OrderItem](&order, "items").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].Size != "S" || items[0].Quantity != 2 || models.Bolivianos(items[0].UnitPrice).String() != "100.00" {
		t.Errorf("unexpected items %+v", items)
	}

	small, err := model.Find[models.ProductVariant](client.Context(), size(variants, "S").ID)
	if err != nil {
		t.Fatal(err)
	}
	if small.Stock != 3 {
		t.Errorf("got stock %d, want 3 after reserving 2", small.Stock)
	}

	view := viewOrder(client, placed)
	if view.Status != "pending" || view.Total != "300.00" || !view.CanRequestQR || view.Payment != nil {
		t.Errorf("unexpected order page %+v", view)
	}
}

func TestAnOrderNeedsItsItems(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "email": "ana@example.com"},
		"items":    []any{},
	}).AssertUnprocessable().AssertInvalid("items")

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "email": "no-es-un-correo"},
		"items":    []any{map[string]any{"variant_id": 1, "quantity": 1}},
	}).AssertUnprocessable().AssertInvalid("customer.email")
}

func TestStockLimitsAnOrder(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	shirt, variants := product(client, category, "100.00", 1, "M")

	res := client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "email": "ana@example.com"},
		"items":    []any{map[string]any{"variant_id": variants[0].ID, "quantity": 2}},
	}).AssertUnprocessable()

	res.AssertInvalid("items.0.quantity")
	res.AssertJSON(map[string]any{"errors": map[string]any{
		"items.0.quantity": []any{fmt.Sprintf("Solo quedan 1 unidades de %s talla M.", shirt.Name)},
	}})

	client.AssertDatabaseCount("orders", 0)
	client.AssertDatabaseHas("product_variants", map[string]any{"id": variants[0].ID, "stock": 1})
}

func TestLinesOfTheSameSizeAreMerged(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	product, variants := product(client, category, "100.00", 5, "M")

	placed := placeOrder(client,
		actions.Line{VariantID: variants[0].ID, Quantity: 1},
		actions.Line{VariantID: variants[0].ID, Quantity: 2},
	)

	order := storedOrder(t, client, placed.Order.ID)
	items, err := model.Related[models.OrderItem](&order, "items").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Quantity != 3 || !items[0].Subtotal.Equal(numeric.MustParse("300.00")) || items[0].ProductName != product.Name {
		t.Errorf("unexpected items %+v", items)
	}
}

func TestAnOrderIsOnlyVisibleWithItsToken(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "M")
	placed := placeOrder(client, actions.Line{VariantID: variants[0].ID, Quantity: 1})

	client.GetJSON(orderPath(placed, "")).AssertForbidden()
	client.WithHeader("X-Order-Token", "otro").GetJSON(orderPath(placed, "")).AssertForbidden()
	client.WithHeader("X-Order-Token", placed.Token).GetJSON(orderPath(placed, "")).AssertOK()
	client.GetJSON(orderPath(placed, "") + "?token=" + placed.Token).AssertOK()
	client.WithHeader("X-Order-Token", placed.Token).PostJSON("/api/orders/"+placed.Token+"/qr", nil).AssertNotFound()
}

func TestPricesComeFromTheStoreNotTheCustomer(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "M")

	// A customer may send prices of their own; the order still costs what the store says.
	placed := client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "email": "ana@example.com"},
		"items":    []any{map[string]any{"variant_id": variants[0].ID, "quantity": 1, "unit_price": "1.00", "price": "0"}},
	}).AssertCreated().JSON[placedOrder]()

	if total := storedOrder(t, client, placed.Order.ID).Total; !total.Equal(numeric.MustParse("100.00")) {
		t.Errorf("got total %s, want 100.00", total)
	}
}
