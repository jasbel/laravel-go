package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// bazarItem crea un producto de Bazar USA por unidad con la condición dada.
func bazarItem(client *laraveltest.Client, category models.Category, condition string, stock int64) (models.Product, models.ProductVariant) {
	cond := condition
	created := client.Create(factories.Bazar.For("category", category), func(p *models.Product) {
		p.Condition = &cond
	})

	variant := client.Create(factories.ProductVariant, func(v *models.ProductVariant) {
		v.ProductID = created.ID
		v.Size = models.SingleVariantSize
		v.Stock = stock
	})

	return created, variant
}

func TestTheBazarCatalogListsOnlyBazarAndFiltersByCondition(t *testing.T) {
	client := tests.New(t)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	home := client.Create(factories.BazarCategory, func(c *models.Category) { c.Name = "Hogar y Cocina" })
	_, _ = product(client, shirts, "249.00", 4, "M")
	thermos, _ := bazarItem(client, home, models.ConditionNew, 2)
	mixer, _ := bazarItem(client, home, models.ConditionUsed, 1)

	// La ropa no ve Bazar USA.
	client.GetJSON("/api/catalog").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("categories.0.name", "Camisas")

	// Bazar USA lista solo lo suyo, sin pintar «Único» como talla.
	client.GetJSON("/api/catalog?section=bazar").AssertOK().
		AssertJSONCount("products", 2).
		AssertJSONPath("categories.0.name", "Hogar y Cocina").
		AssertJSONPath("categories.0.section", "bazar").
		AssertJSONPath("categories.0.products_count", 2)

	// Filtro por condición: solo nuevos o solo usados.
	client.GetJSON("/api/catalog?section=bazar&condition=new").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", thermos.Slug).
		AssertJSONPath("products.0.section", "bazar").
		AssertJSONPath("products.0.condition", "new").
		AssertJSONPath("products.0.sizes", []any{})

	client.GetJSON("/api/catalog?section=bazar&condition=used").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", mixer.Slug).
		AssertJSONPath("products.0.condition", "used")

	// Una categoría de Bazar USA no sirve para filtrar ropa.
	client.GetJSON("/api/catalog?category=" + home.Slug).AssertNotFound()
}

func TestABazarItemSellsByUnitWithoutPacksAndSharesCheckout(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	home := client.Create(factories.BazarCategory)
	item, unit := bazarItem(client, home, models.ConditionOpenBox, 3)
	shirtVariant := shirt(client)
	register(client, "sofia@example.com")

	client.GetJSON("/api/catalog/"+item.Slug).AssertOK().
		AssertJSONPath("section", "bazar").
		AssertJSONPath("condition", "open_box").
		AssertJSONPath("packs", []any{})

	client.GetJSON(fmt.Sprintf("/api/catalog/%s/packs", item.Slug)).AssertOK().
		AssertJSONPath("packs", []any{})

	// No se vende por docena.
	browser := customer(client, "mayorista-bazar@example.com", "1234567")
	browser.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Sofía", "phone": "70712345", "city": models.Cities[0]},
		"packs":              []any{map[string]any{"product_id": item.ID, "units": 12, "sizes": []any{map[string]any{"variant_id": unit.ID, "quantity": 12}}}},
		"delivery_option_id": deliveryOptionFor(client, models.Cities[0]).ID,
	}).AssertInvalid("packs.0.units")

	// Se puede comprar mezclado con ropa en un mismo pedido.
	mixed := placeOrder(client,
		actions.Line{VariantID: unit.ID, Quantity: 1},
		actions.Line{VariantID: shirtVariant.ID, Quantity: 1},
	)
	view := viewOrder(client, mixed)
	if want := models.Bolivianos(numeric.MustParse("185.00")).String(); view.Total != want {
		t.Errorf("the mixed order totals %s, want %s", view.Total, want)
	}
	client.ActingAs(&user).Get("/orders/" + strconv.FormatInt(mixed.Order.ID, 10)).AssertOK()
	asCustomer(client, mixed).GetJSON(orderPath(mixed, "")).AssertOK().
		AssertJSONCount("items", 2).
		AssertJSONPath("items.0.section", "bazar").
		AssertJSONPath("items.1.section", "apparel")
}

