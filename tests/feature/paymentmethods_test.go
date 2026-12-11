package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// methodView es una forma de pago como la lee la vitrina.
type methodView struct {
	ID          int64   `json:"id"`
	Kind        string  `json:"kind"`
	Label       string  `json:"label"`
	Bank        string  `json:"bank"`
	Holder      string  `json:"holder"`
	Document    *string `json:"document"`
	Account     *string `json:"account"`
	AccountKind *string `json:"account_kind"`
	ImageURL    *string `json:"image_url"`
	Note        *string `json:"note"`
}

func publicMethods(t *testing.T, client *laraveltest.Client) []methodView {
	t.Helper()

	return client.GetJSON("/api/payment-methods").AssertOK().JSON[struct {
		Methods []methodView `json:"methods"`
	}]().Methods
}

// bankAccount carga una cuenta bancaria desde el backoffice, como lo hace la tienda.
func bankAccount(client *laraveltest.Client, reviewer models.User, bank, account string) {
	client.ActingAs(&reviewer).Post("/paymentmethods", url.Values{
		"kind":         {"bank"},
		"bank":         {bank},
		"holder":       {"Hilo SRL"},
		"account":      {account},
		"account_kind": {models.AccountKinds[0]},
		"document":     {"1234567 LP"},
		"active":       {"on"},
	}).AssertRedirectToRoute("paymentmethods.index")
}

func TestTheStoreUploadsAQRThatStaysPublic(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	staff := admin(client)

	client.ActingAs(&staff).Upload("/paymentmethods", url.Values{
		"kind":   {"qr"},
		"bank":   {"Banco Económico"},
		"holder": {"Hilo SRL"},
		"note":   {"Pon el código de tu pedido en el detalle."},
		"active": {"on"},
	}, webtest.FakeImage("image", "qr.png", 320, 320)).AssertRedirectToRoute("paymentmethods.index")

	stored, err := model.Query[models.PaymentMethod]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.ImagePath == nil {
		t.Fatal("el QR se guardó sin imagen")
	}
	client.Disk("public").AssertExists(*stored.ImagePath)

	// Cualquiera que esté pagando ve el QR, sin cuenta y sin el token del pedido.
	methods := publicMethods(t, client)
	if len(methods) != 1 {
		t.Fatalf("la vitrina ve %d formas de pago, quiere 1", len(methods))
	}
	if methods[0].Kind != "qr" || methods[0].ImageURL == nil || !strings.Contains(*methods[0].ImageURL, *stored.ImagePath) {
		t.Errorf("forma de pago inesperada %+v", methods[0])
	}
	if methods[0].Label != "QR Banco Económico" || text(methods[0].Note) == "" {
		t.Errorf("la vitrina lee %+v", methods[0])
	}
}

func TestAQRNeedsItsImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	staff := admin(client)

	client.ActingAs(&staff).Post("/paymentmethods", url.Values{
		"kind":   {"qr"},
		"bank":   {"Banco Económico"},
		"holder": {"Hilo SRL"},
		"active": {"on"},
	}).AssertInvalid("image")
}

func TestABankAccountNeedsItsNumber(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)

	client.ActingAs(&staff).Post("/paymentmethods", url.Values{
		"kind":   {"bank"},
		"bank":   {"Banco Nacional"},
		"holder": {"Hilo SRL"},
		"active": {"on"},
	}).AssertInvalid("account")
}

func TestTheVitrinaOnlySeesActivePaymentMethods(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	bankAccount(client, staff, "Banco Nacional", "1234567890")

	stored, err := model.Query[models.PaymentMethod]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if methods := publicMethods(t, client); len(methods) != 1 || text(methods[0].Account) != "1234567890" {
		t.Fatalf("la vitrina ve %+v", methods)
	}

	client.ActingAs(&staff).Put(fmt.Sprintf("/paymentmethods/%d", stored.ID), url.Values{
		"kind":    {"bank"},
		"bank":    {"Banco Nacional"},
		"holder":  {"Hilo SRL"},
		"account": {"1234567890"},
	}).AssertRedirectToRoute("paymentmethods.index")

	if methods := publicMethods(t, client); len(methods) != 0 {
		t.Errorf("una cuenta oculta sigue a la vista: %+v", methods)
	}
}

