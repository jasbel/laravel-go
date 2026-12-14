package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// toy creates a toy sold by the unit in the given category: one internal variant «Único» with stock units.
func toy(client *laraveltest.Client, category models.Category, stock int64) (models.Product, models.ProductVariant) {
	created := client.Create(factories.Toy.For("category", category))

	variant := client.Create(factories.ProductVariant, func(v *models.ProductVariant) {
		v.ProductID = created.ID
		v.Size = models.SingleVariantSize
		v.Stock = stock
	})

	return created, variant
}

func TestTheToyCatalogOnlyListsToys(t *testing.T) {
	client := tests.New(t)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	minis := client.Create(factories.ToyCategory, func(c *models.Category) { c.Name = "Miniaturas" })
	_, _ = product(client, shirts, "249.00", 4, "M")
	dollhouse, _ := toy(client, minis, 6)

	// La ropa no se entera de los juguetes, y los juguetes no ven la ropa.
	client.GetJSON("/api/catalog").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("categories.0.name", "Camisas")

	client.GetJSON("/api/catalog?section=toys").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", dollhouse.Slug).
		AssertJSONPath("products.0.section", "toys").
		AssertJSONPath("products.0.in_stock", true).
		AssertJSONPath("categories.0.name", "Miniaturas").
		AssertJSONPath("categories.0.section", "toys").
		AssertJSONPath("categories.0.products_count", 1)

	// Un juguete de unidad única no muestra «Único» como si fuera una talla.
	client.GetJSON("/api/catalog?section=toys").AssertJSONPath("products.0.sizes", []any{})

	// Una categoría de juguetes no filtra el catálogo de ropa.
	client.GetJSON("/api/catalog?category=" + minis.Slug).AssertNotFound()
}

func TestAToyPageSellsByUnitWithoutPacks(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.ToyCategory)
	dollhouse, _ := toy(client, category, 6)
	register(client, "ana@example.com")

	client.GetJSON("/api/catalog/"+dollhouse.Slug).AssertOK().
		AssertJSONPath("section", "toys").
		AssertJSONPath("variants.0.size", models.SingleVariantSize).
		AssertJSONPath("variants.0.stock", 6).
		// Ni con cuenta: los juguetes no se venden por docena.
		AssertJSONPath("packs", []any{})

	client.GetJSON(fmt.Sprintf("/api/catalog/%s/packs", dollhouse.Slug)).AssertOK().
		AssertJSONPath("packs", []any{})
}

func TestAToyWithNamedVariantsListsThem(t *testing.T) {
	client := tests.New(t)
	created := client.Create(factories.Toy)
	client.CreateMany(2, factories.ProductVariant.Sequence(func(_ *factory.Faker, v *models.ProductVariant, i int) {
		v.ProductID = created.ID
		v.Size = []string{"Rojo", "Azul"}[i]
	}), func(v *models.ProductVariant) { v.Stock = 3 })

	client.GetJSON("/api/catalog?section=toys").AssertOK().
		AssertJSONPath("products.0.sizes", []any{"Rojo", "Azul"})
}

func TestToysCanBeBoughtAloneAndWithApparel(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	category := client.Create(factories.ToyCategory)
	dollhouse, unit := toy(client, category, 6)
	shirtVariant := shirt(client)

	// Solo juguetes, por el mismo checkout de la tienda.
	order := placeOrder(client, actions.Line{VariantID: unit.ID, Quantity: 2})

	client.ActingAs(&user).Get("/orders/" + strconv.FormatInt(order.Order.ID, 10)).AssertOK()

	// Un carrito que mezcla ropa y juguetes es un solo pedido.
	mixed := placeOrder(client,
		actions.Line{VariantID: unit.ID, Quantity: 1},
		actions.Line{VariantID: shirtVariant.ID, Quantity: 1},
	)
	view := viewOrder(client, mixed)
	if want := models.Bolivianos(numeric.MustParse("135.00")).String(); view.Total != want {
		t.Errorf("the mixed order totals %s, want %s", view.Total, want)
	}
	asCustomer(client, mixed).GetJSON(orderPath(mixed, "")).AssertOK().
		AssertJSONCount("items", 2).
		AssertJSONPath("items.0.section", "toys").
		AssertJSONPath("items.0.size", models.SingleVariantSize).
		AssertJSONPath("items.1.section", "apparel")

	// El stock del juguete baja como el de cualquier producto.
	left, err := model.Find[models.ProductVariant](client.Context(), unit.ID)
	if err != nil {
		t.Fatal(err)
	}
	if left.Stock != 3 {
		t.Errorf("the toy has %d left, want 3", left.Stock)
	}
	_ = dollhouse
}

