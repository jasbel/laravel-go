package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}

func TestAdministratorsCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := admin(client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/").
		AssertAuthenticatedAs(&user)

	client.Get("/").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.email", user.Email)
}

func TestAWrongPasswordIsSentBackToTheForm(t *testing.T) {
	client := tests.New(t)
	user := admin(client)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertGuest()
}

func TestOnlyAdministratorsUseTheBackoffice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/products").AssertForbidden()
}

func TestCustomersCannotLogInToTheBackoffice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertGuest()
}

func TestACustomerStuckInTheBackofficeCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()
}
