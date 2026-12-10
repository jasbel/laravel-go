package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/customerauth"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestRegisteringOpensTheAccountAndAsksForTheEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	created := client.PostJSON("/api/account", registration("ana@example.com")).AssertCreated()

	account := created.JSON[accountView]()
	if account.Email != "ana@example.com" || account.Verified {
		t.Errorf("la cuenta nació como %+v", account)
	}

	client.AssertDatabaseHas("users", map[string]any{
		"email": "ana@example.com", "last_name": "Pérez", "city": models.Cities[0], "ci": "7654321", "is_admin": false,
	})
	client.AssertDatabaseCount("access_tokens", 1)

	emails.AssertQueued(func(m mails.VerifyEmail, email mail.QueuedEmail) bool {
		return m.User.Email == "ana@example.com" && m.Link != "" && email.HasTo("ana@example.com")
	})
}

// La sesión sale solo en una cookie que la página no puede leer: un script
// metido en la vitrina no tiene de dónde copiarla, y el cuerpo de la respuesta
// no la nombra.
func TestTheSessionLeavesOnlyInACookieNoScriptCanRead(t *testing.T) {
	client := tests.New(t)

	created := client.PostJSON("/api/account", registration("ana@example.com")).AssertCreated()

	session := created.Cookie(customerauth.CookieName)
	if session == nil {
		t.Fatal("el registro no entregó ninguna cookie de sesión")
	}
	if !session.HttpOnly {
		t.Error("la cookie de la sesión es legible por JavaScript")
	}
	if session.SameSite != http.SameSiteLaxMode {
		t.Errorf("la cookie viaja con SameSite %v, se esperaba Lax", session.SameSite)
	}

	// Lo que la página recibe son los datos de la cuenta, nunca el token.
	created.AssertDontSee(session.Value)

	// Y de la base solo sale el hash, así que una fuga no entrega sesiones vivas.
	client.AssertDatabaseMissing("access_tokens", map[string]any{"token_hash": session.Value})
	client.AssertDatabaseHas("access_tokens", map[string]any{"token_hash": models.HashToken(session.Value)})
}

// El navegador guarda la cookie solo para el directorio de la ruta que la
// escribió, así que sin Path la sesión que nace en /api/account/session se
// quedaría en /api/account y nunca llegaría a /api/orders: el checkout guardaría
// el pedido como de un desconocido y orderaccess no reconocería a la cuenta que
// lo hizo. El frasco del cliente de pruebas indexa por nombre y manda la cookie
// a cualquier ruta, así que esto solo se ve mirando la cabecera.
func TestTheSessionCookieIsScopedToTheWholeStore(t *testing.T) {
	client := tests.New(t)

	scoped := func(where string, session *http.Cookie) {
		if session == nil {
			t.Fatalf("%s no entregó ninguna cookie de sesión", where)
		}
		if session.Path != "/" {
			t.Errorf("%s dejó la cookie en el path %q, se esperaba «/»", where, session.Path)
		}
	}

	scoped("el registro", client.PostJSON("/api/account", registration("ana@example.com")).AssertCreated().
		Cookie(customerauth.CookieName))

	browser := client.NewBrowser()
	scoped("el ingreso", browser.PostJSON("/api/account/session", map[string]any{
		"email": "ana@example.com", "password": "contraseña-larga",
	}).AssertOK().Cookie(customerauth.CookieName))

	// La de la salida también, o el navegador no encuentra cuál borrar.
	scoped("la salida", browser.Delete("/api/account/session").AssertNoContent().
		Cookie(customerauth.CookieName))
}

