package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func brand(t *testing.T, client *laraveltest.Client, name, domain string) models.Shop {
	t.Helper()

	shop := models.Shop{Name: name, Domain: domain, Active: true}
	if err := model.Create(client.Context(), &shop); err != nil {
		t.Fatal(err)
	}

	return shop
}

// brandShirt es una camisa con cinco unidades de la talla M, de la marca dada
// (o de la tienda general, con nil).
func brandShirt(t *testing.T, client *laraveltest.Client, category models.Category, shop *models.Shop, name string) (models.Product, models.ProductVariant) {
	t.Helper()

	created, variants := product(client, category, "100.00", 5, "M")
	values := db.Values{"name": name}
	if shop != nil {
		values["shop_id"] = shop.ID
	}
	if err := model.Update(client.Context(), &created, values); err != nil {
		t.Fatal(err)
	}

	return created, variants[0]
}

type catalogPage struct {
	Products []struct {
		Name string `json:"name"`
		Shop *struct {
			Name string `json:"name"`
		} `json:"shop"`
	} `json:"products"`
	Categories []struct {
		Slug string `json:"slug"`
	} `json:"categories"`
}

func names(page catalogPage) map[string]bool {
	found := map[string]bool{}
	for _, product := range page.Products {
		found[product.Name] = true
	}

	return found
}

func TestOnlyTheOwnerManagesShops(t *testing.T) {
	client := tests.New(t)
	owner := admin(client)
	perfumer := client.Create(factories.User.State(factories.PerfumeAdmin))

	client.ActingAs(&perfumer).Get("/shops").AssertForbidden()
	client.ActingAs(&owner).Get("/shops").AssertOK().AssertInertia("Shops/Index")

	client.ActingAs(&owner).Post("/shops", url.Values{
		"name": {"Nasdix"}, "domain": {"https://Nasdix.asbel.dev/"}, "accent_color": {"#0a7cff"}, "active": {"1"},
	}).AssertRedirect("/shops")

	shop, err := model.Query[models.Shop]().WhereEq("slug", "nasdix").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shop.Domain != "nasdix.asbel.dev" || !shop.Active {
		t.Fatalf("el dominio debía quedar limpio y la marca prendida: %+v", shop)
	}

	client.ActingAs(&owner).From("/shops").Post("/shops", url.Values{
		"name": {"Otra"}, "domain": {"nasdix.asbel.dev"},
	}).AssertRedirectBack().AssertInvalid("domain")
	client.ActingAs(&owner).From("/shops").Post("/shops", url.Values{
		"name": {"Otra"}, "domain": {"no es un dominio"},
	}).AssertRedirectBack().AssertInvalid("domain")

	// Con productos no se borra: se apaga.
	category := client.Create(factories.Category)
	brandShirt(t, client, category, &shop, "Guardapolvo")
	client.ActingAs(&owner).From("/shops").Delete(fmt.Sprintf("/shops/%d", shop.ID)).AssertRedirectBack().AssertInvalid("name")
}

