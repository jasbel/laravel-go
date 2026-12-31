package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSalonOwnerSavesWhatEachStylistDoes(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User.State(factories.Admin))
	tint := salonService(client, "Tinte", 60, "200.00", "0")
	ana := salonStylist(client, "Ana", 9*60, 18*60)
	path := fmt.Sprintf("/salon/stylists/%d/services", ana.ID)

	client.ActingAs(&owner).Patch(path, url.Values{
		"services[0][service_id]":        {fmt.Sprint(tint.ID)},
		"services[0][commission_amount]": {"60"},
	}).AssertRedirect("/salon/stylists")

	client.AssertDatabaseHas("salon_stylist_services", map[string]any{"stylist_id": ana.ID, "service_id": tint.ID, "commission_amount": 60})

	client.ActingAs(&owner).Patch(path, url.Values{
		"services[0][service_id]":        {fmt.Sprint(tint.ID)},
		"services[0][commission_amount]": {"500"},
	})
	client.AssertDatabaseHas("salon_stylist_services", map[string]any{"commission_amount": 60})

	cashier := salonCashier(client)
	client.ActingAs(&cashier).Patch(path, url.Values{}).AssertForbidden()

	client.ActingAs(&owner).Patch(path, url.Values{}).AssertRedirect("/salon/stylists")
	client.AssertDatabaseCount("salon_stylist_services", 0)
}

func TestSalonCommissionDependsOnStylistAndService(t *testing.T) {
	client := tests.New(t)
	wedding := salonService(client, "Peinado de novia", 60, "1000.00", "0")
	ana := salonStylist(client, "Ana", 9*60, 18*60)
	maria := salonStylist(client, "María", 9*60, 18*60)
	rosa := salonStylist(client, "Rosa", 9*60, 18*60)
	salonTerms(t, client, ana, wedding, "30", "")
	salonTerms(t, client, maria, wedding, "", "250")
	salonTerms(t, client, rosa, wedding, "25", "")

	// La principal cobra su 30 % sobre 700 y la asistente su 25 % sobre 300.
	shared := salonWalkIn(t, client, "1000", actions.SalonCheckoutItem{
		ServiceID:  wedding.ID,
		StylistID:  ana.ID,
		Assistants: []actions.SalonAssistant{{StylistID: rosa.ID, Amount: numeric.MustParse("300")}},
	})
	salonAmount(t, "principal", shared.Items[0].CommissionAmount, "210")
	salonAmount(t, "asistente", shared.Items[1].CommissionAmount, "75")

	// Con monto fijo cada una cobra el suyo completo.
	flat := salonWalkIn(t, client, "1000", actions.SalonCheckoutItem{
		ServiceID:  wedding.ID,
		StylistID:  ana.ID,
		Assistants: []actions.SalonAssistant{{StylistID: maria.ID, Amount: numeric.MustParse("100")}},
	})
	salonAmount(t, "asistente con fijo", flat.Items[1].CommissionAmount, "250")
}

func TestSalonOnlyOffersStylistsWhoDoTheService(t *testing.T) {
	client := tests.New(t)
	tint := salonService(client, "Tinte", 60, "200.00", "0")
	nails := salonService(client, "Manicure", 60, "50.00", "0")
	ana := salonStylist(client, "Ana", 9*60, 11*60)
	rosa := salonStylist(client, "Rosa", 14*60, 16*60)
	salonTerms(t, client, rosa, nails, "50", "")

	available, err := actions.SalonAvailableSlots(client.Context(), actions.SalonSlotRequest{
		Date:       salonTomorrow(client),
		ServiceIDs: []int64{tint.ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(available.Slots) == 0 {
		t.Fatal("Ana no tiene lista, así que debía ofrecerse")
	}
	for _, slot := range available.Slots {
		if slot.StylistID != ana.ID {
			t.Fatalf("se ofreció a quien no hace tinte: %+v", slot)
		}
	}

	_, err = actions.RegisterSalonWalkIn(client.Context(), actions.SalonWalkIn{
		Name:     "Lola",
		Source:   models.SalonSourceWalkIn,
		Items:    []actions.SalonCheckoutItem{{ServiceID: tint.ID, StylistID: rosa.ID}},
		Payments: []actions.SalonCheckoutPayment{{Amount: numeric.MustParse("200"), Method: models.SalonCash}},
	})
	if err == nil {
		t.Fatal("la caja aceptó un tinte de Rosa, que no lo hace")
	}
}

// salonTerms anota en la lista de la especialista cómo gana por un servicio.
func salonTerms(t *testing.T, client interface{ Context() context.Context }, stylist models.SalonStylist, service models.SalonService, rate, amount string) {
	t.Helper()

	terms := models.SalonStylistService{StylistID: stylist.ID, ServiceID: service.ID}
	if rate != "" {
		value := numeric.MustParse(rate)
		terms.CommissionRate = &value
	}
	if amount != "" {
		value := numeric.MustParse(amount)
		terms.CommissionAmount = &value
	}
	if err := model.Create(client.Context(), &terms); err != nil {
		t.Fatal(err)
	}
}
