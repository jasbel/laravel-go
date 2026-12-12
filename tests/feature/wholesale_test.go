package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

// byDozen is a product sold by the dozen, with the same stock in every size.
func byDozen(t *testing.T, client *laraveltest.Client, dozen string, stock int64, sizes ...string) (models.Product, []models.ProductVariant) {
	t.Helper()

	category := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	created, variants := product(client, category, "70.00", stock, sizes...)
	if err := model.Update(client.Context(), &created, db.Values{"dozen_price": numeric.MustParse(dozen)}); err != nil {
		t.Fatal(err)
	}

	return created, variants
}

// buyPack goes through the checkout with one surtido pack, as the storefront sends it.
func buyPack(client *laraveltest.Client, shirts models.Product, units int64, split ...map[string]any) *webtest.Response {
	return client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana Pérez", "phone": "70712345", "city": models.Cities[0]},
		"packs":              []any{map[string]any{"product_id": shirts.ID, "units": units, "sizes": split}},
		"delivery_option_id": deliveryOptionFor(client, models.Cities[0]).ID,
	})
}

// takes is one size of a surtido pack and how many of it the customer wants.
func takes(variant models.ProductVariant, quantity int64) map[string]any {
	return map[string]any{"variant_id": variant.ID, "quantity": quantity}
}

func agreePrice(t *testing.T, client *laraveltest.Client, user models.User, shirts models.Product, dozen string) {
	t.Helper()

	price := models.CustomerPrice{UserID: user.ID, ProductID: shirts.ID, DozenPrice: numeric.MustParse(dozen)}
	if err := model.Create(client.Context(), &price); err != nil {
		t.Fatal(err)
	}
}

func TestTheStoreOffersPacksOnlyToCustomersWithAnAccount(t *testing.T) {
	client := tests.New(t)
	shirts, _ := byDozen(t, client, "500.00", 12, "2", "4", "6", "8")

	client.GetJSON("/api/catalog/" + shirts.Slug + "/packs").AssertOK().AssertJSON(map[string]any{"packs": []any{}})

	buyer := customer(client, "mayorista@example.com", "7654321")
	buyer.GetJSON("/api/catalog/" + shirts.Slug + "/packs").AssertOK().AssertJSON(map[string]any{
		"packs": []any{
			map[string]any{"units": 3, "label": "Cuarta", "price": "125.00"},
			map[string]any{"units": 6, "label": "Media docena", "price": "250.00"},
			map[string]any{"units": 12, "label": "Docena", "price": "500.00"},
		},
	})
}

func TestAProductWithoutADozenPriceHasNoPacks(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.Category)
	shirts, _ := product(client, category, "70.00", 12, "2", "4")

	buyer := customer(client, "mayorista@example.com", "7654321")
	buyer.GetJSON("/api/catalog/" + shirts.Slug + "/packs").AssertOK().AssertJSON(map[string]any{"packs": []any{}})
}

func TestACustomerBuysASurtidoDozenAtTheDozenPrice(t *testing.T) {
	client := tests.New(t)
	shirts, variants := byDozen(t, client, "500.00", 12, "2", "4", "6", "8")
	buyer := customer(client, "mayorista@example.com", "7654321")

	placed := buyPack(buyer, shirts, 12,
		takes(size(variants, "2"), 3),
		takes(size(variants, "4"), 3),
		takes(size(variants, "6"), 4),
		takes(size(variants, "8"), 2),
	).AssertCreated().JSON[placedOrder]()

	order := storedOrder(t, client, placed.Order.ID)
	if !order.Total.Equal(numeric.MustParse("500")) {
		t.Errorf("got total %s, want 500.00 for the dozen", order.Total)
	}

	items, err := model.Related[models.OrderItem](&order, "items").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 4 {
		t.Fatalf("got %d items, want one per size of the dozen", len(items))
	}

	var units int64
	subtotal := numeric.Decimal{}
	for _, item := range items {
		units += item.Quantity
		subtotal = subtotal.Add(item.Subtotal)
		if item.PackUnits == nil || *item.PackUnits != 12 {
			t.Errorf("the item of size %s does not remember its dozen", item.Size)
		}
	}
	if units != 12 {
		t.Errorf("got %d units, want the 12 of the dozen", units)
	}
	if !subtotal.Equal(numeric.MustParse("500")) {
		t.Errorf("got subtotals adding to %s, want exactly 500.00", subtotal)
	}

	for _, want := range []struct {
		size string
		left int64
	}{{"2", 9}, {"4", 9}, {"6", 8}, {"8", 10}} {
		variant, err := model.Find[models.ProductVariant](client.Context(), size(variants, want.size).ID)
		if err != nil {
			t.Fatal(err)
		}
		if variant.Stock != want.left {
			t.Errorf("got stock %d of size %s, want %d", variant.Stock, want.size, want.left)
		}
	}
}