func TestBrandStorefrontShowsOnlyItsProductsAndTheStoreShowsAll(t *testing.T) {
	client := tests.New(t)
	nasdix := brand(t, client, "Nasdix", "nasdix.asbel.dev")
	ferox := brand(t, client, "Ferox", "ferox.asbel.dev")
	category := client.Create(factories.Category)
	brandShirt(t, client, category, &nasdix, "Chaqueta de chef")
	brandShirt(t, client, category, &ferox, "Pantalón Ferox")
	brandShirt(t, client, category, nil, "Camisa Hilo")

	store := client.Get("/api/catalog").AssertOK().JSON[catalogPage]()
	if all := names(store); !all["Chaqueta de chef"] || !all["Pantalón Ferox"] || !all["Camisa Hilo"] {
		t.Fatalf("la tienda general debía mostrar todas las marcas: %+v", store.Products)
	}
	for _, product := range store.Products {
		if product.Name == "Chaqueta de chef" && (product.Shop == nil || product.Shop.Name != "Nasdix") {
			t.Fatalf("la tarjeta debía decir de qué marca es: %+v", product)
		}
	}

	own := client.Get("/api/catalog?shop=nasdix.asbel.dev").AssertOK().JSON[catalogPage]()
	if found := names(own); len(found) != 1 || !found["Chaqueta de chef"] {
		t.Fatalf("la tienda de Nasdix debía mostrar solo lo suyo: %+v", own.Products)
	}
	if len(own.Categories) != 1 {
		t.Fatalf("la tienda de una marca solo ofrece categorías con productos suyos: %+v", own.Categories)
	}

	// Un dominio que no es de ninguna marca es la tienda general.
	if general := client.Get("/api/catalog?shop=tienda.asbel.dev").AssertOK().JSON[catalogPage](); len(general.Products) != 3 {
		t.Fatalf("un dominio sin marca debía mostrar todo: %+v", general.Products)
	}

	client.Get("/api/shop?shop=nasdix.asbel.dev").AssertOK().AssertJSON(map[string]any{"shop": map[string]any{"name": "Nasdix", "slug": "nasdix"}})
	client.Get("/api/shop?shop=tienda.asbel.dev").AssertOK().AssertJSON(map[string]any{"shop": nil})

	// Apagada, la marca deja de tener tienda propia.
	if err := model.Update(client.Context(), &nasdix, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
	client.Get("/api/shop?shop=nasdix.asbel.dev").AssertOK().AssertJSON(map[string]any{"shop": nil})
}

func TestBrandProductPageAndCheckoutStayInsideTheBrand(t *testing.T) {
	client := tests.New(t)
	nasdix := brand(t, client, "Nasdix", "nasdix.asbel.dev")
	category := client.Create(factories.Category)
	jacket, jacketSize := brandShirt(t, client, category, &nasdix, "Chaqueta de chef")
	shirtHilo, hiloSize := brandShirt(t, client, category, nil, "Camisa Hilo")

	client.Get("/api/catalog/" + jacket.Slug + "?shop=nasdix.asbel.dev").AssertOK()
	client.Get("/api/catalog/" + shirtHilo.Slug + "?shop=nasdix.asbel.dev").AssertNotFound()
	client.Get("/api/catalog/" + jacket.Slug).AssertOK()

	option := deliveryOptionFor(client, models.Cities[0])
	order := func(shop string, variant models.ProductVariant) map[string]any {
		return map[string]any{
			"customer":           map[string]any{"name": "Ana Pérez", "phone": "70712345", "city": models.Cities[0]},
			"items":              []map[string]any{{"variant_id": variant.ID, "quantity": 2}},
			"delivery_option_id": option.ID,
			"shop":               shop,
		}
	}

	// La tienda de Nasdix no vende lo ajeno.
	client.PostJSON("/api/orders", order("nasdix.asbel.dev", hiloSize)).AssertUnprocessable()

	placed := client.PostJSON("/api/orders", order("nasdix.asbel.dev", jacketSize)).AssertCreated().JSON[placedOrder]()
	saved, err := model.Find[models.Order](client.Context(), placed.Order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.ShopID == nil || *saved.ShopID != nasdix.ID {
		t.Fatalf("el pedido debía recordar que se hizo en Nasdix: %+v", saved)
	}

	// El producto es uno solo: lo que se vendió en Nasdix ya no está en la
	// tienda general, que lo vende del mismo stock.
	client.PostJSON("/api/orders", order("", jacketSize)).AssertCreated()
	left, err := model.Find[models.ProductVariant](client.Context(), jacketSize.ID)
	if err != nil {
		t.Fatal(err)
	}
	if left.Stock != 1 {
		t.Fatalf("las dos tiendas debían descontar del mismo stock, quedan %d", left.Stock)
	}
	client.PostJSON("/api/orders", order("nasdix.asbel.dev", jacketSize)).AssertUnprocessable()

	// En el panel, los pedidos se filtran por marca.
	owner := admin(client)
	client.ActingAs(&owner).Get(fmt.Sprintf("/orders?shop=%d", nasdix.ID)).AssertOK().AssertInertia("Orders/Index")
	client.ActingAs(&owner).Get(fmt.Sprintf("/products?shop=%d", nasdix.ID)).AssertOK().AssertInertia("Products/Index")
}
