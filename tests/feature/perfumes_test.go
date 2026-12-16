package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func perfumeAdmin(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.PerfumeAdmin))
}

func createPerfume(client *laraveltest.Client, category models.Category, name, price, cost, minPrice string, autoApprove bool, stock int64) (models.Product, models.ProductVariant) {
	brand := "Yanbal"
	gender := "mujer"
	fragrance := "Eau de Parfum"
	volume := "50 ml"
	catPrice := numeric.MustParse("320.00")
	c := numeric.MustParse(cost)
	m := numeric.MustParse(minPrice)

	p := client.Create(factories.Perfume.For("category", category), func(prod *models.Product) {
		prod.Name = name
		prod.Brand = &brand
		prod.Gender = &gender
		prod.FragranceType = &fragrance
		prod.Volume = &volume
		prod.CatalogPrice = &catPrice
		prod.Price = numeric.MustParse(price)
		prod.CostPrice = &c
		prod.MinPrice = &m
		prod.AutoApproveOffers = autoApprove
		prod.Active = true
	})

	v := client.Create(factories.ProductVariant, func(variant *models.ProductVariant) {
		variant.ProductID = p.ID
		variant.Size = volume
		variant.Stock = stock
	})

	return p, v
}

func cochabambaPersonalOption(t *testing.T, client *laraveltest.Client) models.DeliveryOption {
	t.Helper()

	options, err := models.PerfumeDeliveryOptions(client.Context(), []string{"Cochabamba"})
	if err != nil {
		t.Fatal(err)
	}
	if len(options) == 0 {
		t.Fatal("expected at least one Cochabamba personal delivery option")
	}

	return options[0]
}

func TestPerfumesShareTheShowcaseButKeepTheirOwnCatalogAndPrivatePrices(t *testing.T) {
	client := tests.New(t)

	apparelCat := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	shirt, _ := product(client, apparelCat, "90.00", 5, "4")

	perfumeCat := client.Create(factories.PerfumeCategory, func(c *models.Category) { c.Name = "Perfumes Mujer" })
	perfume, _ := createPerfume(client, perfumeCat, "Ccori Rosé", "255.00", "165.00", "220.00", true, 4)

	// «Todo» es un solo escaparate: la ropa y la perfumería conviven, y la
	// tarjeta del perfume dice de qué sección es para que abra en su página.
	showcase := client.GetJSON("/api/catalog").AssertOK().
		AssertJSONCount("products", 2).
		AssertJSONPath("products.0.slug", perfume.Slug).
		AssertJSONPath("products.0.section", "perfumes").
		AssertJSONPath("products.0.brand", "Yanbal").
		AssertJSONPath("products.1.slug", shirt.Slug)
	for _, secret := range []string{"cost_price", "min_price", "auto_approve_offers", "165.00", "220.00"} {
		if strings.Contains(showcase.Body, secret) {
			t.Fatalf("/api/catalog leaked private field or value %q: %s", secret, showcase.Body)
		}
	}

	// El buscador encuentra un perfume por su nombre o por su marca.
	client.GetJSON("/api/catalog?q=ccori").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", perfume.Slug)
	client.GetJSON("/api/catalog?q=yanbal").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", perfume.Slug)

	// La ropa sola se sigue pidiendo aparte: es lo que muestra la portada del
	// taller y la lista de sus categorías.
	client.GetJSON("/api/catalog?section=apparel").AssertOK().
		AssertJSONCount("products", 1).
		AssertJSONPath("products.0.slug", shirt.Slug).
		AssertJSONPath("categories.0.name", "Camisas")

	perfumesResp := client.GetJSON("/api/perfumes?brand=Yanbal&gender=mujer").AssertOK()
	body := perfumesResp.Body
	if !strings.Contains(body, "Ccori Rosé") {
		t.Fatalf("perfume missing from /api/perfumes: %s", body)
	}
	if strings.Contains(body, "Camisa") {
		t.Fatalf("perfumes catalog leaked an apparel item: %s", body)
	}
	for _, secret := range []string{"cost_price", "min_price", "auto_approve_offers", "165.00", "220.00"} {
		if strings.Contains(body, secret) {
			t.Fatalf("/api/perfumes leaked private field or value %q: %s", secret, body)
		}
	}

	detailResp := client.GetJSON("/api/perfumes/" + perfume.Slug).AssertOK()
	detailBody := detailResp.Body
	for _, secret := range []string{"cost_price", "min_price", "auto_approve_offers", "165.00", "220.00"} {
		if strings.Contains(detailBody, secret) {
			t.Fatalf("/api/perfumes/{slug} leaked private field or value %q: %s", secret, detailBody)
		}
	}

	// Un perfume no se abre por la ruta de la ropa: su ficha es la de perfumería.
	client.GetJSON("/api/catalog/" + perfume.Slug).AssertNotFound()
}

