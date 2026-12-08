package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCaptureScreenLearnsAWordOnce(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })

	learned := client.ActingAs(&user).
		PostJSON("/products/presets", map[string]any{"kind": "color", "value": "  terracota  "}).
		AssertCreated().
		JSON[models.ProductPreset]()
	if learned.Value != "terracota" || learned.Kind != "color" || learned.CategoryID != nil {
		t.Errorf("unexpected chip %+v", learned)
	}

	again := client.ActingAs(&user).
		PostJSON("/products/presets", map[string]any{"kind": "color", "value": "terracota"}).
		AssertOK().
		JSON[models.ProductPreset]()
	if again.ID != learned.ID {
		t.Errorf("the word was learned twice: %d and %d", learned.ID, again.ID)
	}
	client.AssertDatabaseCount("product_presets", 1)

	// The same word may serve one category alone.
	onlyShirts := client.ActingAs(&user).
		PostJSON("/products/presets", map[string]any{"kind": "tela", "value": "terracota", "category_id": shirts.ID}).
		AssertCreated().
		JSON[models.ProductPreset]()
	if onlyShirts.CategoryID == nil || *onlyShirts.CategoryID != shirts.ID {
		t.Errorf("the chip belongs to category %v", onlyShirts.CategoryID)
	}

	client.ActingAs(&user).Get("/products/capture").AssertOK().
		AssertInertia("Products/Capture").
		AssertProp("presets.0.value", "terracota").
		AssertProp("presets.1.category_id", shirts.ID)
}

func TestTheCaptureScreenRejectsWordsItCannotOffer(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	client.Create(factories.Category)

	client.ActingAs(&user).PostJSON("/products/presets", map[string]any{"kind": "estaciones", "value": "verano"}).AssertInvalid("kind")
	client.ActingAs(&user).PostJSON("/products/presets", map[string]any{"kind": "color", "value": "   "}).AssertInvalid("value")
	client.ActingAs(&user).
		PostJSON("/products/presets", map[string]any{"kind": "color", "value": "azul", "category_id": 99999}).
		AssertInvalid("category_id")
	client.AssertDatabaseCount("product_presets", 0)
}

func TestOnlyAdministratorsTeachTheCaptureScreen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/products/presets", map[string]any{"kind": "color", "value": "lila"}).AssertUnauthorized()
	client.ActingAs(&user).PostJSON("/products/presets", map[string]any{"kind": "color", "value": "lila"}).AssertForbidden()
}

func TestAnAdministratorReopensADraftTheyLeft(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	client.Create(factories.Category)
	draft := startDraft(client, user)
	photo := takePhoto(client, user, draft, "frente.png")

	client.ActingAs(&user).
		PatchJSON(fmt.Sprintf("/products/drafts/%d", draft.ID), map[string]any{"name": "Camisa de lino", "price": "199.90"}).
		AssertNoContent()

	// The capture screen lists what is waiting, instead of starting over.
	client.ActingAs(&user).Get("/products/capture").AssertOK().
		AssertInertia("Products/Capture").
		AssertProp("drafts.0.id", draft.ID).
		AssertPropMissing("draft")

	client.ActingAs(&user).Get("/products/capture?product="+strconv.FormatInt(draft.ID, 10)).AssertOK().
		AssertInertia("Products/Capture").
		AssertPropMissing("drafts").
		AssertProp("draft.id", draft.ID).
		AssertProp("draft.name", "Camisa de lino").
		AssertProp("draft.images.0.id", photo.ID)
}

func TestAPublishedProductIsNotReopened(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	draft := startDraft(client, user)
	takePhoto(client, user, draft, "frente.png")

	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/products/%d/publication", draft.ID), publication("Polera básica negra", category.ID, stocked("M", 3))).
		AssertRedirect("/products")

	client.ActingAs(&user).Get("/products/capture").AssertOK().AssertPropMissing("drafts.0")
	client.ActingAs(&user).Get(fmt.Sprintf("/products/capture?product=%d", draft.ID)).AssertNotFound()
	client.ActingAs(&user).Get("/products/capture?product=abc").AssertNotFound()
}

func TestADraftCanBeFinishedFromTheDesktopForm(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	draft := startDraft(client, user)
	takePhoto(client, user, draft, "frente.png")

	edit := fmt.Sprintf("/products/%d", draft.ID)
	form := url.Values{
		"_method":            {"PUT"},
		"name":               {"Camisa Oxford azul"},
		"category_id":        {strconv.FormatInt(category.ID, 10)},
		"price":              {"249.00"},
		"variants[0][size]":  {"M"},
		"variants[0][stock]": {"4"},
	}

	// Saving without "visible" keeps it a draft: nothing reaches the storefront yet.
	client.ActingAs(&user).Post(edit, form).AssertRedirectContains("/edit")
	stored, err := model.Query[models.Product]().Find(client.Context(), draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stored.IsDraft() {
		t.Errorf("the product was published without asking: %s", stored.Status)
	}

	form.Set("active", "on")
	client.ActingAs(&user).Post(edit, form).AssertRedirectContains("/edit")

	stored, err = model.Query[models.Product]().Find(client.Context(), draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.IsDraft() || !stored.Active || stored.Slug != "camisa-oxford-azul" {
		t.Errorf("unexpected product %+v", stored)
	}
	client.GetJSON("/api/catalog").AssertOK().AssertJSONPath("products.0.name", "Camisa Oxford azul")
}