func TestASurtidoMustAddUpToThePack(t *testing.T) {
	client := tests.New(t)
	shirts, variants := byDozen(t, client, "500.00", 12, "2", "4")
	buyer := customer(client, "mayorista@example.com", "7654321")

	buyPack(buyer, shirts, 12, takes(size(variants, "2"), 5), takes(size(variants, "4"), 6)).
		AssertUnprocessable().
		AssertInvalid("packs.0.units")

	variant, err := model.Find[models.ProductVariant](client.Context(), size(variants, "2").ID)
	if err != nil {
		t.Fatal(err)
	}
	if variant.Stock != 12 {
		t.Errorf("got stock %d, want the 12 untouched after a failed pack", variant.Stock)
	}
}

func TestAPackNeedsTheStockOfEverySizeItAsksFor(t *testing.T) {
	client := tests.New(t)
	shirts, variants := byDozen(t, client, "500.00", 2, "2", "4")
	buyer := customer(client, "mayorista@example.com", "7654321")

	buyPack(buyer, shirts, 6, takes(size(variants, "2"), 4), takes(size(variants, "4"), 2)).
		AssertUnprocessable().
		AssertInvalidMessage("packs.0.units", "Solo quedan")
}

func TestAVisitorWithoutAnAccountCannotBuyAPack(t *testing.T) {
	client := tests.New(t)
	shirts, variants := byDozen(t, client, "500.00", 12, "2", "4")

	buyPack(client, shirts, 6, takes(size(variants, "2"), 3), takes(size(variants, "4"), 3)).
		AssertUnprocessable().
		AssertInvalidMessage("packs.0.units", "Ingresa a tu cuenta")
}

func TestEachCustomerPaysTheirOwnDozenPrice(t *testing.T) {
	client := tests.New(t)
	shirts, variants := byDozen(t, client, "500.00", 12, "2", "4")
	buyer := customer(client, "tarda@example.com", "7654321")
	agreePrice(t, client, storedUser(t, client, "tarda@example.com"), shirts, "540.00")

	buyer.GetJSON("/api/catalog/"+shirts.Slug+"/packs").AssertOK().
		AssertJSONPath("packs.2.price", "540.00").
		AssertJSONPath("packs.0.price", "135.00")

	placed := buyPack(buyer, shirts, 12, takes(size(variants, "2"), 6), takes(size(variants, "4"), 6)).
		AssertCreated().
		JSON[placedOrder]()

	order := storedOrder(t, client, placed.Order.ID)
	if !order.Total.Equal(numeric.MustParse("540")) {
		t.Errorf("got total %s, want the 540.00 agreed with this customer", order.Total)
	}
}

func TestCancellingAnOrderGivesEachSizeOfAPackItsStockBack(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	shirts, variants := byDozen(t, client, "500.00", 12, "2", "4")
	buyer := customer(client, "mayorista@example.com", "7654321")

	placed := buyPack(buyer, shirts, 6, takes(size(variants, "2"), 2), takes(size(variants, "4"), 4)).
		AssertCreated().
		JSON[placedOrder]()

	client.ActingAs(&staff).Post(fmt.Sprintf("/orders/%d/cancel", placed.Order.ID), nil).AssertRedirectContains("/orders")

	for _, name := range []string{"2", "4"} {
		variant, err := model.Find[models.ProductVariant](client.Context(), size(variants, name).ID)
		if err != nil {
			t.Fatal(err)
		}
		if variant.Stock != 12 {
			t.Errorf("got stock %d of size %s, want the 12 back", variant.Stock, name)
		}
	}
}

func TestAnAdminKeepsTheSuggestedPrices(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })

	client.ActingAs(&staff).Post("/pricerules", url.Values{
		"category_id": {fmt.Sprint(shirts.ID)},
		"keyword":     {"Nasdix"},
		"from_size":   {"2"},
		"to_size":     {"8"},
		"unit_price":  {"70.00"},
		"dozen_price": {"500.00"},
	}).AssertRedirect("/pricerules")

	rule, err := model.Query[models.PriceRule]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !rule.UnitPrice.Equal(numeric.MustParse("70")) || !rule.DozenPrice.Equal(numeric.MustParse("500")) {
		t.Errorf("unexpected prices %s and %s", rule.UnitPrice, rule.DozenPrice)
	}
	if rule.FromSize == nil || *rule.FromSize != "2" || rule.ToSize == nil || *rule.ToSize != "8" {
		t.Error("the rule did not keep its range of sizes")
	}
	if rule.Keyword == nil || *rule.Keyword != "Nasdix" {
		t.Error("the rule did not keep the word of the name")
	}

	client.ActingAs(&staff).Post("/pricerules", url.Values{
		"from_size":  {"8"},
		"to_size":    {"2"},
		"unit_price": {"70.00"},
	}).AssertInvalid("to_size")

	client.ActingAs(&staff).Post("/pricerules", url.Values{
		"from_size":  {"XXL"},
		"unit_price": {"70.00"},
	}).AssertInvalid("from_size")
}

