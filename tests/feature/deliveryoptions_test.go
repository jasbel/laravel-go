package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

type deliveryOptionView struct {
	ID          int64   `json:"id"`
	City        *string `json:"city"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func publicDeliveryOptions(t *testing.T, client *laraveltest.Client, city string) []deliveryOptionView {
	t.Helper()

	path := "/api/delivery-options"
	if city != "" {
		path += "?city=" + url.QueryEscape(city)
	}

	return client.GetJSON(path).AssertOK().JSON[struct {
		Options []deliveryOptionView `json:"options"`
	}]().Options
}

func TestDefaultDeliveryOptionsCoverCochabambaAndOtherCities(t *testing.T) {
	client := tests.New(t)

	cbba := publicDeliveryOptions(t, client, "Cochabamba")
	if len(cbba) != 5 {
		t.Fatalf("Cochabamba tiene %d opciones, quiere 5: %+v", len(cbba), cbba)
	}
	names := make([]string, len(cbba))
	for i, opt := range cbba {
		names[i] = opt.Name
	}
	joined := strings.Join(names, " | ")
	for _, want := range []string{"Correo", "Torre Industrial", "Villa Pagador", "Mano a Mano", "encomienda"} {
		if !strings.Contains(joined, want) {
			t.Errorf("faltó %q en las opciones de Cochabamba: %s", want, joined)
		}
	}

	laPaz := publicDeliveryOptions(t, client, "La Paz")
	if len(laPaz) != 2 {
		t.Fatalf("La Paz tiene %d opciones, quiere 2: %+v", len(laPaz), laPaz)
	}

	santaCruz := publicDeliveryOptions(t, client, "Santa Cruz de la Sierra")
	if len(santaCruz) != 1 || santaCruz[0].City != nil {
		t.Fatalf("Santa Cruz debería recibir solo la opción general: %+v", santaCruz)
	}
}

func TestAdminsManageDeliveryOptionsAndVitrinaSeesOnlyActiveOnes(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)

	client.ActingAs(&staff).Get("/deliveryoptions").AssertOK()

	client.ActingAs(&staff).Post("/deliveryoptions", url.Values{
		"city":        {"Cochabamba"},
		"name":        {"Plaza 14 de Septiembre"},
		"description": {"Esquina acera norte"},
		"position":    {"10"},
		"active":      {"on"},
	}).AssertRedirectToRoute("deliveryoptions.index")

	created, err := model.Query[models.DeliveryOption]().WhereEq("name", "Plaza 14 de Septiembre").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	cbba := publicDeliveryOptions(t, client, "Cochabamba")
	if len(cbba) != 6 {
		t.Fatalf("la vitrina ve %d opciones en Cochabamba, quiere 6", len(cbba))
	}

	// Ocultar la opción la saca de la vitrina sin borrarla.
	client.ActingAs(&staff).Put(fmt.Sprintf("/deliveryoptions/%d", created.ID), url.Values{
		"city":        {"Cochabamba"},
		"name":        {"Plaza 14 de Septiembre"},
		"description": {"Esquina acera norte"},
		"position":    {"10"},
	}).AssertRedirectToRoute("deliveryoptions.index")

	if len(publicDeliveryOptions(t, client, "Cochabamba")) != 5 {
		t.Error("una opción oculta sigue apareciendo en la vitrina")
	}

	// Validación de campos inválidos.
	client.ActingAs(&staff).Post("/deliveryoptions", url.Values{
		"city":     {"Macondo"},
		"name":     {""},
		"position": {"1000"},
	}).AssertInvalid("city", "name", "position")
}

func TestOnlyAdministratorsManageDeliveryOptions(t *testing.T) {
	client := tests.New(t)
	option := deliveryOptionFor(client, "Cochabamba")

	client.Get("/deliveryoptions").AssertRedirect("/login")
	client.Post("/deliveryoptions", url.Values{"name": {"X"}, "position": {"1"}}).AssertRedirect("/login")
	client.Delete(fmt.Sprintf("/deliveryoptions/%d", option.ID)).AssertRedirect("/login")
}

func TestCheckoutRequiresAValidDeliveryOptionForTheChosenCity(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ADMIN_EMAIL": "tienda@example.com"}))
	emails := mailtest.New(client)
	staff := admin(client)
	variant := shirt(client)
	items := []any{map[string]any{"variant_id": variant.ID, "quantity": 1}}

	cbbaOptions := publicDeliveryOptions(t, client, "Cochabamba")
	torre := cbbaOptions[1]

	// Sin opción de entrega falla.
	client.PostJSON("/api/orders", map[string]any{
		"customer": map[string]any{"name": "Ana", "phone": "70712345", "city": "Cochabamba"},
		"items":    items,
	}).AssertUnprocessable().AssertInvalid("delivery_option_id")

	// Una opción exclusiva de Cochabamba no vale para La Paz.
	client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": "La Paz"},
		"items":              items,
		"delivery_option_id": torre.ID,
	}).AssertUnprocessable().AssertInvalid("delivery_option_id")

	// Una opción oculta tampoco vale.
	hidden := client.Create(factories.DeliveryOption, func(o *models.DeliveryOption) {
		city := "Cochabamba"
		o.City = &city
		o.Name = "Punto cerrado"
		o.Active = false
	})
	client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": "Cochabamba"},
		"items":              items,
		"delivery_option_id": hidden.ID,
	}).AssertUnprocessable().AssertInvalid("delivery_option_id")

	// Con opción válida de Cochabamba guarda la fotografía del nombre y detalle.
	placed := client.PostJSON("/api/orders", map[string]any{
		"customer":           map[string]any{"name": "Ana", "phone": "70712345", "city": "Cochabamba", "email": "ana@example.com"},
		"items":              items,
		"delivery_option_id": torre.ID,
	}).AssertCreated().
		AssertJSONPath("order.delivery_option_name", torre.Name).
		JSON[placedOrder]()

	var orderPlacedMail mails.OrderPlaced
	emails.AssertQueued(func(m mails.OrderPlaced, _ mail.QueuedEmail) bool {
		orderPlacedMail = m
		return m.Order.ID == placed.Order.ID
	})
	rendered, err := mail.Render(client.Context(), orderPlacedMail)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.HTML, torre.Name) {
		t.Errorf("el correo de confirmación al cliente no incluye la modalidad %q", torre.Name)
	}

	// Borrar la opción después no borra el texto guardado en el pedido.
	client.ActingAs(&staff).Delete(fmt.Sprintf("/deliveryoptions/%d", torre.ID)).AssertRedirectToRoute("deliveryoptions.index")

	order := storedOrder(t, client, placed.Order.ID)
	if order.DeliveryOptionID != nil {
		t.Errorf("el pedido sigue apuntando a una opción borrada: %v", order.DeliveryOptionID)
	}
	if order.DeliveryOptionName == nil || *order.DeliveryOptionName != torre.Name {
		t.Errorf("el pedido perdió el nombre de entrega: %v", order.DeliveryOptionName)
	}
}
