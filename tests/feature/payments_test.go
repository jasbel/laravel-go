package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

// orderedShirt sets up a product and an order for two units of it.
func orderedShirt(t *testing.T, client *laraveltest.Client) placedOrder {
	t.Helper()

	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "M")

	return placeOrder(client, actions.Line{VariantID: variants[0].ID, Quantity: 2})
}

func text(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func TestACustomerGetsASingleQRForAnOrder(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)

	first := requestQR(client, order)
	second := asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertOK().JSON[paymentView]()

	if first.ID != second.ID {
		t.Errorf("got QR %d then QR %d, want the same one", first.ID, second.ID)
	}
	if first.Status != "pending" || first.Amount != "200.00" || first.QRPayload == nil || first.ExpiresAt == nil {
		t.Errorf("unexpected QR %+v", first)
	}
	if left := first.ExpiresAt.Sub(client.Now()); left < 14*time.Minute || left > 16*time.Minute {
		t.Errorf("the QR expires in %s, want about 15 minutes", left)
	}
}

func TestAPaidChargeCompletesTheOrder(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)

	if view := viewOrder(client, order); view.Status != "pending" {
		t.Fatalf("the order is %s before anyone paid", view.Status)
	}

	payCharge(t, client, latestPayment(t, client, order.Order.ID), qr.Amount)

	view := viewOrder(client, order)
	if view.Status != "paid" || view.Payment == nil || view.Payment.Status != "paid" {
		t.Errorf("unexpected order page %+v", view)
	}
	if view.CanRequestQR || view.CanUploadVoucher {
		t.Error("a paid order still asks for a payment")
	}
	if stored := storedOrder(t, client, order.Order.ID); stored.PaidAt == nil {
		t.Error("the order has no paid_at")
	}
	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertConflict()
}

// A bank's callback names a charge but proves nothing: the order only moves
// once the acquirer itself reports the money.
func TestABankCallIsNoProofOfPayment(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)
	reference := strings.Split(*qr.QRPayload, "|")[1]

	client.PostJSON("/webhooks/qr", map[string]any{"reference": reference}).AssertOK().AssertJSONPath("status", "pending")
	if view := viewOrder(client, order); view.Status != "pending" {
		t.Fatalf("an unpaid charge completed the order: %s", view.Status)
	}

	payCharge(t, client, latestPayment(t, client, order.Order.ID), qr.Amount)
	client.PostJSON("/webhooks/qr", map[string]any{"reference": reference}).AssertOK().AssertJSONPath("status", "paid")
	if view := viewOrder(client, order); view.Status != "paid" {
		t.Errorf("the paid charge left the order %s", view.Status)
	}

	client.PostJSON("/webhooks/qr", map[string]any{"reference": "desconocido"}).AssertNotFound()
	client.PostJSON("/webhooks/qr", map[string]any{}).AssertUnprocessable()
}

func TestACheckForTheWrongAmountWaitsForAPerson(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	payCharge(t, client, latestPayment(t, client, order.Order.ID), "150.00")

	view := viewOrder(client, order)
	if view.Status != "pending" || view.Payment == nil || view.Payment.Status != "review" {
		t.Fatalf("unexpected order page %+v", view)
	}
	if reason := text(view.Payment.ReviewReason); !strings.Contains(reason, "150.00") || !strings.Contains(reason, "200.00") {
		t.Errorf("the review reason %q names neither amount", reason)
	}
	if view.CanRequestQR || view.CanUploadVoucher {
		t.Error("a payment under review still lets the customer pay again")
	}
	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertConflict()
	asCustomer(client, order).Upload(orderPath(order, "/voucher"), url.Values{"note": {"nota"}}, voucherFile()).AssertConflict()
}

func TestADeclinedChargeLetsTheCustomerTryAgain(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)
	declined := "Fondos insuficientes en la cuenta del cliente."

	sandbox := services.From(client.Context()).Sandbox
	if err := sandbox.Reject(*latestPayment(t, client, order.Order.ID).QRReference, declined); err != nil {
		t.Fatal(err)
	}

	view := viewOrder(client, order)
	if view.Status != "pending" || view.Payment == nil || view.Payment.Status != "rejected" {
		t.Fatalf("unexpected order page %+v", view)
	}
	if text(view.Payment.RejectionReason) != declined || !view.CanRequestQR {
		t.Errorf("unexpected declined payment %+v", view.Payment)
	}
	if again := requestQR(client, order); again.ID == qr.ID {
		t.Error("the customer got the declined QR again")
	}
}

