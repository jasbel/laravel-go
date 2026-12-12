package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createProduct(t *testing.T, client *laraveltest.Client, user models.User, category models.Category) models.Product {
	t.Helper()

	client.ActingAs(&user).Upload("/products", url.Values{
		"name":               {"Camisa Oxford"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"149.90"},
		"active":             {"on"},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"3"},
		"variants[1][size]":  {"M"},
		"variants[1][stock]": {"5"},
	}, image("front.png"), image("back.png")).AssertRedirectContains("/edit")

	created, err := model.Query[models.Product]().Scope(models.WithGallery).WhereEq("name", "Camisa Oxford").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return created
}

func TestAnAdministratorCreatesAProductWithImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)

	created := createProduct(t, client, user, category)

	if models.Bolivianos(created.Price).String() != "149.90" || !created.Active || created.Slug != "camisa-oxford" {
		t.Errorf("unexpected product %+v", created)
	}
	if len(created.Variants) != 2 || created.Variants[1].Size != "M" || created.Variants[1].Stock != 5 {
		t.Errorf("unexpected variants %+v", created.Variants)
	}
	if len(created.Images) != 2 || created.Images[1].Position != 1 {
		t.Fatalf("unexpected images %+v", created.Images)
	}
	for _, stored := range created.Images {
		client.Disk("public").AssertExists(stored.Path)
	}
}

func TestAProductNeedsANameAnImageAndDifferentSizes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	categoryID := strconv.FormatInt(category.ID, 10)

	client.ActingAs(&user).Upload("/products", url.Values{
		"category_id":        {categoryID},
		"price":              {"149.90"},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"3"},
	}, image("front.png")).AssertInvalid("name")

	client.ActingAs(&user).Upload("/products", url.Values{
		"name":               {"Camisa"},
		"category_id":        {categoryID},
		"price":              {"149.90"},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"3"},
	}).AssertInvalid("images")

	client.ActingAs(&user).Upload("/products", url.Values{
		"name":               {"Camisa"},
		"category_id":        {categoryID},
		"price":              {"-5"},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"3"},
	}, image("front.png")).AssertInvalid("price")

	client.ActingAs(&user).Upload("/products", url.Values{
		"name":               {"Camisa"},
		"category_id":        {categoryID},
		"price":              {"149.90"},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"3"},
		"variants[1][size]":  {"S"},
		"variants[1][stock]": {"3"},
	}, image("front.png")).
		AssertValid("price").
		AssertInvalidMessage("variants.1.size", "ya está en la lista")

	client.AssertDatabaseCount("products", 0)
}

func TestAnAdministratorEditsAProduct(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	created := createProduct(t, client, user, category)
	edit := fmt.Sprintf("/products/%d", created.ID)

	client.ActingAs(&user).Upload(edit, url.Values{
		"_method":            {"PUT"},
		"name":               {"Camisa Oxford azul"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"159.00"},
		"active":             {"on"},
		"variants[0][id]":    {strconv.FormatInt(created.Variants[0].ID, 10)},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"7"},
		"variants[1][size]":  {"L"},
		"variants[1][stock]": {"2"},
		"removed_images[]":   {strconv.FormatInt(created.Images[0].ID, 10)},
	}, image("detail.png")).AssertRedirectContains("/edit")

	edited, err := model.Query[models.Product]().Scope(models.WithGallery).Find(client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}

	if edited.Name != "Camisa Oxford azul" || models.Bolivianos(edited.Price).String() != "159.00" || edited.Slug != "camisa-oxford" || !edited.Active {
		t.Errorf("unexpected product %+v", edited)
	}
	if len(edited.Variants) != 2 || edited.Variants[0].Size != "S" || edited.Variants[0].Stock != 7 || edited.Variants[1].Size != "L" {
		t.Errorf("unexpected variants %+v", edited.Variants)
	}
	if len(edited.Images) != 2 || edited.Images[0].Path != created.Images[1].Path || edited.Images[1].Position != 1 {
		t.Errorf("unexpected images %+v", edited.Images)
	}
	client.Disk("public").AssertMissing(created.Images[0].Path)
	client.Disk("public").AssertExists(edited.Images[1].Path)

	client.ActingAs(&user).Put(edit, url.Values{
		"name":               {"Camisa Oxford"},
		"slug":               {"camisa-oxford"},
		"active":             {"on"},
		"variants[0][size]":  {"S"},
		"variants[0][stock]": {"7"},
	}).AssertInvalid("category_id", "price")
}

func TestAnAdministratorDeletesAProduct(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	created := createProduct(t, client, user, category)

	client.ActingAs(&user).Delete(fmt.Sprintf("/products/%d", created.ID)).AssertRedirect("/products")

	client.AssertDatabaseCount("products", 0)
	client.AssertDatabaseCount("product_variants", 0)
	client.AssertDatabaseCount("product_images", 0)
	for _, stored := range created.Images {
		client.Disk("public").AssertMissing(stored.Path)
	}
}

