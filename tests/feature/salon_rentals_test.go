package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/models"
	"app/tests"
)

func salonDress(t *testing.T, client *laraveltest.Client, units int64) models.SalonRentalItem {
	t.Helper()

	item := models.SalonRentalItem{
		Name: "Vestido rojo", Category: "Vestidos", Units: units, Active: true,
		Price: numeric.MustParse("200"), Deposit: numeric.MustParse("300"),
	}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	return item
}

func salonRentalOf(t *testing.T, client *laraveltest.Client, item models.SalonRentalItem) (models.SalonRental, error) {
	t.Helper()
	today := models.SalonToday(client.Context())

	return actions.ReserveSalonRental(client.Context(), actions.SalonRentalOrder{
		Name: "Carla", Phone: "70712345", Pickup: today, Due: today,
		Lines: []actions.SalonRentalChoice{{ItemID: item.ID, Quantity: 1}},
	})
}

func TestSalonRentalDoesNotPromiseTheSameUnitTwice(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	dress := salonDress(t, client, 1)
	today := models.SalonToday(client.Context())
	form := url.Values{
		"name": {"Lucía"}, "phone": {"71234567"}, "pickup_date": {today}, "due_date": {today},
		"lines[0][item_id]": {fmt.Sprint(dress.ID)}, "lines[0][quantity]": {"1"},
	}

	client.ActingAs(&admin).Post("/salon/rentals", form).AssertStatus(302)
	client.ActingAs(&admin).Post("/salon/rentals", form).AssertInvalid("lines")

	rental, err := model.Query[models.SalonRental]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "total del catálogo", rental.Total, "200")

	// Cancelada la primera, la pieza vuelve a estar libre.
	client.ActingAs(&admin).Post(fmt.Sprintf("/salon/rentals/%d/cancellation", rental.ID), url.Values{}).AssertStatus(302)
	client.ActingAs(&admin).Post("/salon/rentals", form).AssertStatus(302)
}

func TestSalonRentalDepositIsNotASaleExceptWhatIsKept(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	rental, err := salonRentalOf(t, client, salonDress(t, client, 1))
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/salon/rentals/%d", rental.ID)

	client.ActingAs(&admin).Post(base+"/delivery", url.Values{
		"amount": {"200"}, "method": {models.SalonCash},
		"deposit_amount": {"300"}, "deposit_method": {models.SalonCash},
	}).AssertStatus(302)

	client.ActingAs(&admin).Post(base+"/return", url.Values{"retained": {"400"}, "method": {models.SalonCash}}).AssertInvalid("retained")
	client.ActingAs(&admin).Post(base+"/return", url.Values{"retained": {"50"}, "method": {models.SalonCash}}).AssertInvalid("reason")
	client.ActingAs(&admin).Post(base+"/return", url.Values{
		"retained": {"50"}, "reason": {"mancha en la falda"}, "method": {models.SalonCash},
	}).AssertStatus(302)
	client.ActingAs(&admin).Post(base+"/return", url.Values{"method": {models.SalonCash}}).AssertStatus(409)

	today := models.SalonToday(client.Context())
	report, err := actions.SalonFinanceReport(client.Context(), today, today)
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "ventas", report.NetSales, "200")
	salonAmount(t, "retenido", report.RetainedRentals, "50")
	salonAmount(t, "utilidad", report.NetProfit, "250")
	salonAmount(t, "entró", report.CashIn, "500")
	salonAmount(t, "salió", report.CashOut, "250")
	salonAmount(t, "garantía recibida", report.DepositsIn, "300")
	salonAmount(t, "garantía devuelta", report.DepositsOut, "250")
}

func TestSalonRentalRefundOnlyAfterCancelling(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	rental, err := salonRentalOf(t, client, salonDress(t, client, 1))
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/salon/rentals/%d", rental.ID)
	refund := url.Values{"amount": {"60"}, "method": {models.SalonCash}, "note": {"cambió de planes"}}

	client.ActingAs(&admin).Post(base+"/payments", url.Values{"amount": {"100"}, "method": {models.SalonCash}}).AssertStatus(302)
	client.ActingAs(&admin).Post(base+"/refunds", refund).AssertStatus(409)
	client.ActingAs(&admin).Post(base+"/cancellation", url.Values{}).AssertStatus(302)
	client.ActingAs(&admin).Post(base+"/refunds", refund).AssertStatus(302)
	client.ActingAs(&admin).Post(base+"/refunds", refund).AssertInvalid("amount")

	today := models.SalonToday(client.Context())
	report, err := actions.SalonFinanceReport(client.Context(), today, today)
	if err != nil {
		t.Fatal(err)
	}
	salonAmount(t, "devuelto", report.Refunds, "60")
	salonAmount(t, "retenido", report.RetainedDeposits, "40")
	salonAmount(t, "sin venta", report.NetSales, "0")
}

func TestSalonRentalDoesNotDeliverAUnitThatIsStillOut(t *testing.T) {
	client := tests.New(t)
	salonAdmin(client)
	ctx := client.Context()
	dress := salonDress(t, client, 1)
	late, err := salonRentalOf(t, client, dress)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.DeliverSalonRental(ctx, &late, actions.SalonRentalMoney{}, actions.SalonRentalMoney{}); err != nil {
		t.Fatal(err)
	}
	// Se pasó de fecha: sigue ocupando la pieza hoy.
	if err := model.Update(ctx, &late, map[string]any{"pickup_date": "2000-01-01", "due_date": "2000-01-02"}); err != nil {
		t.Fatal(err)
	}
	if _, err := salonRentalOf(t, client, dress); err == nil {
		t.Fatal("la pieza sigue afuera")
	}
}

func TestSalonRentalCatalogIsOnlyForTheOwner(t *testing.T) {
	client := tests.New(t).WithoutRedirects()
	admin := salonAdmin(client)
	cashier := salonCashier(client)
	rental, err := salonRentalOf(t, client, salonDress(t, client, 2))
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&cashier).Get("/salon/rentals").AssertOK()
	client.ActingAs(&cashier).Get(fmt.Sprintf("/salon/rentals/%d", rental.ID)).AssertOK()
	client.ActingAs(&cashier).Get("/salon/rental-items").AssertForbidden()
	client.ActingAs(&admin).Post("/salon/rental-items", url.Values{
		"name": {"Corona"}, "category": {"Accesorios"}, "price": {"50"}, "deposit": {"0"}, "units": {"3"}, "active": {"on"},
	}).AssertRedirect("/salon/rental-items")
}
