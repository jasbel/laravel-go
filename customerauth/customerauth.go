// Package customerauth authenticates the storefront's customers on the API,
// which has no session of its own: every browser sends the bearer token it
// received when it signed in.
package customerauth

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// freshness is how stale last_used_at may get before a request writes it again,
// so browsing the catalog signed in doesn't update a row on every call.
const freshness = time.Hour

// Token returns the access token the request carries, or nil when it carries
// none, one no longer in the database, or an expired one.
func Token(r *web.Request) (*models.AccessToken, error) {
	bearer := r.BearerToken()
	if bearer == "" {
		return nil, nil
	}

	token, err := model.Query[models.AccessToken]().WhereEq("token_hash", models.HashToken(bearer)).First(r)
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

// User returns the customer the request's bearer token belongs to, or nil for
// anyone else. It guards the account routes through auth.Via, and the handlers
// where an account is optional call it themselves.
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
