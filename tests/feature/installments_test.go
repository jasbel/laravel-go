package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// is compara un monto con lo que se espera de él, sin mirar su escala: la base
// devuelve 120.00 como 120.
func is(amount numeric.Decimal, want string) bool {
	return amount.Equal(numeric.MustParse(want))
}

// recordInstallment anota un abono cobrado en mano, como la tienda lo hace en
// el backoffice cuando el cliente le paga una parte.
func recordInstallment(t *testing.T, client *laraveltest.Client, user models.User, orderID int64, amount string) {
	t.Helper()

	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/payments", orderID), url.Values{"amount": {amount}}).
		AssertRedirectToRoute("orders.show", "order", orderID)
}

// askDeposit pone el anticipo mínimo que la tienda pide para reservar.
func askDeposit(t *testing.T, client *laraveltest.Client, user models.User, percent string) {
	t.Helper()

	client.ActingAs(&user).Patch("/settings", url.Values{"min_deposit_percent": {percent}}).
		AssertRedirectToRoute("settings.index")
}

// Los clientes de la tienda pagan por partes: el pedido sigue pendiente, con su
// saldo, hasta que los abonos cubren el total.
func TestACustomerPaysAnOrderInInstallments(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)

	first := requestInstallmentQR(client, order, "50.00")
	if first.Amount != "50.00" {
		t.Fatalf("el QR cobra %s, no el abono pedido", first.Amount)
	}
	payCharge(t, client, latestPayment(t, client, order.Order.ID), "50.00")

	view := viewOrder(client, order)
	if view.Status != "pending" || view.Paid != "50.00" || view.Balance != "150.00" {
		t.Fatalf("después del primer abono: %+v", view)
	}
	if !view.CanRequestQR || !view.CanUploadVoucher {
		t.Error("un pedido con saldo no deja seguir abonando")
	}
	if len(view.Payments) != 1 || view.Payments[0].Status != "paid" {
		t.Errorf("el histórico de abonos es %+v", view.Payments)
	}

	// El resto del saldo, que por omisión es lo que el QR cobra.
	second := requestQR(client, order)
	if second.Amount != "150.00" {
		t.Fatalf("el segundo QR cobra %s, no el saldo", second.Amount)
	}
	payCharge(t, client, latestPayment(t, client, order.Order.ID), "150.00")

	view = viewOrder(client, order)
	if view.Status != "paid" || view.Balance != "0.00" || view.Paid != "200.00" {
		t.Fatalf("con el saldo cubierto: %+v", view)
	}
	if view.CanRequestQR || view.CanUploadVoucher {
		t.Error("un pedido pagado sigue pidiendo plata")
	}
	if stored := storedOrder(t, client, order.Order.ID); stored.PaidAt == nil {
		t.Error("el pedido quedó pagado sin fecha de pago")
	}
}

func TestAnInstallmentCannotExceedTheBalance(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)

	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), map[string]any{"amount": "300.00"}).
		AssertUnprocessable().AssertJSONPath("errors.amount.0", "Del pedido PED-000001 solo falta Bs 200.00.")
	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), map[string]any{"amount": "0"}).AssertUnprocessable()

	if payments, err := model.Query[models.Payment]().WhereEq("order_id", order.Order.ID).Count(client.Context()); err != nil || payments != 0 {
		t.Errorf("un abono imposible dejó %d pagos (err %v)", payments, err)
	}
}

// El anticipo que la tienda pide para reservar: el primer abono tiene que
// cubrirlo, y los siguientes son libres.
func TestTheStoreAsksForAMinimumDeposit(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	askDeposit(t, client, user, "50")

	order := orderedShirt(t, client)
	if view := viewOrder(client, order); view.MinPayment != "100.00" {
		t.Fatalf("el pedido pide un anticipo de %s", view.MinPayment)
	}

	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), map[string]any{"amount": "30.00"}).
		AssertUnprocessable().AssertJSONPath("errors.amount.0", "El primer abono de este pedido es de Bs 100.00 o más.")

	first := requestInstallmentQR(client, order, "100.00")
	payCharge(t, client, latestPayment(t, client, order.Order.ID), first.Amount)

	view := viewOrder(client, order)
	if view.MinPayment != "0.00" {
		t.Errorf("el anticipo sigue pedido con Bs %s abonados", view.Paid)
	}
	requestInstallmentQR(client, order, "20.00")
}

