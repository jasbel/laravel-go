// Package customerpasswords recovers the password of a customer's account. The
// reset form lives in the storefront, so the link in the email lands on Show,
// which only forwards the token to it.
package customerpasswords

import (
	"context"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/customerauth"
	"app/mails"
	"app/models"
	"app/rules"
	"app/services"
	"app/storefront"
)

type Forgot struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Forgot) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rules.Required, rules.Email).Label("el correo"),
	)
}

type Reset struct {
	Email    string `json:"email" transform:"lowercase"`
	Token    string `json:"token"`
	Password string `json:"password"`
}

func (f *Reset) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rules.Required, rules.Email).Label("el correo"),
		rule.Field(&f.Token, rules.Required).Label("el enlace"),
		rule.Field(&f.Password, rules.Required, rules.Password, hash.Password, rules.Confirmed).Label("la contraseña"),
	)
}

// Show is where the link in the email points. It carries the reset token to the
// storefront's form, which is the page that asks for the new password.
func Show(r *web.Request) *web.Response {
	link, err := url.Parse(services.From(r).StorefrontURL + "/cuenta/clave/" + url.PathEscape(r.PathValue("token")))
	if err != nil {
		return web.Fail(err)
	}

	link.RawQuery = url.Values{"email": {r.URL.Query().Get("email")}}.Encode()

	return web.Redirect(link.String())
}

// Store emails the link that resets a password. It answers the same way whether
// or not the address has an account, so nobody learns who shops here.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Forgot]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		return mail.Queue(ctx, mails.ResetPassword{User: *user, Link: link})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"message": "Si esa cuenta existe, le enviamos un enlace para recuperar la contraseña."})
}

// Update saves the new password and signs the browser in, so the customer lands
// back in their account instead of on the form they just came from.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Reset]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// Whoever reset the password owns the account now: every browser that was
	// signed in with the old one loses its token.
	if err := actions.EndSessions(r, user); err != nil {
		return web.Fail(err)
	}

	token, err := actions.StartSession(r, user, actions.Device(r.UserAgent()))
	if err != nil {
		return web.Fail(err)
	}

	return customerauth.Keep(web.JSON(storefront.NewAccount(*user)), token)
}