func TestAToyCannotBeBoughtByTheDozen(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.ToyCategory)
	_, unit := toy(client, category, 10)
	browser := customer(client, "mayorista@example.com", "1234567")

	browser.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": models.Cities[0]},
		"packs":              []any{map[string]any{"product_id": unit.ProductID, "units": 12, "sizes": []any{map[string]any{"variant_id": unit.ID, "quantity": 12}}}},
		"delivery_option_id": deliveryOptionFor(client, models.Cities[0]).ID,
	}).AssertInvalid("packs.0.units")
}

func TestAToyIsCreatedFromTheBackofficeWithoutSizes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.ToyCategory)

	client.ActingAs(&user).Get("/products/create?section=toys").AssertOK().
		AssertInertia("Products/Form").
		AssertProp("section", "toys")

	client.ActingAs(&user).Upload("/products", url.Values{
		"section":            {"toys"},
		"name":               {"Auto clásico escala 1:64"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"35.00"},
		"dozen_price":        {"500.00"},
		"active":             {"on"},
		"variants[0][size]":  {models.SingleVariantSize},
		"variants[0][stock]": {"4"},
	}, image("auto.png")).AssertRedirectContains("/edit")

	created, err := model.Query[models.Product]().Scope(models.WithGallery).WhereEq("name", "Auto clásico escala 1:64").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if created.Section != models.SectionToys {
		t.Errorf("the toy was saved in section %q", created.Section)
	}
	// El precio por docena se descarta: los juguetes no se venden por mayor.
	if created.DozenPrice.Sign() != 0 {
		t.Errorf("the toy kept a dozen price of %s", created.DozenPrice)
	}
	if len(created.Variants) != 1 || created.Variants[0].Stock != 4 {
		t.Errorf("unexpected variants %+v", created.Variants)
	}
}

func TestAToyCannotUseAnApparelCategory(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	shirts := client.Create(factories.Category)

	client.ActingAs(&user).Upload("/products", url.Values{
		"section":            {"toys"},
		"name":               {"Tren de madera"},
		"category_id":        {strconv.FormatInt(shirts.ID, 10)},
		"price":              {"40.00"},
		"active":             {"on"},
		"variants[0][size]":  {models.SingleVariantSize},
		"variants[0][stock]": {"2"},
	}, image("tren.png")).AssertInvalid("category_id")
}