// Saber a qué cuenta dice el cliente que pagó es por dónde empieza quien revisa
// el comprobante, así que viaja con el pago y se lee en el motivo de la revisión.
func TestAVoucherRemembersWhereTheCustomerPaid(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	staff := admin(client)
	bankAccount(client, staff, "Banco Nacional", "1234567890")
	order := orderedShirt(t, client)

	method, err := model.Query[models.PaymentMethod]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	sent := asCustomer(client, order).Upload(orderPath(order, "/voucher"), url.Values{
		"note":              {"Transferencia 998877"},
		"payment_method_id": {fmt.Sprint(method.ID)},
	}, voucherFile()).AssertCreated().JSON[paymentView]()

	if sent.Status != "review" {
		t.Fatalf("el comprobante dejó el pago en %s", sent.Status)
	}
	if reason := text(sent.ReviewReason); !strings.Contains(reason, "Banco Nacional 1234567890") {
		t.Errorf("el motivo de revisión no dice a dónde pagó: %q", reason)
	}

	payment := latestPayment(t, client, order.Order.ID)
	if payment.PaymentMethodID == nil || *payment.PaymentMethodID != method.ID {
		t.Errorf("el pago no recuerda la cuenta: %+v", payment.PaymentMethodID)
	}
}

func TestAVoucherRejectsAPaymentMethodThatIsNotOffered(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := orderedShirt(t, client)

	asCustomer(client, order).Upload(orderPath(order, "/voucher"), url.Values{
		"payment_method_id": {"404"},
	}, voucherFile()).AssertInvalid("payment_method_id")
}

// El comprobante sigue entrando sin elegir forma de pago: quien pagó por otro
// banco no tiene ninguna que marcar.
func TestAVoucherWithoutAPaymentMethodStillArrives(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	order := orderedShirt(t, client)

	sent := uploadVoucher(client, order, "Transferencia BNB 123456")
	if sent.Status != "review" {
		t.Fatalf("el comprobante dejó el pago en %s", sent.Status)
	}
	if payment := latestPayment(t, client, order.Order.ID); payment.PaymentMethodID != nil {
		t.Errorf("el pago inventó una forma de pago: %+v", payment.PaymentMethodID)
	}
}

func TestOnlyAdministratorsManagePaymentMethods(t *testing.T) {
	client := tests.New(t)
	staff := admin(client)
	bankAccount(client, staff, "Banco Nacional", "1234567890")

	stored, err := model.Query[models.PaymentMethod]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/paymentmethods").AssertRedirect("/login")
	client.Delete(fmt.Sprintf("/paymentmethods/%d", stored.ID)).AssertRedirect("/login")
}

// Borrar una forma de pago no puede borrar la historia de los pagos que la
// nombraron, así que el pago queda sin ella y el comprobante sigue ahí.
func TestDeletingAPaymentMethodKeepsThePaymentsThatUsedIt(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.FakeDisk("public"))
	staff := admin(client)
	bankAccount(client, staff, "Banco Nacional", "1234567890")
	order := orderedShirt(t, client)

	method, err := model.Query[models.PaymentMethod]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	asCustomer(client, order).Upload(orderPath(order, "/voucher"), url.Values{
		"payment_method_id": {fmt.Sprint(method.ID)},
	}, voucherFile()).AssertCreated()

	client.ActingAs(&staff).Delete(fmt.Sprintf("/paymentmethods/%d", method.ID)).AssertRedirectToRoute("paymentmethods.index")

	payment := latestPayment(t, client, order.Order.ID)
	if payment.Status != models.PaymentReview || !payment.HasVoucher() {
		t.Errorf("el pago quedó %+v", payment)
	}
	if payment.PaymentMethodID != nil {
		t.Errorf("el pago sigue apuntando a una cuenta borrada: %+v", payment.PaymentMethodID)
	}
}
