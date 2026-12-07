package feature_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type draftView struct {
	ID     int64  `json:"id"`
	Status string `json:"status"`
}

type photoView struct {
	ID       int64  `json:"id"`
	Path     string `json:"path"`
	Position int64  `json:"position"`
	URL      string `json:"url"`
}

type suggestionView struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	CategoryID  *int64 `json:"category_id"`
}

func startDraft(client *laraveltest.Client, user models.User) draftView {
	return client.ActingAs(&user).PostJSON("/products/drafts", nil).AssertCreated().JSON[draftView]()
}

func takePhoto(client *laraveltest.Client, user models.User, draft draftView, name string) photoView {
	return client.ActingAs(&user).
		Upload(fmt.Sprintf("/products/%d/images", draft.ID), nil, webtest.FakeImage("photo", name, 64, 64)).
		AssertCreated().
		JSON[photoView]()
}

func publication(name string, categoryID int64, sizes ...map[string]any) map[string]any {
	return map[string]any{
		"name":        name,
		"category_id": categoryID,
		"description": "Tela liviana, corte clásico.",
		"price":       "189.90",
		"active":      true,
		"sizes":       sizes,
	}
}

func stocked(name string, stock int64) map[string]any {
	return map[string]any{"size": name, "stock": stock}
}

func TestAnAdministratorLoadsAProductFromTheirPhone(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)

	client.ActingAs(&user).Get("/products/capture").AssertOK().
		AssertInertia("Products/Capture").
		AssertProp("assistant", false)

	draft := startDraft(client, user)
	if draft.Status != models.ProductDraft {
		t.Fatalf("a new product is %q", draft.Status)
	}

	front := takePhoto(client, user, draft, "frente.png")
	back := takePhoto(client, user, draft, "espalda.png")
	if front.Position != 0 || back.Position != 1 || back.URL != "/storage/"+back.Path {
		t.Errorf("unexpected photos %+v %+v", front, back)
	}
	client.Disk("public").AssertExists(front.Path)

	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/products/%d/publication", draft.ID),
			publication("Camisa de lino blanca", category.ID, stocked("S", 2), stocked("M", 4))).
		AssertRedirect("/products")

	published, err := model.Query[models.Product]().Scope(models.WithGallery).Find(client.Context(), draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != models.ProductPublished || !published.Active || published.Slug != "camisa-de-lino-blanca" {
		t.Errorf("unexpected product %+v", published)
	}
	if models.Bolivianos(published.Price).String() != "189.90" {
		t.Errorf("the product costs %s", published.Price)
	}
	if len(published.Variants) != 2 || published.Variants[1].Size != "M" || published.Variants[1].Stock != 4 {
		t.Errorf("unexpected sizes %+v", published.Variants)
	}
	if len(published.Images) != 2 {
		t.Errorf("unexpected photos %+v", published.Images)
	}

	client.GetJSON("/api/catalog").AssertOK().AssertJSONPath("products.0.name", "Camisa de lino blanca")
}

func TestADraftStaysOutOfTheStorefront(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	draft := client.Create(factories.Product.For("category", category).State(factories.Draft))

	client.GetJSON("/api/catalog").AssertOK().AssertJSONCount("products", 0)
	client.GetJSON("/api/catalog/" + draft.Slug).AssertNotFound()
	client.ActingAs(&user).Get("/products").AssertOK().AssertProp("products.0.status", models.ProductDraft)
}

func TestPublishingNeedsANamePriceSizesAndAPhoto(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	category := client.Create(factories.Category)
	draft := startDraft(client, user)
	publish := fmt.Sprintf("/products/%d/publication", draft.ID)

	client.ActingAs(&user).PostJSON(publish, publication("Camisa", category.ID, stocked("S", 1))).
		AssertInvalid("photos")

	takePhoto(client, user, draft, "frente.png")

	client.ActingAs(&user).PostJSON(publish, publication("", category.ID, stocked("S", 1))).AssertInvalid("name")
	client.ActingAs(&user).PostJSON(publish, publication("Camisa", category.ID)).AssertInvalid("sizes")
	client.ActingAs(&user).
		PostJSON(publish, publication("Camisa", category.ID, stocked("S", 1), stocked("S", 2))).
		AssertInvalidMessage("sizes.1.size", "ya está en la lista")

	client.ActingAs(&user).PostJSON(publish, publication("Camisa", category.ID, stocked("S", 1))).
		AssertRedirect("/products")
	client.ActingAs(&user).PostJSON(publish, publication("Camisa otra vez", category.ID, stocked("S", 1))).
		AssertConflict()
}