func TestPerfumeAdminAccessIsScopedToPerfumesSection(t *testing.T) {
	client := tests.New(t)
	wife := perfumeAdmin(client)
	owner := admin(client)
	buyer := client.Create(factories.User)

	// La esposa entra a / y es dirigida a su panel de perfumería.
	client.ActingAs(&wife).Get("/").AssertRedirect("/perfumes")
	client.ActingAs(&wife).Get("/perfumes").AssertOK().AssertInertia("Perfumes/Dashboard")
	client.ActingAs(&wife).Get("/perfumes/products").AssertOK().AssertInertia("Perfumes/Products/Index")
	client.ActingAs(&wife).Get("/perfumes/agreements").AssertOK().AssertInertia("Perfumes/Agreements/Index")
	client.ActingAs(&wife).Get("/perfumes/orders").AssertOK().AssertInertia("Perfumes/Orders/Index")
	client.ActingAs(&wife).Get("/perfumes/settings").AssertOK().AssertInertia("Perfumes/Settings/Index")

	// No puede entrar a rutas de ropa ni cobranza de Hilo.
	client.ActingAs(&wife).Get("/products").AssertForbidden()
	client.ActingAs(&wife).Get("/categories").AssertForbidden()
	client.ActingAs(&wife).Get("/orders").AssertForbidden()
	client.ActingAs(&wife).Get("/debts").AssertForbidden()
	client.ActingAs(&wife).Get("/settings").AssertForbidden()

	// Un administrador con alcance completo accede a ambas secciones.
	client.ActingAs(&owner).Get("/").AssertOK()
	client.ActingAs(&owner).Get("/perfumes").AssertOK()

	// Un cliente normal no entra a ningún panel.
	client.ActingAs(&buyer).Get("/perfumes").AssertForbidden()
}

func TestPerfumeAdminCanCreateAndValidatePerfumes(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	wife := perfumeAdmin(client)

	client.ActingAs(&wife).Post("/perfumes/categories", url.Values{
		"name": {"Perfumes Hombre"},
	}).AssertRedirect("/perfumes/categories")

	cat, err := model.Query[models.Category]().Scope(models.PerfumeCategories).WhereEq("name", "Perfumes Hombre").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Rechaza precio mínimo mayor al precio ofrecido.
	client.ActingAs(&wife).Post("/perfumes/products", url.Values{
		"name":        {"Ohm"},
		"category_id": {fmt.Sprintf("%d", cat.ID)},
		"brand":       {"Yanbal"},
		"gender":      {"hombre"},
		"volume":      {"100 ml"},
		"price":       {"250.00"},
		"min_price":   {"280.00"},
		"stock":       {"3"},
		"active":      {"1"},
	}).AssertInvalid("min_price")

	// Crea perfume válido con costo y piso.
	client.ActingAs(&wife).Upload("/perfumes/products", url.Values{
		"name":                {"Ohm"},
		"category_id":         {fmt.Sprintf("%d", cat.ID)},
		"brand":               {"Yanbal"},
		"gender":              {"hombre"},
		"fragrance_type":      {"Eau de Parfum"},
		"volume":              {"100 ml"},
		"catalog_price":       {"350.00"},
		"price":               {"280.00"},
		"cost_price":          {"180.00"},
		"min_price":           {"240.00"},
		"auto_approve_offers": {"1"},
		"stock":               {"5"},
		"active":              {"1"},
		"on_order":            {"1"},
	}, image("ohm.png")).AssertOK().AssertInertia("Perfumes/Products/Form")

	client.AssertDatabaseHas("products", db.Values{
		"section":             "perfumes",
		"name":                "Ohm",
		"brand":               "Yanbal",
		"auto_approve_offers": true,
	})
}

