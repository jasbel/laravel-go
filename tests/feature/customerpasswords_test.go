package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/mailtest"

	"app/customerauth"
	"app/mails"
	"app/tests"
)

// resetToken is the token of the last reset email. The link points at the web
// bridge, which is the route auth.SendResetLinkWith builds its links from.
func resetToken(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	queued := emails.Queued[mails.ResetPassword]()
	if len(queued) == 0 {
		t.Fatal("la tienda no encoló ningún correo de recuperación")
	}

	link, err := url.Parse(queued[len(queued)-1].Mailable.Link)
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimPrefix(link.Path, "/recuperar/")
}

func TestRecoveringAPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	register(client, "ana@example.com")

	// El navegador que recupera la contraseña es otro: el de siempre se quedó
	// con la sesión vieja, y eso es lo que hay que ver caer.
	recovering := client.NewBrowser()

	client.PostJSON("/api/account/password/forgot", map[string]any{"email": "ana@example.com"}).AssertOK()
	token := resetToken(t, emails)

	// El enlace del correo lleva al formulario de la vitrina, que es otro origen.
	client.Get("/recuperar/" + token + "?email=ana%40example.com").
		AssertRedirectContains("/cuenta/clave/" + token).
		AssertRedirectContains("email=ana%40example.com")

	recovering.PostJSON("/api/account/password/reset", map[string]any{
		"email":                 "ana@example.com",
		"token":                 token,
		"password":              "otra-contraseña-larga",
		"password_confirmation": "otra-contraseña-larga",
	}).AssertOK().AssertCookiePresent(customerauth.CookieName)

	// Quien recuperó la contraseña se queda con la cuenta: los demás navegadores
	// pierden su sesión, y el que la cambió entra con una nueva.
	client.GetJSON("/api/account").AssertUnauthorized()
	recovering.GetJSON("/api/account").AssertOK().AssertJSONPath("email", "ana@example.com")

	// La contraseña vieja ya no entra, y la nueva sí.
	client.PostJSON("/api/account/session", map[string]any{"email": "ana@example.com", "password": "contraseña-larga"}).
		AssertInvalidMessage("email", "no coinciden")
	client.PostJSON("/api/account/session", map[string]any{"email": "ana@example.com", "password": "otra-contraseña-larga"}).
		AssertOK()
}

// Un enlace gastado no sirve dos veces, y una cuenta que no existe recibe la
// misma respuesta que una que sí, para no delatar quién compra en la tienda.
func TestAResetLinkWorksOnlyOnce(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	register(client, "ana@example.com")

	client.PostJSON("/api/account/password/forgot", map[string]any{"email": "ana@example.com"}).AssertOK()
	token := resetToken(t, emails)

	form := map[string]any{
		"email":                 "ana@example.com",
		"token":                 token,
		"password":              "otra-contraseña-larga",
		"password_confirmation": "otra-contraseña-larga",
	}

	client.PostJSON("/api/account/password/reset", form).AssertOK()
	client.PostJSON("/api/account/password/reset", form).AssertUnprocessable()
}

func TestForgettingThePasswordOfAnAccountThatDoesNotExist(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/account/password/forgot", map[string]any{"email": "nadie@example.com"}).AssertOK()

	emails.AssertNotSent[mails.ResetPassword]()
}