func TestAnAdministratorFixesThePhotosOfADraft(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	client.Create(factories.Category)
	draft := startDraft(client, user)

	front := takePhoto(client, user, draft, "frente.png")
	back := takePhoto(client, user, draft, "espalda.png")
	detail := takePhoto(client, user, draft, "detalle.png")

	ordered := client.ActingAs(&user).
		PatchJSON(fmt.Sprintf("/products/%d/images/%d", draft.ID, back.ID), map[string]any{"position": 0}).
		AssertOK().
		JSON[[]photoView]()
	if len(ordered) != 3 || ordered[0].ID != back.ID || ordered[1].ID != front.ID {
		t.Fatalf("unexpected order %+v", ordered)
	}

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/products/%d/images/%d", draft.ID, detail.ID)).AssertNoContent()
	client.Disk("public").AssertMissing(detail.Path)
	client.AssertDatabaseCount("product_images", 2)

	other := client.Create(factories.Product)
	client.ActingAs(&user).
		DeleteJSON(fmt.Sprintf("/products/%d/images/%d", other.ID, front.ID)).
		AssertNotFound()
}

func TestTheAssistantReadsThePhotoOnce(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"), laraveltest.Env(map[string]string{"AI_KEY": "test-key"}))
	user := admin(client)
	shirts := client.Create(factories.Category, func(c *models.Category) { c.Name = "Camisas" })
	glm := httpclienttest.New(client).Respond("api.z.ai/*", httpclienttest.JSON(map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{
			"content": "```json\n{\"name\":\"Camisa de lino blanca\",\"description\":\"Lino fresco, corte holgado.\",\"color\":\"blanco\",\"category\":\"camisas\"}\n```",
		}}},
	}))

	draft := startDraft(client, user)
	takePhoto(client, user, draft, "frente.png")

	suggest := fmt.Sprintf("/products/%d/suggestion", draft.ID)
	read := client.ActingAs(&user).PostJSON(suggest, nil).AssertCreated().JSON[suggestionView]()
	if read.Name != "Camisa de lino blanca" || read.Description != "Lino fresco, corte holgado." || read.Color != "blanco" {
		t.Errorf("unexpected suggestion %+v", read)
	}
	if read.CategoryID == nil || *read.CategoryID != shirts.ID {
		t.Errorf("the suggestion points at category %v", read.CategoryID)
	}

	client.ActingAs(&user).PostJSON(suggest, nil).AssertOK()
	glm.AssertSentCount(1)
}

func TestTheAssistantSaysWhenItSeesNoGarment(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"), laraveltest.Env(map[string]string{"AI_KEY": "test-key"}))
	user := admin(client)
	client.Create(factories.Category)
	httpclienttest.New(client).Respond("api.z.ai/*", httpclienttest.JSON(map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{
			"content": `{"name":"","description":"","color":"","category":""}`,
		}}},
	}))

	draft := startDraft(client, user)
	takePhoto(client, user, draft, "pared.png")

	client.ActingAs(&user).
		PostJSON(fmt.Sprintf("/products/%d/suggestion", draft.ID), nil).
		AssertConflict()
	client.AssertDatabaseCount("product_suggestions", 0)
}

func TestTheAssistantNeedsAPhotoAndAModel(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	client.Create(factories.Category)
	draft := startDraft(client, user)
	suggest := fmt.Sprintf("/products/%d/suggestion", draft.ID)

	client.ActingAs(&user).PostJSON(suggest, nil).AssertConflict()

	takePhoto(client, user, draft, "frente.png")
	client.ActingAs(&user).PostJSON(suggest, nil).AssertConflict()
}

func TestForgottenDraftsArePruned(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := admin(client)
	client.Create(factories.Category)
	draft := startDraft(client, user)
	photo := takePhoto(client, user, draft, "frente.png")
	kept := client.Create(factories.Product)

	client.Travel(96 * time.Hour)

	deleted, err := actions.PruneDrafts(client.Context(), 72*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Errorf("pruned %d drafts", deleted)
	}

	client.AssertModelMissing(&models.Product{ID: draft.ID})
	client.AssertModelExists(&kept)
	client.Disk("public").AssertMissing(photo.Path)
}

func TestOnlyAdministratorsLoadProducts(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	shopper := client.Create(factories.User)

	client.Get("/products/capture").AssertRedirect("/login")
	client.PostJSON("/products/drafts", nil).AssertStatus(http.StatusUnauthorized)
	client.ActingAs(&shopper).Get("/products/capture").AssertForbidden()
	client.ActingAs(&shopper).PostJSON("/products/drafts", nil).AssertForbidden()
}
