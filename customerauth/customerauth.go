// Package customerauth authenticates the storefront's customers on the API,
// which has no session of its own.
//
// The session travels in a cookie that JavaScript cannot read, and the API is
// served from the same origin as the storefront (Caddy routes /api there), so
// the browser sends it without any help from the page.
package customerauth

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// CookieName holds the customer's session. Its value is a random token whose
// hash is all the database keeps, and bootstrap/app.go lists it among the
// EncryptCookies exceptions, because API routes write it from outside the web
// group that encrypts cookies.
//
// The name must not be the one the framework gives its own session, which is
// the application's name with "_session" after it: the backoffice would
// overwrite the customer's session with the admin's, and the other way round.
// TestTheCustomerSessionDoesNotCollideWithTheFrameworks watches that.
const CookieName = "customer_session"

// freshness is how stale last_used_at may get before a request writes it again,
// so browsing the catalog signed in doesn't update a row on every call.
const freshness = time.Hour

// Keep hands the browser its session. The cookie is HttpOnly, so a script
// injected into the storefront can't read it, and SameSite keeps the browser
// from sending it along with a request another site makes.
//
// Path has to say "/" out loud. Without it the browser keeps the cookie only
// for the directory of the route that wrote it, so the one written by
// POST /api/account/session would never reach /api/orders: the checkout would
// save the order as a stranger's, and orderaccess wouldn't recognise the
// account that placed it. The test client keys its jar by name alone, so only a
// real browser notices.
func Keep(res *web.Response, token string) *web.Response {
	session := cookie.New(CookieName, token, models.AccessTokenLifetime)
	session.Path = "/"
	session.SameSite = http.SameSiteLaxMode

	return res.WithCookie(session)
}

// Forget signs the browser out of the account. The path has to match the one
// Keep wrote, or the browser deletes nothing and keeps the session it has.
func Forget(res *web.Response) *web.Response {
	session := cookie.Forget(CookieName)
	session.Path = "/"

	return res.WithCookie(session)
}

// Token returns the access token the request carries, or nil when it carries
// none, one no longer in the database, or an expired one.
func Token(r *web.Request) (*models.AccessToken, error) {
	secret := credential(r)
	if secret == "" {
		return nil, nil
	}

	token, err := model.Query[models.AccessToken]().WhereEq("token_hash", models.HashToken(secret)).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if token.Expired(date.Now(r)) {
		return nil, nil
	}

	return &token, nil
}

// User returns the customer the request's session belongs to, or nil for anyone
// else. It guards the account routes through auth.Via, and the handlers where an
// account is optional call it themselves.
func User(r *web.Request) (*models.User, error) {
	token, err := Token(r)
	if err != nil || token == nil {
		return nil, err
	}

	now := date.Now(r)
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) > freshness {
		if err := model.Update(r, token, db.Values{"last_used_at": now}); err != nil {
			return nil, err
		}
	}

	user, err := model.Find[models.User](r, token.UserID)

	return auth.Found(&user, err)
}

// credential reads the session the browser sent, unless the browser itself says
// another site is what asked for this. The API accepts form bodies, so without
// that check a page anywhere could post to it with the customer's cookie
// attached. SameSite already stops those requests; this also covers a browser
// too old to honour it.
func credential(r *web.Request) string {
	session, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	if elsewhere(r) {
		return ""
	}

	return session.Value
}

// elsewhere reports whether the browser marked this request as coming from
// another site, for a method that may change something. An empty header means a
// client that doesn't send it, such as a script or an old browser, and those
// can't be judged this way.
func elsewhere(r *web.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}

	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "same-site", "none":
		return false
	}

	return true
}