func TestPerfumeOfferAutoApprovesAboveMinPriceAndRedeemsOnce(t *testing.T) {
	client := tests.New(t)
	perfumeCat := client.Create(factories.PerfumeCategory)
	perfume, variant := createPerfume(client, perfumeCat, "Temptation", "260.00", "160.00", "220.00", true, 3)
	option := cochabambaPersonalOption(t, client)

	type agreementResp struct {
		Code         string  `json:"code"`
		Token        *string `json:"token"`
		Status       string  `json:"status"`
		AutoApproved bool    `json:"auto_approved"`
		Redeemable   bool    `json:"redeemable"`
		AgreedTotal  *string `json:"agreed_total"`
	}

	// Propuesta >= precio mínimo (230 >= 220) -> se auto-aprueba al instante.
	offerResp := client.PostJSON("/api/perfumes/offers", map[string]any{
		"product_id":     perfume.ID,
		"variant_id":     variant.ID,
		"quantity":       1,
		"proposed_total": "230.00",
		"customer_name":  "Lucía Rojas",
		"customer_phone": "70712345",
	}).AssertCreated()

	if strings.Contains(offerResp.Body, "cost_total") || strings.Contains(offerResp.Body, "160.00") {
		t.Fatalf("offer response leaked private cost: %s", offerResp.Body)
	}

	offer := offerResp.JSON[agreementResp]()
	if offer.Status != "approved" || !offer.AutoApproved || !offer.Redeemable || offer.Token == nil {
		t.Fatalf("expected auto-approved redeemable offer, got %+v", offer)
	}

	// Canjea el acuerdo en Cochabamba con pago contra entrega.
	placed := client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Lucía Rojas",
			"phone": "70712345",
			"city":  "Cochabamba",
		},
		"agreement":          *offer.Token,
		"payment_mode":       "on_delivery",
		"delivery_option_id": option.ID,
	}).AssertCreated().JSON[placedOrder]()

	order := storedOrder(t, client, placed.Order.ID)
	if order.Section != models.SectionPerfumes || order.PaymentMode != models.PaymentModeOnDelivery {
		t.Fatalf("unexpected perfume order metadata: section=%s mode=%s", order.Section, order.PaymentMode)
	}
	if !order.Total.Equal(numeric.MustParse("230.00")) || !order.DiscountAmount.Equal(numeric.MustParse("30.00")) {
		t.Fatalf("unexpected totals: total=%s discount=%s", order.Total, order.DiscountAmount)
	}

	// Stock descontado en 1.
	updatedVariant, err := model.Find[models.ProductVariant](client.Context(), variant.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedVariant.Stock != 2 {
		t.Fatalf("expected stock 2, got %d", updatedVariant.Stock)
	}

	// Segundo intento con el mismo acuerdo falla (uso único).
	client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Lucía Rojas",
			"phone": "70712345",
			"city":  "Cochabamba",
		},
		"agreement":          offer.Code,
		"payment_mode":       "on_delivery",
		"delivery_option_id": option.ID,
	}).AssertUnprocessable()
}