// El framework nombra su propia cookie de sesión con el nombre de la aplicación
// y «_session» detrás, así que un nombre descuidado para la del cliente choca
// con ella: el backoffice pisaría la sesión del comprador y al revés. Pasar por
// una ruta web y seguir dentro de la cuenta es la prueba de que no se tocan.
func TestTheCustomerSessionDoesNotCollideWithTheFrameworks(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	register(client, "ana@example.com")

	if framework := config.From(client.Context()).Session.Cookie; customerauth.CookieName == framework {
		t.Fatalf("la cookie del cliente se llama %q, igual que la del framework", framework)
	}

	client.Get(verificationLink(t, emails)).AssertRedirectContains("/cuenta")

	client.GetJSON("/api/account").AssertOK().AssertJSONPath("verified", true)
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

func TestSigningInGivesEachBrowserItsOwnSession(t *testing.T) {
	client := tests.New(t)
	register(client, "ana@example.com")

	credentials := map[string]any{"email": "ana@example.com", "password": "contraseña-larga"}
	phone := client.NewBrowser()

	first := client.PostJSON("/api/account/session", credentials).AssertOK()
	second := phone.PostJSON("/api/account/session", credentials).AssertOK()

	if a, b := first.Cookie(customerauth.CookieName), second.Cookie(customerauth.CookieName); a == nil || b == nil || a.Value == b.Value {
		t.Error("los dos navegadores recibieron la misma sesión")
	}
	client.AssertDatabaseCount("access_tokens", 3)

	client.GetJSON("/api/account").AssertOK().AssertJSONPath("email", "ana@example.com")
	phone.GetJSON("/api/account").AssertOK()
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
	register(client, "ana@example.com")

	phone := client.NewBrowser()
	phone.PostJSON("/api/account/session", map[string]any{"email": "ana@example.com", "password": "contraseña-larga"}).AssertOK()

	client.Delete("/api/account/session").AssertNoContent().AssertCookieExpired(customerauth.CookieName)

	client.GetJSON("/api/account").AssertUnauthorized()
	phone.GetJSON("/api/account").AssertOK()
	client.AssertDatabaseCount("access_tokens", 1)
}

func TestTheAccountAnswersOnlyToALivingSession(t *testing.T) {
	client := tests.New(t)
	register(client, "ana@example.com")

	client.NewBrowser().GetJSON("/api/account").AssertUnauthorized()
	client.NewBrowser().WithCookie(customerauth.CookieName, "no-es-un-token").GetJSON("/api/account").AssertUnauthorized()
	client.GetJSON("/api/account").AssertOK()

	client.Travel(models.AccessTokenLifetime + time.Hour)

	client.GetJSON("/api/account").AssertUnauthorized()
}

// Otro sitio puede hacer que el navegador mande la cookie en un formulario. El
// navegador avisa de dónde salió la petición, y una que no es nuestra no cuenta
// como sesión.
func TestARequestFromAnotherSiteCarriesNoSession(t *testing.T) {
	client := tests.New(t)
	register(client, "ana@example.com")

	profile := map[string]any{"name": "Mala", "last_name": "Idea", "phone": "70712345", "city": models.Cities[0]}

	client.WithHeader("Sec-Fetch-Site", "cross-site").PatchJSON("/api/account", profile).AssertUnauthorized()
	client.WithHeader("Sec-Fetch-Site", "same-origin").PatchJSON("/api/account", profile).AssertOK()

	// Leer no cambia nada, así que una navegación desde fuera sigue siendo válida.
	client.WithHeader("Sec-Fetch-Site", "cross-site").GetJSON("/api/account").AssertOK()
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
	register(client, "ana@example.com")

	client.PatchJSON("/api/account", map[string]any{
		"name": "Ana María", "last_name": "Pérez Rojas", "phone": "76543210", "city": models.Cities[2], "ci": "1234567-1A",
	}).AssertOK().AssertJSONPath("city", models.Cities[2])

	client.AssertDatabaseHas("users", map[string]any{
		"email": "ana@example.com", "name": "Ana María", "phone": "76543210", "ci": "1234567-1A",
	})
}

// El carnet que la cuenta ya tiene no se reporta como tomado por otra.
func TestEditingTheProfileKeepsItsOwnCarnet(t *testing.T) {
	client := tests.New(t)
	mine := register(client, "ana@example.com")
	customer(client, "otra@example.com", "1234567")

	profile := map[string]any{"name": "Ana", "last_name": "Pérez", "phone": "70712345", "city": models.Cities[0]}

	profile["ci"] = mine.CI
	client.PatchJSON("/api/account", profile).AssertOK()

	profile["ci"] = "1234567"
	client.PatchJSON("/api/account", profile).AssertInvalidMessage("ci", "ya está en uso")
}

// La vitrina ofrece la ciudad en un desplegable que llena esta ruta, así que una
// ciudad nueva aparece en el formulario sin tocar la vitrina.
func TestTheStorefrontReadsTheCitiesTheAPIValidates(t *testing.T) {
	client := tests.New(t)

	offered := client.GetJSON("/api/cities").AssertOK().JSON[struct {
		Cities []string `json:"cities"`
	}]()

	if len(offered.Cities) != len(models.Cities) {
		t.Fatalf("la API ofrece %d ciudades y models.Cities tiene %d", len(offered.Cities), len(models.Cities))
	}
	for i, city := range models.Cities {
		if offered.Cities[i] != city {
			t.Errorf("la ciudad %d es %q, se esperaba %q", i, offered.Cities[i], city)
		}
	}
}