// Una regla sin categoría ni palabra vale para todo, y se guarda sin rango.
func TestASuggestedPriceMayApplyToEverything(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)

	client.ActingAs(&staff).Post("/pricerules", url.Values{
		"unit_price":  {"70.00"},
		"dozen_price": {"500.00"},
	}).AssertRedirect("/pricerules")

	rule, err := model.Query[models.PriceRule]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if rule.CategoryID != nil || rule.Keyword != nil || rule.FromSize != nil || rule.ToSize != nil {
		t.Errorf("unexpected conditions on a general rule: %+v", rule)
	}
}

func TestAnAdminAgreesAPriceWithACustomer(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	shirts, _ := byDozen(t, client, "500.00", 12, "2", "4")
	register(client, "mayorista@example.com")
	buyer := storedUser(t, client, "mayorista@example.com")

	agreed := url.Values{
		"user_id":     {fmt.Sprint(buyer.ID)},
		"product_id":  {fmt.Sprint(shirts.ID)},
		"dozen_price": {"480.00"},
	}
	client.ActingAs(&staff).Post("/customerprices", agreed).AssertRedirect("/customerprices")

	// Guardar otra vez el mismo par cambia el precio, no falla por el índice único.
	agreed.Set("dozen_price", "470.00")
	client.ActingAs(&staff).Post("/customerprices", agreed).AssertRedirect("/customerprices")

	prices, err := model.Query[models.CustomerPrice]().WhereEq("user_id", buyer.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(prices) != 1 {
		t.Fatalf("got %d agreed prices, want one per customer and product", len(prices))
	}
	if !prices[0].DozenPrice.Equal(numeric.MustParse("470")) {
		t.Errorf("got %s, want the price the second save agreed", prices[0].DozenPrice)
	}
}

func TestPublishingADraftKeepsItsDozenPrice(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	category := client.Create(factories.Category)
	draft := startDraft(client, staff)
	takePhoto(client, staff, draft, "camisa.png")

	form := publication("Camisa Nasdix", category.ID, stocked("4", 24))
	form["dozen_price"] = "500.00"
	client.ActingAs(&staff).PostJSON(fmt.Sprintf("/products/%d/publication", draft.ID), form).AssertRedirect("/products")

	published, err := model.Query[models.Product]().WhereEq("name", "Camisa Nasdix").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !published.DozenPrice.Equal(numeric.MustParse("500")) {
		t.Errorf("got dozen price %s, want 500.00", published.DozenPrice)
	}
	if !published.SellsByDozen() {
		t.Error("the product should sell by dozen")
	}
}

// Los seeders son el catálogo de demostración, y se rompen en silencio: este
// test los corre para que cargar la tienda de cero siga funcionando.
func TestTheSeedersLeaveTheStoreSellingByDozen(t *testing.T) {
	client := tests.New(t)
	client.Seed("catalog", "prices")

	nasdix, err := model.Query[models.Product]().WhereEq("name", "Camisa Nasdix celeste").With("variants").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !nasdix.SellsByDozen() {
		t.Errorf("got dozen price %s, want the seeded product to sell by dozen", nasdix.DozenPrice)
	}
	if len(nasdix.Variants) != 7 {
		t.Errorf("got %d sizes, want the baby, kid and juvenile ones", len(nasdix.Variants))
	}

	rules, err := model.Query[models.PriceRule]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 {
		t.Fatalf("got %d suggested prices, want the two seeded ones", len(rules))
	}

	infant, juvenile := rules[0], rules[1]
	if !infant.UnitPrice.Equal(numeric.MustParse("90")) || !infant.DozenPrice.Equal(numeric.MustParse("730")) {
		t.Errorf("the infant suggestion is %s and %s, want 90 and 730", infant.UnitPrice, infant.DozenPrice)
	}
	if !juvenile.UnitPrice.Equal(numeric.MustParse("120")) || !juvenile.DozenPrice.Equal(numeric.MustParse("830")) {
		t.Errorf("the juvenile suggestion is %s and %s, want 120 and 830", juvenile.UnitPrice, juvenile.DozenPrice)
	}
	if infant.CategoryID != nil || infant.Keyword != nil {
		t.Error("the store's prices should not depend on a category or a word of the name")
	}
}

// seedExamples deja las dos reglas de ejemplo que sembró la primera versión.
func seedExamples(t *testing.T, client *laraveltest.Client, infantUnit, infantDozen string) {
	t.Helper()

	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	nasdix, infantFrom, infantTo := "Nasdix", "2", "8"
	teenFrom, teenTo := "10", "14"

	for _, rule := range []models.PriceRule{
		{
			CategoryID: &shirts.ID,
			Keyword:    &nasdix,
			FromSize:   &infantFrom,
			ToSize:     &infantTo,
			UnitPrice:  numeric.MustParse(infantUnit),
			DozenPrice: numeric.MustParse(infantDozen),
		},
		{
			CategoryID: &shirts.ID,
			FromSize:   &teenFrom,
			ToSize:     &teenTo,
			UnitPrice:  numeric.MustParse("85.00"),
			DozenPrice: numeric.MustParse("620.00"),
		},
	} {
		stored := rule
		if err := model.Create(client.Context(), &stored); err != nil {
			t.Fatal(err)
		}
	}
}

// reprice corre la migración que actualiza los precios sugeridos, como le
// pasa a una base que ya tenía las reglas de ejemplo.
func reprice(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	for _, migration := range migrations.All {
		if migration.Name == "2026_12_12_100000_reprice_suggested_prices" {
			if err := migration.Run(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func suggestedPrices(t *testing.T, client *laraveltest.Client) []models.PriceRule {
	t.Helper()

	rules, err := model.Query[models.PriceRule]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 {
		t.Fatalf("got %d suggested prices, want the same two", len(rules))
	}

	return rules
}

// La tienda cambió lo que cobra: los dos precios de ejemplo que nadie tocó
// toman los precios de hoy, que ya no dependen de una categoría ni de un nombre.
func TestTheUntouchedExamplePricesTakeTheStoresPrices(t *testing.T) {
	client := tests.New(t)
	seedExamples(t, client, "70.00", "500.00")

	reprice(t, client)

	rules := suggestedPrices(t, client)
	infant, juvenile := rules[0], rules[1]
	if !infant.UnitPrice.Equal(numeric.MustParse("90")) || !infant.DozenPrice.Equal(numeric.MustParse("730")) {
		t.Errorf("the infant suggestion is %s and %s, want 90 and 730", infant.UnitPrice, infant.DozenPrice)
	}
	if !juvenile.UnitPrice.Equal(numeric.MustParse("120")) || !juvenile.DozenPrice.Equal(numeric.MustParse("830")) {
		t.Errorf("the juvenile suggestion is %s and %s, want 120 and 830", juvenile.UnitPrice, juvenile.DozenPrice)
	}
	if infant.CategoryID != nil || infant.Keyword != nil || juvenile.CategoryID != nil {
		t.Error("the store's prices should not depend on a category or a word of the name")
	}
}

// Lo que alguien cambió a mano en el panel es suyo: la migración lo deja como está.
func TestASuggestedPriceSomeoneChangedIsKept(t *testing.T) {
	client := tests.New(t)
	seedExamples(t, client, "75.00", "510.00")

	reprice(t, client)

	rules := suggestedPrices(t, client)
	infant, juvenile := rules[0], rules[1]
	if !infant.UnitPrice.Equal(numeric.MustParse("75")) || !infant.DozenPrice.Equal(numeric.MustParse("510")) {
		t.Errorf("the price the store set became %s and %s", infant.UnitPrice, infant.DozenPrice)
	}
	if !juvenile.UnitPrice.Equal(numeric.MustParse("85")) || juvenile.CategoryID == nil {
		t.Errorf("the other example price changed: %+v", juvenile)
	}
}

// «Añero» era la talla 0 con otro nombre: un rango que la menciona sigue abarcando lo mismo.
func TestARangeThatStartsAtTheBabySizeKeepsStartingThere(t *testing.T) {
	client := tests.New(t)
	anero, eight := "Añero", "8"
	rule := models.PriceRule{FromSize: &anero, ToSize: &eight, UnitPrice: numeric.MustParse("90.00"), DozenPrice: numeric.MustParse("730.00")}
	if err := model.Create(client.Context(), &rule); err != nil {
		t.Fatal(err)
	}

	reprice(t, client)

	stored, err := model.Find[models.PriceRule](client.Context(), rule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.FromSize == nil || *stored.FromSize != "0" || models.SizeIndex(*stored.FromSize) != 0 {
		t.Errorf("the range starts at %v, want the size 0, the first of the catalog", stored.FromSize)
	}
}
