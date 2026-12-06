package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsAdmin         bool       `json:"is_admin" db:"is_admin"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// ManageStore allows the actions of the backoffice, which only administrators use.
func ManageStore() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin {
			return auth.Deny("Solo los administradores pueden usar el panel.")
		}

		return nil
	}
}