func TestABazarProductIsCreatedAndCapturedWithCondition(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	home := client.Create(factories.BazarCategory)
	shirts := client.Create(factories.Category)

	client.ActingAs(&user).Get("/products/create?section=bazar").AssertOK().
		AssertInertia("Products/Form").
		AssertProp("section", "bazar")

	// Sin condición explícita queda como "new" y descarta precio por docena.
	client.ActingAs(&user).Upload("/products", url.Values{
		"section":            {"bazar"},
		"name":               {"Termo acero 900 ml"},
		"category_id":        {strconv.FormatInt(home.ID, 10)},
		"price":              {"120.00"},
		"dozen_price":        {"900.00"},
		"active":             {"on"},
		"variants[0][size]":  {models.SingleVariantSize},
		"variants[0][stock]": {"2"},
	}, image("termo.png")).AssertRedirectContains("/edit")

	created, err := model.Query[models.Product]().WhereEq("name", "Termo acero 900 ml").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !created.IsBazar() || created.Condition == nil || *created.Condition != models.ConditionNew {
		t.Errorf("unexpected created bazar product: %+v", created)
	}
	if created.DozenPrice.Sign() != 0 {
		t.Errorf("bazar product kept dozen price %s", created.DozenPrice)
	}

	// Captura móvil con condición "used".
	client.ActingAs(&user).Get("/products/capture?section=bazar").AssertOK().
		AssertInertia("Products/Capture").
		AssertProp("section", "bazar").
		AssertProp("categories.0.id", home.ID).
		AssertProp("presets", []any{}).
		AssertProp("priceRules", []any{})

	draft := client.ActingAs(&user).PostJSON("/products/drafts", map[string]any{"section": "bazar"}).
		AssertCreated().JSON[draftView]()
	takePhoto(client, user, draft, "audifonos.png")

	// No acepta categoría de ropa.
	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/products/drafts/%d", draft.ID), map[string]any{
		"category_id": shirts.ID,
	}).AssertInvalid("category_id")

	// Autoguarda condición "used".
	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/products/drafts/%d", draft.ID), map[string]any{
		"condition": models.ConditionUsed,
	}).AssertNoContent()

	client.ActingAs(&user).PostJSON(fmt.Sprintf("/products/%d/publication", draft.ID), map[string]any{
		"name":        "Audífonos Bluetooth",
		"category_id": home.ID,
		"condition":   models.ConditionUsed,
		"description": "Probados, con cable USB-C.",
		"price":       "150.00",
		"active":      true,
		"sizes":       []map[string]any{stocked(models.SingleVariantSize, 1)},
	}).AssertRedirect("/products")

	published, err := model.Query[models.Product]().WhereEq("name", "Audífonos Bluetooth").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != models.ProductPublished || !published.IsBazar() || published.Condition == nil || *published.Condition != models.ConditionUsed {
		t.Errorf("unexpected published bazar product: %+v", published)
	}
}

func TestABazarOnlyAdministratorIsScopedToBazarUSA(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	scope := models.AdminScopeBazar
	sister := client.Create(factories.User.State(factories.Admin), func(u *models.User) { u.AdminScope = &scope })

	shirtsCat := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	shirtProd, _ := product(client, shirtsCat, "150.00", 5, "M")
	bazarCat := client.Create(factories.BazarCategory, func(c *models.Category) { c.Name = "Tecnología" })
	bazarProd, _ := bazarItem(client, bazarCat, models.ConditionNew, 2)

	// Al entrar a "/" cae directo en su sección.
	client.ActingAs(&sister).Get("/").AssertRedirect("/products?section=bazar")

	// Solo ve productos, categorías y catálogo de Bazar USA.
	client.ActingAs(&sister).Get("/products").AssertOK().
		AssertInertia("Products/Index").
		AssertProp("section", "bazar").
		AssertProp("products.0.id", bazarProd.ID).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("products", 1).Etc()
		})

	client.ActingAs(&sister).Get("/categories").AssertOK().
		AssertProp("categories.0.id", bazarCat.ID).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("categories", 1).Etc()
		})

	client.ActingAs(&sister).Get("/catalogs").AssertOK().
		AssertProp("products.0.id", bazarProd.ID).
		AssertProp("products.0.condition", "new").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("products", 1).Etc()
		})

	// Puede crear categorías y productos dentro de Bazar USA.
	client.ActingAs(&sister).Post("/categories", url.Values{"name": {"Hogar"}, "section": {"bazar"}}).
		AssertRedirect("/categories")

	client.ActingAs(&sister).Upload("/products", url.Values{
		"section":            {"bazar"},
		"name":               {"Lámpara LED"},
		"category_id":        {strconv.FormatInt(bazarCat.ID, 10)},
		"condition":          {"open_box"},
		"price":              {"65.00"},
		"active":             {"on"},
		"variants[0][size]":  {models.SingleVariantSize},
		"variants[0][stock]": {"1"},
	}, image("lampara.png")).AssertRedirectContains("/edit")

	// No puede entrar a ajustes de ropa, perfumería, ni editar/crear ropa.
	client.ActingAs(&sister).Get("/pricerules").AssertForbidden()
	client.ActingAs(&sister).Get("/customerprices").AssertForbidden()
	client.ActingAs(&sister).Get("/deliveryoptions").AssertForbidden()
	client.ActingAs(&sister).Get("/paymentmethods").AssertForbidden()
	client.ActingAs(&sister).Get("/perfumes").AssertForbidden()
	client.ActingAs(&sister).Get(fmt.Sprintf("/products/%d/edit", shirtProd.ID)).AssertForbidden()
	client.ActingAs(&sister).Get("/products/create?section=apparel").AssertForbidden()
	client.ActingAs(&sister).Post("/categories", url.Values{"name": {"Prohibida"}, "section": {"apparel"}}).AssertForbidden()
	client.ActingAs(&sister).Upload("/products", url.Values{
		"section":            {"apparel"},
		"name":               {"Camisa ajena"},
		"category_id":        {strconv.FormatInt(shirtsCat.ID, 10)},
		"price":              {"90.00"},
		"active":             {"on"},
		"variants[0][size]":  {"M"},
		"variants[0][stock]": {"1"},
	}, image("camisa.png")).AssertForbidden()
}
