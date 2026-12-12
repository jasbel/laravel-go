package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/mails"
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
		"customer": map[string]any{"name": "Ana", "phone": "70712345", "city": models.Cities[0], "email": "ana@example.com"},
		"items":    []any{},
	}).AssertUnprocessable().AssertInvalid("items")

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "phone": "70712345", "city": models.Cities[0], "email": "no-es-un-correo"},
		"items":    []any{map[string]any{"variant_id": 1, "quantity": 1}},
	}).AssertUnprocessable().AssertInvalid("customer.email")
}

func TestAnOrderNeedsAPhone(t *testing.T) {
	client := tests.New(t)
	variant := shirt(client)
	items := []any{map[string]any{"variant_id": variant.ID, "quantity": 1}}

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "email": "ana@example.com"},
		"items":    items,
	}).AssertUnprocessable().AssertInvalid("customer.phone")

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "phone": "7071234"},
		"items":    items,
	}).AssertUnprocessable().AssertInvalid("customer.phone")
}

// Most customers of the store have no email: they follow the order from their
// phone, so the checkout must take them and must not try to write to nobody.
func TestACustomerBuysWithoutAnEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	variant := shirt(client)

	placed := checkout(client, map[string]any{"name": "Rosa Quispe", "phone": "+591 707-12345"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	order := storedOrder(t, client, placed.Order.ID)
	if order.CustomerEmail != "" {
		t.Errorf("got email %q, want none", order.CustomerEmail)
	}
	if order.CustomerPhone == nil || *order.CustomerPhone != "70712345" {
		t.Errorf("got phone %v, want it stored as its eight digits", order.CustomerPhone)
	}

	emails.AssertQueuedTimes[mails.OrderPlaced](0)
}

// Un pedido que nadie paga no genera ningún otro aviso: el de venta sale solo
// cuando el pago se confirma. Sin este correo el stock se queda reservado hasta
// que caduca y nadie se enteró de que hubo que escribirle al cliente.
func TestANewOrderTellsTheStore(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": "tienda@example.com"}))
	emails := mailtest.New(client)
	variant := shirt(client)

	placed := checkout(client, map[string]any{"name": "Rosa Quispe", "phone": "70712345", "city": "Potosí"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	var received mails.OrderReceived
	emails.AssertQueued(func(m mails.OrderReceived, email mail.QueuedEmail) bool {
		received = m

		return m.Order.ID == placed.Order.ID && email.HasTo("tienda@example.com")
	})

	// mailtest atrapa el correo antes de armarlo, así que la plantilla se
	// renderiza aquí a mano: un error en ella solo saldría en producción.
	rendered, err := mail.Render(client.Context(), received)
	if err != nil {
		t.Fatal(err)
	}
	// El aviso sirve para perseguir el pago, así que lleva el chat del cliente
	// y la ciudad en la que espera su pedido.
	for _, want := range []string{"https://wa.me/59170712345", "Potosí", received.Order.Code()} {
		if !strings.Contains(rendered.HTML, want) {
			t.Errorf("el aviso de pedido nuevo no menciona %q", want)
		}
	}
}

// Sin ADMIN_EMAIL no hay a dónde avisar, y eso no debe romper el pedido.
func TestANewOrderWithoutAnAdminEmailSendsNothing(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	variant := shirt(client)

	placeOrder(client, actions.Line{VariantID: variant.ID, Quantity: 1})

	emails.AssertQueuedTimes[mails.OrderReceived](0)
}

// La ciudad decide en qué viaje se entrega el pedido, así que la pide a todos:
// sin ella nadie sabe a dónde llevar las prendas.
func TestAnOrderNeedsADeliveryCity(t *testing.T) {
	client := tests.New(t)
	variant := shirt(client)
	items := []any{map[string]any{"variant_id": variant.ID, "quantity": 1}}

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "phone": "70712345"},
		"items":    items,
	}).AssertUnprocessable().AssertInvalid("customer.city")

	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "phone": "70712345", "city": "Macondo"},
		"items":    items,
	}).AssertUnprocessable().AssertInvalid("customer.city")

	placed := checkout(client, map[string]any{"name": "Rosa Quispe", "phone": "70712345", "city": "Potosí"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	order := storedOrder(t, client, placed.Order.ID)
	if order.CustomerCity == nil || *order.CustomerCity != "Potosí" {
		t.Errorf("got city %v, want Potosí", order.CustomerCity)
	}
}

// El pedido se entrega donde dice el formulario, no donde vive la cuenta: el
// cliente puede estar de viaje y recibirlo en otra ciudad.
func TestTheFormCityWinsOverTheAccountCity(t *testing.T) {
	client := tests.New(t)
	// La cuenta vive en models.Cities[0], «La Paz», y este pedido se recibe en otra.
	register(client, "ana@example.com")
	variant := shirt(client)

	placed := checkout(client, map[string]any{"name": "Ana", "phone": "70712345", "city": "Potosí"},
		actions.Line{VariantID: variant.ID, Quantity: 1})

	order := storedOrder(t, client, placed.Order.ID)
	if order.UserID == nil {
		t.Fatal("el pedido no quedó en la cuenta")
	}
	if order.CustomerCity == nil || *order.CustomerCity != "Potosí" {
		t.Errorf("got city %v, want the one the form sent", order.CustomerCity)
	}
}

func TestABuyerWithAnEmailStillGetsTheirOrder(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	variant := shirt(client)

	placeOrder(client, actions.Line{VariantID: variant.ID, Quantity: 1})

	emails.AssertQueued(func(m mails.OrderPlaced, email mail.QueuedEmail) bool {
		return m.Token != "" && email.HasTo("ana@example.com")
	})
}

func TestStockLimitsAnOrder(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	shirt, variants := product(client, category, "100.00", 1, "M")

	res := client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": models.Cities[0], "email": "ana@example.com"},
		"items":              []any{map[string]any{"variant_id": variants[0].ID, "quantity": 2}},
		"delivery_option_id": deliveryOptionFor(client, models.Cities[0]).ID,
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
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": models.Cities[0], "email": "ana@example.com"},
		"items":              []any{map[string]any{"variant_id": variants[0].ID, "quantity": 1, "unit_price": "1.00", "price": "0"}},
		"delivery_option_id": deliveryOptionFor(client, models.Cities[0]).ID,
	}).AssertCreated().JSON[placedOrder]()

	if total := storedOrder(t, client, placed.Order.ID).Total; !total.Equal(numeric.MustParse("100.00")) {
		t.Errorf("got total %s, want 100.00", total)
	}
}

