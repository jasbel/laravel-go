package models

import "time"

// AccessTokenLifetime is how long a browser stays signed in to the storefront.
const AccessTokenLifetime = 90 * 24 * time.Hour

// AccessToken is how a browser proves it is a customer on the API, which has no
// session of its own. Only the hash is stored, so a leaked database hands out no
// working tokens.
type AccessToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// NewAccessToken names one browser's session and returns it with the secret that
// browser keeps. The secret is the same random text and hash an order's link uses.
func NewAccessToken(user *User, name string, now time.Time) (AccessToken, string) {
	token, hash := NewToken()

	return AccessToken{
		UserID:    user.ID,
		Name:      name,
		TokenHash: hash,
		ExpiresAt: now.Add(AccessTokenLifetime),
	}, token
}

func (t *AccessToken) Expired(now time.Time) bool {
	return !now.Before(t.ExpiresAt)
}