func TestAQRExpiresAndCanBeReplaced(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)

	client.Travel(16 * time.Minute)

	view := viewOrder(client, order)
	if view.Payment == nil || view.Payment.Status != "expired" || !view.CanRequestQR {
		t.Fatalf("unexpected order page %+v", view)
	}
	if again := requestQR(client, order); again.ID == qr.ID {
		t.Error("the customer got the expired QR again")
	}
}

func TestAVoucherWaitsForAReviewer(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := orderedShirt(t, client)

	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")
	if voucher.Status != "review" || voucher.VoucherURL == nil || text(voucher.Note) != "Transferencia BNB 123456" {
		t.Fatalf("unexpected payment %+v", voucher)
	}

	payment := latestPayment(t, client, order.Order.ID)
	if !payment.HasVoucher() {
		t.Fatal("the payment has no voucher")
	}
	client.Disk("local").AssertExists(*payment.VoucherPath)

	asCustomer(client, order).GetJSON(*voucher.VoucherURL).AssertOK()
	client.GetJSON(*voucher.VoucherURL).AssertForbidden()

	asCustomer(client, order).Upload(orderPath(order, "/voucher"), nil, voucherFile()).AssertConflict()
	if view := viewOrder(client, order); view.Status != "pending" || view.CanUploadVoucher {
		t.Errorf("unexpected order page %+v", view)
	}
}

func TestAReviewerVerifiesAPayment(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := orderedShirt(t, client)
	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")
	reviewer := admin(client)
	verify := fmt.Sprintf("/payments/%d/verification", voucher.ID)

	client.ActingAs(&reviewer).Post(verify, nil).AssertRedirectToRoute("payments.show", "payment", voucher.ID)

	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid {
		t.Errorf("the order is %s after the review", stored.Status)
	}
	payment := latestPayment(t, client, order.Order.ID)
	if payment.ReviewedByID == nil || *payment.ReviewedByID != reviewer.ID || payment.PaidAt == nil {
		t.Errorf("the verification was not recorded: %+v", payment)
	}
	if view := viewOrder(client, order); view.Status != "paid" {
		t.Errorf("the customer still sees the order %s", view.Status)
	}

	client.ActingAs(&reviewer).Post(verify, nil).AssertConflict()
}

// Casi ningún cliente tiene correo, así que este aviso es el único que alguien
// recibe cuando entra una venta: sin él la tienda tendría que mirar el
// backoffice para enterarse.
func TestAPaidOrderTellsTheStore(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.Env(map[string]string{
		"ADMIN_EMAIL": "tienda@example.com",
	}))
	emails := mailtest.New(client)
	order := orderedShirt(t, client)
	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")
	reviewer := admin(client)

	client.ActingAs(&reviewer).Post(fmt.Sprintf("/payments/%d/verification", voucher.ID), nil).AssertRedirectToRoute("payments.show", "payment", voucher.ID)

	var sold mails.OrderSold
	emails.AssertQueued(func(m mails.OrderSold, email mail.QueuedEmail) bool {
		sold = m

		return m.Order.ID == order.Order.ID && email.HasTo("tienda@example.com")
	})

	// mailtest atrapa el correo antes de armarlo, así que la plantilla se
	// renderiza aquí a mano: un error en ella solo saldría en producción.
	rendered, err := mail.Render(client.Context(), sold)
	if err != nil {
		t.Fatal(err)
	}
	// El aviso sirve para escribirle al cliente, así que lleva su chat y la
	// ciudad donde hay que entregarle.
	for _, want := range []string{"https://wa.me/59170712345", "La Paz", sold.Order.Code()} {
		if !strings.Contains(rendered.HTML, want) {
			t.Errorf("el aviso de venta no menciona %q", want)
		}
	}
}