func TestAnOrderCanCarryAnOptionalDeliveryNote(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": "tienda@example.com"}))
	emails := mailtest.New(client)
	variant := shirt(client)
	potosiOption := deliveryOptionFor(client, "Potosí")

	client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": models.Cities[0]},
		"items":              []any{map[string]any{"variant_id": variant.ID, "quantity": 1}},
		"delivery_option_id": deliveryOptionFor(client, models.Cities[0]).ID,
		"delivery_note":      strings.Repeat("a", 501),
	}).AssertUnprocessable().AssertInvalid("delivery_note")

	placed := client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Rosa Quispe", "phone": "70712345", "city": "Potosí"},
		"items":              []any{map[string]any{"variant_id": variant.ID, "quantity": 1}},
		"delivery_option_id": potosiOption.ID,
		"delivery_note":      "Disponible por la tarde",
	}).AssertCreated().
		AssertJSONPath("order.delivery_option_name", potosiOption.Name).
		AssertJSONPath("order.delivery_note", "Disponible por la tarde").
		JSON[placedOrder]()

	order := storedOrder(t, client, placed.Order.ID)
	if order.DeliveryNote == nil || *order.DeliveryNote != "Disponible por la tarde" {
		t.Fatalf("got delivery_note %v, want saved note", order.DeliveryNote)
	}

	var received mails.OrderReceived
	emails.AssertQueued(func(m mails.OrderReceived, _ mail.QueuedEmail) bool {
		received = m
		return m.Order.ID == placed.Order.ID
	})
	rendered, err := mail.Render(client.Context(), received)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.HTML, "Disponible por la tarde") || !strings.Contains(rendered.HTML, potosiOption.Name) {
		t.Errorf("el correo de pedido nuevo no incluye la modalidad ni la aclaración de entrega")
	}
}