func TestDeepDiscountRequiresSellerApprovalOrCounteroffer(t *testing.T) {
	client := tests.New(t)
	wife := perfumeAdmin(client)
	perfumeCat := client.Create(factories.PerfumeCategory)
	perfume, variant := createPerfume(client, perfumeCat, "Ccori Cristal", "260.00", "160.00", "220.00", true, 4)
	option := cochabambaPersonalOption(t, client)

	type agreementResp struct {
		Code       string  `json:"code"`
		Token      *string `json:"token"`
		Status     string  `json:"status"`
		Redeemable bool    `json:"redeemable"`
	}

	// Propuesta por debajo del mínimo (185 < 220) -> queda pendiente de revisión.
	offer := client.PostJSON("/api/perfumes/offers", map[string]any{
		"product_id":     perfume.ID,
		"variant_id":     variant.ID,
		"quantity":       1,
		"proposed_total": "185.00",
		"customer_name":  "Carlos Vera",
		"customer_phone": "71722233",
		"note":           "Soy cliente frecuente",
	}).AssertCreated().JSON[agreementResp]()

	if offer.Status != "pending" || offer.Redeemable {
		t.Fatalf("expected pending non-redeemable offer, got %+v", offer)
	}

	// No se puede duplicar una propuesta abierta del mismo cliente para el mismo perfume.
	client.PostJSON("/api/perfumes/offers", map[string]any{
		"product_id":     perfume.ID,
		"variant_id":     variant.ID,
		"quantity":       1,
		"proposed_total": "195.00",
		"customer_name":  "Carlos Vera",
		"customer_phone": "71722233",
	}).AssertUnprocessable()

	// No se puede canjear mientras sigue pendiente.
	client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Carlos Vera",
			"phone": "71722233",
			"city":  "Cochabamba",
		},
		"agreement":          offer.Code,
		"payment_mode":       "on_delivery",
		"delivery_option_id": option.ID,
	}).AssertUnprocessable()

	stored, err := model.Query[models.PriceAgreement]().WhereEq("code", offer.Code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// La esposa contraoferta Bs 205 desde su panel.
	client.ActingAs(&wife).Post(fmt.Sprintf("/perfumes/agreements/%d/approve", stored.ID), url.Values{
		"agreed_total":  {"205.00"},
		"seller_note":   {"Te lo dejo en 205 entregando en El Prado."},
		"expires_hours": {"48"},
	}).AssertRedirect(fmt.Sprintf("/perfumes/agreements/%d", stored.ID))

	reloaded := client.GetJSON("/api/perfumes/agreements/" + offer.Code).AssertOK().JSON[agreementResp]()
	if reloaded.Status != "countered" || !reloaded.Redeemable || reloaded.Token == nil {
		t.Fatalf("expected countered redeemable agreement, got %+v", reloaded)
	}

	placed := client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Carlos Vera",
			"phone": "71722233",
			"city":  "Cochabamba",
		},
		"agreement":          *reloaded.Token,
		"payment_mode":       "on_delivery",
		"delivery_option_id": option.ID,
	}).AssertCreated().JSON[placedOrder]()

	order := storedOrder(t, client, placed.Order.ID)
	if !order.Total.Equal(numeric.MustParse("205.00")) {
		t.Fatalf("expected countered order total 205.00, got %s", order.Total)
	}
}

func TestSellerDirectAgreementAndExpiration(t *testing.T) {
	client := tests.New(t)
	wife := perfumeAdmin(client)
	perfumeCat := client.Create(factories.PerfumeCategory)
	perfume, _ := createPerfume(client, perfumeCat, "Solo Yanbal", "245.00", "155.00", "210.00", false, 3)

	client.ActingAs(&wife).Post("/perfumes/agreements", url.Values{
		"items[0][product_id]": {fmt.Sprintf("%d", perfume.ID)},
		"items[0][quantity]":   {"2"},
		"agreed_total":         {"410.00"},
		"customer_name":        {"María"},
		"customer_phone":       {"70799887"},
		"seller_note":          {"Combo de 2 por WhatsApp"},
		"expires_hours":        {"24"},
	}).AssertOK().AssertInertia("Perfumes/Agreements/Show")

	agreement, err := model.Query[models.PriceAgreement]().Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if agreement.Status != models.AgreementApproved || agreement.Token == nil {
		t.Fatalf("expected approved seller agreement with token, got %+v", agreement)
	}

	// Al vencer las 24h, ExpireAgreements lo expira y ya no se puede usar.
	client.Travel(25 * time.Hour)
	if err := actions.ExpireAgreements(client.Context()); err != nil {
		t.Fatal(err)
	}

	expired, err := model.Find[models.PriceAgreement](client.Context(), agreement.ID)
	if err != nil {
		t.Fatal(err)
	}
	if expired.Status != models.AgreementExpired {
		t.Fatalf("expected expired status, got %s", expired.Status)
	}
}