// Sin ADMIN_EMAIL no hay a dónde mandar el aviso, y eso no debe romper el pago.
func TestAPaidOrderWithoutAnAdminEmailSendsNothing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	emails := mailtest.New(client)
	order := orderedShirt(t, client)
	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")
	reviewer := admin(client)

	client.ActingAs(&reviewer).Post(fmt.Sprintf("/payments/%d/verification", voucher.ID), nil).AssertRedirectToRoute("payments.show", "payment", voucher.ID)

	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid {
		t.Errorf("the order is %s after the review", stored.Status)
	}
	emails.AssertQueuedTimes[mails.OrderSold](0)
}

func TestAReviewerRejectsAPayment(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := orderedShirt(t, client)
	voucher := uploadVoucher(client, order, "Transferencia BNB 123456")
	reviewer := admin(client)

	client.ActingAs(&reviewer).Post(fmt.Sprintf("/payments/%d/rejection", voucher.ID), url.Values{"reason": {"No figura el depósito"}}).
		AssertRedirectToRoute("payments.index")

	view := viewOrder(client, order)
	if view.Status != "pending" || view.Payment == nil || view.Payment.Status != "rejected" || !view.CanRequestQR {
		t.Fatalf("unexpected order page %+v", view)
	}
	if text(view.Payment.RejectionReason) != "No figura el depósito" {
		t.Errorf("the customer reads %q", text(view.Payment.RejectionReason))
	}
	requestQR(client, order)
}

func TestOnlyAdministratorsReviewPayments(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post(fmt.Sprintf("/payments/%d/verification", qr.ID), nil).AssertForbidden()
	client.Get(fmt.Sprintf("/payments/%d", qr.ID)).AssertRedirect("/login")
}

func TestSweepCancelsOrdersNobodyPaid(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORDER_ABANDON_MINUTES": "30"}))
	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "M")
	abandoned := placeOrder(client, actions.Line{VariantID: variants[0].ID, Quantity: 2})
	claimed := placeOrder(client, actions.Line{VariantID: variants[0].ID, Quantity: 1})
	uploadVoucher(client, claimed, "Transferencia BNB 123456")

	client.Travel(31 * time.Minute)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}

	abandonedOrder := storedOrder(t, client, abandoned.Order.ID)
	if abandonedOrder.Status != models.OrderCancelled || abandonedOrder.CancelledAt == nil {
		t.Errorf("the abandoned order is %s", abandonedOrder.Status)
	}
	if stored := storedOrder(t, client, claimed.Order.ID); stored.Status != models.OrderPending {
		t.Errorf("an order under review was %s", stored.Status)
	}
	variant, err := model.Find[models.ProductVariant](client.Context(), variants[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if variant.Stock != 4 {
		t.Errorf("got stock %d, want 4: the cancelled order did not give its units back", variant.Stock)
	}
}

func TestSweepAsksTheBankAboutChargesTheCustomerLeftBehind(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)

	payCharge(t, client, latestPayment(t, client, order.Order.ID), qr.Amount)
	client.Travel(16 * time.Minute)

	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}
	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid {
		t.Errorf("a charge the bank collected left the order %s", stored.Status)
	}
}

// Un QR vencido hace días ya no lo puede pagar nadie: seguir preguntando por él
// cada minuto solo acumula llamadas al banco.
func TestSweepStopsAskingAboutLongExpiredCharges(t *testing.T) {
	client := tests.New(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)

	client.Travel(16 * time.Minute)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.Travel(73 * time.Hour)
	payCharge(t, client, latestPayment(t, client, order.Order.ID), qr.Amount)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}

	if payment := latestPayment(t, client, order.Order.ID); payment.Status != models.PaymentExpired {
		t.Errorf("the sweep asked about an old charge and left it %s", payment.Status)
	}
}

func TestALatePaymentForACancelledOrderWaitsForAPerson(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ORDER_ABANDON_MINUTES": "30"}))
	order := orderedShirt(t, client)
	qr := requestQR(client, order)

	client.Travel(31 * time.Minute)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}
	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderCancelled {
		t.Fatalf("the order is %s", stored.Status)
	}

	payCharge(t, client, latestPayment(t, client, order.Order.ID), qr.Amount)
	if err := actions.Sweep(client.Context()); err != nil {
		t.Fatal(err)
	}

	payment := latestPayment(t, client, order.Order.ID)
	if payment.Status != models.PaymentReview || payment.ReviewReason == nil {
		t.Errorf("money for a cancelled order should wait for a person, got %+v", payment)
	}
}
