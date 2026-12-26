package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const salonSite = "http://mariel.test"

func salonHostClient(t *testing.T) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"SALON_HOST": "mariel.test"}))
}

func TestTheSalonWorksOnItsOwnHost(t *testing.T) {
	client := salonHostClient(t)
	cashier := salonCashier(client)

	client.ActingAs(&cashier).Get(salonSite+"/salon/walkins").
		AssertOK().
		AssertInertia("Salon/WalkIns/Index").
		AssertProp("salonHost", true)
}

func TestSalonAccountsAreSentToTheSalonHost(t *testing.T) {
	client := salonHostClient(t)

	for _, user := range []models.User{salonCashier(client), salonAdmin(client)} {
		client.ActingAs(&user).WithoutRedirects().Get("/salon/agenda?date=2026-12-26").
			AssertRedirect(salonSite + "/salon/agenda?date=2026-12-26")
	}
}

func TestTheSalonHostOpensOnTheSalonPanel(t *testing.T) {
	client := salonHostClient(t)
	owner := admin(client)

	client.ActingAs(&owner).WithoutRedirects().Get(salonSite + "/").AssertRedirect("/salon")
}

func TestOtherSectionsStayOutOfTheSalonHost(t *testing.T) {
	client := salonHostClient(t)
	perfumes := client.Create(factories.User.State(factories.PerfumeAdmin))
	owner := admin(client)

	client.ActingAs(&perfumes).Get(salonSite + "/perfumes").AssertForbidden()
	client.ActingAs(&owner).Get("/products").AssertOK().AssertProp("salonHost", false)
}

func TestLoginRefusesAccountsOnTheWrongHost(t *testing.T) {
	client := salonHostClient(t)
	cashier := salonCashier(client)
	perfumes := client.Create(factories.User.State(factories.PerfumeAdmin))

	client.From("/login").Post("/login", url.Values{"email": {cashier.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()

	client.From(salonSite+"/login").Post(salonSite+"/login", url.Values{"email": {perfumes.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()

	client.Post(salonSite+"/login", url.Values{"email": {cashier.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&cashier)
}

func TestWithoutASalonHostEveryoneSharesThePanel(t *testing.T) {
	client := tests.New(t)
	cashier := salonCashier(client)

	client.ActingAs(&cashier).Get("/salon/walkins").AssertOK().AssertProp("salonHost", false)
}