func TestPerfumesEnforceCochabambaPersonalDeliveryAndOnDeliverySettlement(t *testing.T) {
	client := tests.New(t)
	wife := perfumeAdmin(client)
	perfumeCat := client.Create(factories.PerfumeCategory)
	_, variant := createPerfume(client, perfumeCat, "Gaia", "260.00", "170.00", "225.00", true, 5)
	cbbaOption := cochabambaPersonalOption(t, client)

	// Configura el WhatsApp propio de perfumería.
	client.ActingAs(&wife).Patch("/perfumes/settings", url.Values{
		"seller_name":       {"Perfumes Yanbal Cbba"},
		"whatsapp":          {"70755443"},
		"allowed_cities[]":  {"Cochabamba"},
		"allow_on_delivery": {"1"},
		"agreement_hours":   {"48"},
	}).AssertRedirect("/perfumes/settings")

	// Rechaza entregas fuera de Cochabamba.
	client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Andrea",
			"phone": "70711122",
			"city":  "La Paz",
		},
		"items":        []map[string]any{{"variant_id": variant.ID, "quantity": 1}},
		"payment_mode": "on_delivery",
	}).AssertUnprocessable()

	// Rechaza usar una opción no personal (encomienda).
	shipping, err := model.Query[models.DeliveryOption]().WhereEq("is_personal", false).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Andrea",
			"phone": "70711122",
			"city":  "Cochabamba",
		},
		"items":              []map[string]any{{"variant_id": variant.ID, "quantity": 1}},
		"payment_mode":       "on_delivery",
		"delivery_option_id": shipping.ID,
	}).AssertUnprocessable()

	// Rechaza mezclar un perfume en el checkout de ropa (/api/orders).
	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Andrea",
			"phone": "70711122",
			"city":  "Cochabamba",
		},
		"items":              []map[string]any{{"variant_id": variant.ID, "quantity": 1}},
		"delivery_option_id": cbbaOption.ID,
	}).AssertUnprocessable()

	// Pedido válido en Cochabamba contra entrega.
	placed := client.PostJSON("/api/perfumes/orders", map[string]any{
		"customer": map[string]any{
			"name":  "Andrea",
			"phone": "70711122",
			"city":  "Cochabamba",
		},
		"items":              []map[string]any{{"variant_id": variant.ID, "quantity": 1}},
		"payment_mode":       "on_delivery",
		"delivery_option_id": cbbaOption.ID,
	}).AssertCreated().JSON[placedOrder]()

	// La vista pública del pedido expone el WhatsApp propio de la esposa.
	orderResp := asCustomer(client, placed).GetJSON(orderPath(placed, "")).AssertOK()
	if !strings.Contains(orderResp.Body, "70755443") || !strings.Contains(orderResp.Body, "on_delivery") {
		t.Fatalf("expected section_whatsapp and on_delivery in order view: %s", orderResp.Body)
	}

	// El sweep de pedidos abandonados NO debe cancelar un pedido contra entrega después de 48h.
	client.Travel(48 * time.Hour)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}
	stillPending := storedOrder(t, client, placed.Order.ID)
	if stillPending.Status != models.OrderPending {
		t.Fatalf("expected on_delivery order to remain pending after sweep, got %s", stillPending.Status)
	}

	// La esposa aplica una rebaja acordada antes de cobrar.
	client.ActingAs(&wife).Post(fmt.Sprintf("/perfumes/orders/%d/discount", stillPending.ID), url.Values{
		"new_total": {"235.00"},
		"note":      {"Rebaja acordada al confirmar entrega"},
	}).AssertRedirect(fmt.Sprintf("/perfumes/orders/%d", stillPending.ID))

	discounted := storedOrder(t, client, placed.Order.ID)
	if !discounted.Total.Equal(numeric.MustParse("235.00")) || !discounted.DiscountAmount.Equal(numeric.MustParse("25.00")) {
		t.Fatalf("expected discounted total 235.00 and discount 25.00, got %s / %s", discounted.Total, discounted.DiscountAmount)
	}

	// La esposa cobra y entrega en persona en 1 paso.
	client.ActingAs(&wife).Post(fmt.Sprintf("/perfumes/orders/%d/settle", discounted.ID), url.Values{
		"note": {"Efectivo en El Prado"},
	}).AssertRedirect(fmt.Sprintf("/perfumes/orders/%d", discounted.ID))

	settled := storedOrder(t, client, placed.Order.ID)
	if settled.Status != models.OrderPaid || !settled.IsDelivered() || !settled.PaidAmount.Equal(numeric.MustParse("235.00")) {
		t.Fatalf("expected paid and delivered order of 235.00, got status=%s delivered=%v paid=%s", settled.Status, settled.IsDelivered(), settled.PaidAmount)
	}
}
