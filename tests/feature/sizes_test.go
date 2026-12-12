package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

// joinSizeZero corre la migración que junta la talla «Añero» con la «0», como
// le pasa a una base que ya tenía productos cargados con las dos.
func joinSizeZero(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	for _, migration := range migrations.All {
		if migration.Name == "2026_12_12_110000_merge_anero_into_size_zero" {
			if err := migration.Run(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// stocksOf is how many units a product holds of each size.
func stocksOf(t *testing.T, client *laraveltest.Client, product models.Product) map[string]int64 {
	t.Helper()

	variants, err := model.Related[models.ProductVariant](&product, "variants").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stocks := map[string]int64{}
	for _, variant := range variants {
		stocks[variant.Size] = variant.Stock
	}

	return stocks
}

func assertStocks(t *testing.T, client *laraveltest.Client, product models.Product, want map[string]int64) {
	t.Helper()

	stocks := stocksOf(t, client, product)
	if len(stocks) != len(want) {
		t.Fatalf("the product keeps the sizes %v, want only %v", stocks, want)
	}
	for size, stock := range want {
		if stocks[size] != stock {
			t.Errorf("got %d units of size %s, want %d (all the sizes: %v)", stocks[size], size, stock, stocks)
		}
	}
}

// La talla «Añero» era la 0 con otro nombre: lo que había en una pasa a la
// otra y el producto se queda con una sola.
func TestAneroJoinsSizeZeroInEveryProduct(t *testing.T) {
	client := tests.New(t)
	shirts, _ := product(client, client.Create(factories.Category), "90.00", 6, "Añero", "0", "2")

	joinSizeZero(t, client)

	assertStocks(t, client, shirts, map[string]int64{"0": 12, "2": 6})
}

// Un producto que solo tenía «Añero» lo conserva, con el nombre de hoy.
func TestAProductWithOnlyAneroKeepsItsStockAsSizeZero(t *testing.T) {
	client := tests.New(t)
	shirts, _ := product(client, client.Create(factories.Category), "90.00", 7, "Añero")

	joinSizeZero(t, client)

	assertStocks(t, client, shirts, map[string]int64{"0": 7})
}

// Un pedido que aún espera pago devuelve a la talla 0 lo que sacó de la talla
// «Añero»: al borrar esa talla, esas prendas se perdían.
func TestCancellingAnOrderOfAneroGivesItsStockToSizeZero(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	shirts, variants := product(client, client.Create(factories.Category), "90.00", 6, "Añero", "0")
	placed := placeOrder(client, actions.Line{VariantID: size(variants, "Añero").ID, Quantity: 4})

	joinSizeZero(t, client)

	order := storedOrder(t, client, placed.Order.ID)
	items, err := model.Related[models.OrderItem](&order, "items").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Size != "0" || items[0].VariantID == nil || *items[0].VariantID != size(variants, "0").ID {
		t.Errorf("the pending order's line should now name size 0, got %+v", items)
	}

	client.ActingAs(&staff).Post(fmt.Sprintf("/orders/%d/cancel", placed.Order.ID), nil).AssertRedirectContains("/orders")

	assertStocks(t, client, shirts, map[string]int64{"0": 12})
}

// Lo que ya se pagó conserva en su historial la talla tal como se vendió.
func TestAPaidOrderKeepsAneroInItsHistory(t *testing.T) {
	client := tests.New(t)
	shirts, variants := product(client, client.Create(factories.Category), "90.00", 6, "Añero", "0")
	placed := placeOrder(client, actions.Line{VariantID: size(variants, "Añero").ID, Quantity: 1})
	order := storedOrder(t, client, placed.Order.ID)
	if err := model.Update(client.Context(), &order, db.Values{"status": models.OrderPaid}); err != nil {
		t.Fatal(err)
	}

	joinSizeZero(t, client)

	items, err := model.Related[models.OrderItem](&order, "items").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Size != "Añero" || items[0].VariantID != nil {
		t.Errorf("a paid order should keep how it was sold, got %+v", items)
	}

	assertStocks(t, client, shirts, map[string]int64{"0": 11})
}
