// Package emailverifications confirms that a customer owns the address they
// registered with. auth.VerifyEmail is no use here: it needs the customer
// already authenticated, and a click from an email carries no bearer token.
package emailverifications

import (
	"crypto/subtle"
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// Show is where the link of the verification email lands. Its signature stands
// in for a session, so it works from whichever browser opens the inbox.
func Show(r *web.Request) *web.Response {
	switch err := urls.Verify(r, r.URL); {
	case errors.Is(err, urls.ErrExpired):
		return web.Abortf(http.StatusForbidden, "Este enlace venció. Pide uno nuevo desde tu cuenta.")
	case errors.Is(err, urls.ErrInvalidSignature):
		return web.Abortf(http.StatusForbidden, "Este enlace no es válido.")
	case err != nil:
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if subtle.ConstantTimeCompare([]byte(r.PathValue("hash")), []byte(user.VerificationHash())) != 1 {
		return web.Abortf(http.StatusForbidden, "Este enlace ya no sirve: la cuenta cambió de correo.")
	}

	if err := actions.VerifyEmail(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(services.From(r).StorefrontURL + "/cuenta?verificado=1")
}

// Store sends the link again, for the customer who never got the first one.
func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.IsVerified() {
		return web.NoContent()
	}

	actions.SendVerification(r, user)

	return web.JSON(map[string]string{"message": "Te enviamos un correo para confirmar tu dirección."})
}