func TestAToyIsCapturedFromThePhone(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.ToyCategory)
	shirts := client.Create(factories.Category)
	client.Create(factories.Product.For("category", shirts))

	client.ActingAs(&user).Get("/products/capture?section=toys").AssertOK().
		AssertInertia("Products/Capture").
		AssertProp("section", "toys").
		// Solo las categorías de juguetes, y nada de palabras de ropa ni precios sugeridos.
		AssertProp("categories.0.id", category.ID).
		AssertProp("presets", []any{}).
		AssertProp("priceRules", []any{})

	draft := client.ActingAs(&user).PostJSON("/products/drafts", map[string]any{"section": "toys"}).
		AssertCreated().JSON[draftView]()
	takePhoto(client, user, draft, "auto.png")

	// La categoría de ropa no sirve para un borrador de juguete.
	client.ActingAs(&user).PatchJSON(fmt.Sprintf("/products/drafts/%d", draft.ID), map[string]any{
		"category_id": shirts.ID,
	}).AssertInvalid("category_id")

	client.ActingAs(&user).PostJSON(fmt.Sprintf("/products/%d/publication", draft.ID), map[string]any{
		"name":        "Auto clásico escala 1:64",
		"category_id": category.ID,
		"description": "Metal, 7 cm de largo.",
		"price":       "35.00",
		"active":      true,
		"sizes":       []map[string]any{stocked(models.SingleVariantSize, 4)},
	}).AssertRedirect("/products")

	published, err := model.Query[models.Product]().WhereEq("name", "Auto clásico escala 1:64").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != models.ProductPublished || !published.IsToy() {
		t.Errorf("unexpected published toy %+v", published)
	}

	// La captura de juguetes no ofrece el borrador de ropa, y la de ropa no el de juguetes.
	open := client.ActingAs(&user).PostJSON("/products/drafts", map[string]any{"section": "toys"}).AssertCreated().JSON[draftView]()
	client.ActingAs(&user).Get("/products/capture").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("drafts", 0).Etc()
	})
	client.ActingAs(&user).Get("/products/capture?section=toys").AssertOK().AssertProp("drafts.0.id", open.ID)
}

func TestAToysOnlyAdministratorCannotTouchApparelSettings(t *testing.T) {
	client := tests.New(t)
	scope := models.AdminScopeToys
	toysOnly := client.Create(factories.User.State(factories.Admin), func(u *models.User) { u.AdminScope = &scope })
	category := client.Create(factories.ToyCategory)

	// Administra los juguetes, que comparten pantalla con la ropa.
	client.ActingAs(&toysOnly).Get("/products?section=toys").AssertOK()
	client.ActingAs(&toysOnly).Get("/categories").AssertOK()
	client.ActingAs(&toysOnly).Get("/catalogs").AssertOK()

	// Pero no los precios por docena, que son de la ropa.
	client.ActingAs(&toysOnly).Get("/pricerules").AssertForbidden()
	client.ActingAs(&toysOnly).Get("/customerprices").AssertForbidden()

	// Y no puede meter un producto de ropa.
	client.ActingAs(&toysOnly).Upload("/products", url.Values{
		"section":            {"apparel"},
		"name":               {"Camisa de contrabando"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"90.00"},
		"active":             {"on"},
		"variants[0][size]":  {models.SingleVariantSize},
		"variants[0][stock]": {"1"},
	}, image("camisa.png")).AssertInvalid("category_id")
}

func TestACategoryBelongsToASection(t *testing.T) {
	client := tests.New(t)
	user := admin(client)

	client.ActingAs(&user).Post("/categories", url.Values{"name": {"Miniaturas"}, "section": {"toys"}}).
		AssertRedirect("/categories")

	minis, err := model.Query[models.Category]().WhereEq("name", "Miniaturas").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !minis.IsToy() {
		t.Errorf("the category was saved in section %q", minis.Section)
	}

	// Sin sección, la categoría es de ropa como siempre.
	client.ActingAs(&user).Post("/categories", url.Values{"name": {"Poleras"}}).AssertRedirect("/categories")
	polos, err := model.Query[models.Category]().WhereEq("name", "Poleras").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if polos.Section != models.SectionApparel {
		t.Errorf("a category without a section was saved as %q", polos.Section)
	}

	client.ActingAs(&user).Post("/categories", url.Values{"name": {"Otra"}, "section": {"perfumes"}}).
		AssertInvalid("section")
}

func TestThePDFCatalogSeparatesToysFromApparel(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	category := client.Create(factories.ToyCategory)
	dollhouse, _ := toy(client, category, 6)

	client.ActingAs(&user).Get("/catalogs").AssertOK().
		AssertInertia("Catalogs/Index").
		AssertProp("products.0.id", dollhouse.ID).
		AssertProp("products.0.section", "toys")
}