// Un pedido con plata encima no se abandona: es una deuda que la tienda cobra,
// y su stock ya salió del inventario.
func TestTheSweepKeepsAnOrderWithAnInstallment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORDER_ABANDON_MINUTES": "30"}))
	user := admin(client)
	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "M")
	order := placeOrder(client, actions.Line{VariantID: variants[0].ID, Quantity: 2})
	recordInstallment(t, client, user, order.Order.ID, "40.00")

	client.Travel(31 * time.Minute)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}

	stored := storedOrder(t, client, order.Order.ID)
	if stored.Status != models.OrderPending || !stored.HasDebt() {
		t.Errorf("el pedido abonado quedó %s", stored.Status)
	}
	variant, err := model.Find[models.ProductVariant](client.Context(), variants[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if variant.Stock != 3 {
		t.Errorf("el stock volvió a %d: el pedido abonado se canceló", variant.Stock)
	}
}

// El cliente dice un monto y el comprobante muestra otro: quien revisa anota el
// que de verdad llegó.
func TestAReviewerCorrectsTheAmountOfAVoucher(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := orderedShirt(t, client)
	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")
	reviewer := admin(client)

	client.ActingAs(&reviewer).Post(fmt.Sprintf("/payments/%d/verification", voucher.ID), url.Values{"amount": {"120.00"}}).
		AssertRedirectToRoute("payments.show", "payment", voucher.ID)

	stored := storedOrder(t, client, order.Order.ID)
	if stored.Status != models.OrderPending || !is(stored.PaidAmount, "120") || !is(stored.Balance(), "80") {
		t.Fatalf("el pedido quedó %s con Bs %s abonados", stored.Status, stored.PaidAmount)
	}
	if payment := latestPayment(t, client, order.Order.ID); !is(payment.Amount, "120") || payment.Status != models.PaymentPaid {
		t.Errorf("el abono corregido es %+v", payment)
	}
}

// La tienda cobra en mano, en el viaje, así que anota ella misma el abono.
func TestTheStoreRecordsAnInstallmentByHand(t *testing.T) {
	client := tests.New(t)
	user := admin(client)
	order := orderedShirt(t, client)

	recordInstallment(t, client, user, order.Order.ID, "80.00")

	payment := latestPayment(t, client, order.Order.ID)
	if payment.Kind != models.PaymentManual || payment.Status != models.PaymentPaid || payment.PaidAt == nil {
		t.Fatalf("el abono en mano es %+v", payment)
	}
	if payment.ReviewedByID == nil || *payment.ReviewedByID != user.ID {
		t.Errorf("el abono no quedó a nombre de quien lo cobró: %+v", payment.ReviewedByID)
	}
	if stored := storedOrder(t, client, order.Order.ID); !is(stored.Balance(), "120") {
		t.Errorf("el saldo es Bs %s", stored.Balance())
	}

	// Un abono mayor al saldo es un error de tipeo, no un cobro.
	client.ActingAs(&user).Post(fmt.Sprintf("/orders/%d/payments", order.Order.ID), url.Values{"amount": {"500.00"}}).
		AssertInvalid("amount")

	recordInstallment(t, client, user, order.Order.ID, "120.00")
	stored := storedOrder(t, client, order.Order.ID)
	if stored.Status != models.OrderPaid || !stored.IsSettled() {
		t.Errorf("el pedido quedó %s con el saldo cubierto", stored.Status)
	}
}
