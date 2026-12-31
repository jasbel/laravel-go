package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSalonCashierNeverSeesNorSetsCommissions(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User.State(factories.Admin))
	cashier := salonCashier(client)
	tint := salonService(client, "Tinte", 60, "200.00", "0")
	ana := salonStylist(client, "Ana", 9*60, 18*60)
	salonTerms(t, client, ana, tint, "", "60")

	// Lo que la cajera intente poner no cuenta: manda lo acordado.
	client.ActingAs(&cashier).Post("/salon/walkins", url.Values{
		"name":                        {"Lola"},
		"source":                      {models.SalonSourceWalkIn},
		"items[0][service_id]":        {fmt.Sprint(tint.ID)},
		"items[0][stylist_id]":        {fmt.Sprint(ana.ID)},
		"items[0][commission_amount]": {"199"},
		"payments[0][method]":         {models.SalonCash},
		"payments[0][amount]":         {"200"},
	}).AssertRedirect("/salon/walkins")
	appointment := lastWalkIn(t, client)
	salonAmount(t, "comisión", appointment.Items[0].CommissionAmount, "60")

	pages := []string{
		"/salon/walkins",
		"/salon/agenda",
		fmt.Sprintf("/salon/appointments/%d", appointment.ID),
		"/salon/products",
	}
	for _, page := range pages {
		body := client.ActingAs(&cashier).Get(page).AssertOK().Body
		for _, key := range []string{"commission_rate", "commission_amount", "commission_fixed", "model_commission", "commission_value"} {
			if strings.Contains(body, key) {
				t.Errorf("%s le muestra %s a la cajera", page, key)
			}
		}
	}

	body := client.ActingAs(&owner).Get(pages[2]).AssertOK().Body
	if !strings.Contains(body, "commission_amount") {
		t.Error("la administradora dejó de ver las comisiones")
	}
}