func TestTheBackofficeShowsOrdersAndVerifications(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := admin(client)
	order := orderedShirt(t, client)
	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")

	client.ActingAs(&user).Get("/").AssertOK().AssertInertia("Dashboard").
		AssertProp("pendingOrders", 1).
		AssertProp("awaitingReview", 1)
	client.ActingAs(&user).Get("/orders").AssertOK().AssertInertia("Orders/Index").AssertProp("orders.0.id", order.Order.ID)
	client.ActingAs(&user).Get("/orders?status=paid").AssertOK().AssertProp("orders", []any{})
	client.ActingAs(&user).Get(fmt.Sprintf("/orders/%d", order.Order.ID)).AssertOK().
		AssertInertia("Orders/Show").
		AssertProp("order.items.0.size", "M").
		AssertProp("order.payments.0.status", "review")
	client.ActingAs(&user).Get("/payments?status=review").AssertOK().
		AssertInertia("Payments/Index").
		AssertProp("payments.0.id", voucher.ID).
		AssertProp("sandbox", true)
	client.ActingAs(&user).Get(fmt.Sprintf("/payments/%d", voucher.ID)).AssertOK().
		AssertInertia("Payments/Show").
		AssertProp("payment.review_reason", "El cliente envió su comprobante.")
	client.ActingAs(&user).Get(fmt.Sprintf("/payments/%d/voucher", voucher.ID)).AssertOK()

	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/cancel", order.Order.ID), nil).
		AssertRedirectToRoute("orders.show", "order", order.Order.ID)
	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderCancelled {
		t.Errorf("the order is %s", stored.Status)
	}
}

func TestTheSandboxBankCanBeSimulatedFromTheBackoffice(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)
	simulate := fmt.Sprintf("/payments/%d/sandbox", qr.ID)

	client.ActingAs(&user).Post(simulate, url.Values{"outcome": {"underpaid"}}).
		AssertRedirectToRoute("payments.show", "payment", qr.ID)
	payment := latestPayment(t, client, order.Order.ID)
	if payment.Status != models.PaymentReview {
		t.Errorf("an underpaid charge left the payment %s", payment.Status)
	}

	client.ActingAs(&user).Post(simulate, url.Values{"outcome": {"paid"}}).AssertInvalid("outcome")
}

func TestACustomerCanCancelNothingFromTheBackoffice(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	token := client.WithHeader("X-Order-Token", order.Token)

	token.Post(fmt.Sprintf("/orders/%d/cancel", order.Order.ID), nil).AssertRedirect("/login")
	token.Post(fmt.Sprintf("/payments/%d/verification", 1), nil).AssertRedirect("/login")
}

func TestCategoriesAreManagedFromTheBackoffice(t *testing.T) {
	client := tests.New(t)
	user := admin(client)

	client.ActingAs(&user).Post("/categories", url.Values{"name": {"Poleras"}}).AssertRedirect("/categories")
	polos, err := model.Query[models.Category]().WhereEq("slug", "poleras").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Put(fmt.Sprintf("/categories/%d", polos.ID), url.Values{"name": {"Poleras y camisetas"}}).
		AssertRedirect("/categories")
	if renamed, err := model.Find[models.Category](client.Context(), polos.ID); err != nil || renamed.Name != "Poleras y camisetas" || renamed.Slug != "poleras" {
		t.Errorf("got %+v, %v", renamed, err)
	}

	client.ActingAs(&user).Post("/categories", url.Values{"name": {"Poleras y camisetas"}}).AssertInvalid("name")
	product(client, polos, "100.00", 5, "M")
	client.ActingAs(&user).Delete(fmt.Sprintf("/categories/%d", polos.ID)).AssertInvalid("category")
	client.ActingAs(&user).Get("/categories").AssertOK().
		AssertInertia("Categories/Index").
		AssertProp("categories.0.products_count", 1)
}

func TestASlugFitsAURL(t *testing.T) {
	client := tests.New(t)
	user := admin(client)

	client.ActingAs(&user).Post("/categories", url.Values{"name": {"¿Sudaderas & Polerones?"}}).AssertRedirect("/categories")
	created, err := model.Query[models.Category]().Where("name", "like", "%Sudaderas%").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsFunc(created.Slug, func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') }) {
		t.Errorf("got slug %q", created.Slug)
	}
}

func TestAnAdministratorMarksAProductAsOnOrder(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)

	client.ActingAs(&user).Upload("/products", url.Values{
		"name":               {"Camisa a pedido"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"180.00"},
		"active":             {"on"},
		"on_order":           {"on"},
		"variants[0][size]":  {"M"},
		"variants[0][stock]": {"0"},
	}, image("front.png")).AssertRedirectContains("/edit")

	created, err := model.Query[models.Product]().WhereEq("name", "Camisa a pedido").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !created.OnOrder {
		t.Fatalf("expected product to be marked on_order")
	}

	client.ActingAs(&user).Upload(fmt.Sprintf("/products/%d", created.ID), url.Values{
		"_method":            {"PUT"},
		"name":               {"Camisa a pedido"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"180.00"},
		"active":             {"on"},
		"variants[0][size]":  {"M"},
		"variants[0][stock]": {"0"},
	}).AssertRedirectContains("/edit")

	updated, err := model.Find[models.Product](client.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.OnOrder {
		t.Fatalf("expected on_order to clear when unchecked")
	}
}
