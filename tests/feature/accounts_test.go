package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestRegisteringOpensTheAccountAndAsksForTheEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	session := register(client, "ana@example.com")

	if session.Token == "" {
		t.Error("el registro no entregó ningún token")
	}
	if session.Account.Email != "ana@example.com" || session.Account.Verified {
		t.Errorf("la cuenta nació como %+v", session.Account)
	}
	client.AssertDatabaseHas("users", map[string]any{
		"email": "ana@example.com", "last_name": "Pérez", "city": models.Cities[0], "ci": "7654321", "is_admin": false,
	})
	client.AssertDatabaseCount("access_tokens", 1)

	emails.AssertQueued(func(m mails.VerifyEmail, email mail.QueuedEmail) bool {
		return m.User.Email == "ana@example.com" && m.Link != "" && email.HasTo("ana@example.com")
	})
}

// El correo llega en minúsculas aunque el cliente lo escriba de otra forma, que
// es lo que hace comparable el índice único.
func TestRegisteringRejectsWhatAnotherAccountAlreadyHas(t *testing.T) {
	client := tests.New(t)
	register(client, "ana@example.com")

	client.PostJSON("/api/account", registration("ANA@Example.com")).AssertInvalidMessage("email", "ya está en uso")
	client.PostJSON("/api/account", registration("otra@example.com")).AssertInvalidMessage("ci", "ya está en uso")

	client.AssertDatabaseCount("users", 1)
}

func TestRegisteringChecksTheCarnetThePhoneAndTheCity(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/account", registration("ana@example.com", func(form map[string]any) {
		form["ci"] = "12AB"
		form["phone"] = "123"
		form["city"] = "Gotham"
		form["password_confirmation"] = "otra-contraseña"
	})).
		AssertInvalid("ci").
		AssertInvalid("phone").
		AssertInvalid("city").
		AssertInvalidMessage("password", "no son iguales")

	// Un carnet con extensión y un teléfono con el prefijo del país sí pasan.
	client.PostJSON("/api/account", registration("ana@example.com", func(form map[string]any) {
		form["ci"] = "7654321 LP"
		form["phone"] = "+591 707 12345"
	})).AssertCreated()
}

// El carnet es opcional: el cliente compra sin darlo y lo completa después.
func TestRegisteringWithoutACarnetIsAllowed(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/account", registration("ana@example.com", func(form map[string]any) {
		form["ci"] = nil
	})).AssertCreated()

	if user := storedUser(t, client, "ana@example.com"); user.CI != nil {
		t.Errorf("la cuenta guardó el carnet %v", *user.CI)
	}
}

func TestSigningInGivesEachBrowserItsOwnToken(t *testing.T) {
	client := tests.New(t)
	register(client, "ana@example.com")

	credentials := map[string]any{"email": "ana@example.com", "password": "contraseña-larga"}
	first := client.PostJSON("/api/account/session", credentials).AssertOK().JSON[sessionView]()
	second := client.PostJSON("/api/account/session", credentials).AssertOK().JSON[sessionView]()

	if first.Token == second.Token {
		t.Error("los dos navegadores recibieron el mismo token")
	}
	client.AssertDatabaseCount("access_tokens", 3)

	asAccount(client, first).GetJSON("/api/account").AssertOK().AssertJSONPath("email", "ana@example.com")
	asAccount(client, second).GetJSON("/api/account").AssertOK()
}

func TestSigningInRejectsTheWrongPassword(t *testing.T) {
	client := tests.New(t)
	register(client, "ana@example.com")

	client.PostJSON("/api/account/session", map[string]any{"email": "ana@example.com", "password": "otra-cosa"}).
		AssertInvalidMessage("email", "no coinciden")
	client.PostJSON("/api/account/session", map[string]any{"email": "nadie@example.com", "password": "contraseña-larga"}).
		AssertInvalidMessage("email", "no coinciden")

	client.AssertDatabaseCount("access_tokens", 1)
}

// Cerrar sesión en un navegador deja a los otros dispositivos del cliente dentro.
func TestSigningOutForgetsOnlyThatBrowser(t *testing.T) {
	client := tests.New(t)
	first := register(client, "ana@example.com")
	second := client.PostJSON("/api/account/session", map[string]any{"email": "ana@example.com", "password": "contraseña-larga"}).
		AssertOK().JSON[sessionView]()

	asAccount(client, first).Delete("/api/account/session").AssertNoContent()

	asAccount(client, first).GetJSON("/api/account").AssertUnauthorized()
	asAccount(client, second).GetJSON("/api/account").AssertOK()
	client.AssertDatabaseCount("access_tokens", 1)
}

func TestTheAccountAnswersOnlyToALivingToken(t *testing.T) {
	client := tests.New(t)
	session := register(client, "ana@example.com")

	client.GetJSON("/api/account").AssertUnauthorized()
	client.WithHeader("Authorization", "Bearer no-es-un-token").GetJSON("/api/account").AssertUnauthorized()
	asAccount(client, session).GetJSON("/api/account").AssertOK()

	client.Travel(models.AccessTokenLifetime + time.Hour)

	asAccount(client, session).GetJSON("/api/account").AssertUnauthorized()
}

// El token vencido ya no autentica a nadie, y la poda saca su fila de la tabla.
func TestPruningForgetsTheExpiredSessions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Customer))
	client.Create(factories.AccessToken.For("user", user))
	client.Create(factories.AccessToken.For("user", user).State(factories.ExpiredToken))

	client.Command("accounts:prune-tokens").AssertSuccessful()

	client.AssertDatabaseCount("access_tokens", 1)
}

func TestEditingTheProfile(t *testing.T) {
	client := tests.New(t)
	session := register(client, "ana@example.com")

	asAccount(client, session).PatchJSON("/api/account", map[string]any{
		"name": "Ana María", "last_name": "Pérez Rojas", "phone": "76543210", "city": models.Cities[2], "ci": "1234567-1A",
	}).AssertOK().AssertJSONPath("city", models.Cities[2])

	client.AssertDatabaseHas("users", map[string]any{
		"email": "ana@example.com", "name": "Ana María", "phone": "76543210", "ci": "1234567-1A",
	})
}

// El carnet que la cuenta ya tiene no se reporta como tomado por otra.
func TestEditingTheProfileKeepsItsOwnCarnet(t *testing.T) {
	client := tests.New(t)
	session := register(client, "ana@example.com")
	other := client.PostJSON("/api/account", registration("otra@example.com", func(form map[string]any) {
		form["ci"] = "1234567"
	})).AssertCreated().JSON[sessionView]()

	profile := map[string]any{"name": "Ana", "last_name": "Pérez", "phone": "70712345", "city": models.Cities[0]}

	profile["ci"] = session.Account.CI
	asAccount(client, session).PatchJSON("/api/account", profile).AssertOK()

	profile["ci"] = other.Account.CI
	asAccount(client, session).PatchJSON("/api/account", profile).AssertInvalidMessage("ci", "ya está en uso")
}
