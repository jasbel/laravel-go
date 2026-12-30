package feature_test

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/acquirer"
	"app/actions"
	"app/models"
	"app/services"
	"app/tests"
)

// Las credenciales del banco falseado. La llave AES mide 32 caracteres, como
// la que entrega el Banco Económico.
const (
	banecoKey      = "01234567890123456789012345678901"
	banecoUser     = "tienda-hilo"
	banecoPassword = "secreto-del-banco"
	banecoAccount  = "4041234567"
	banecoSecret   = "secreto-del-aviso"
	banecoQRID     = "QR-0000001"
	banecoImage    = "iVBORw0KGgoAAAANSUhEUg=="
)

// fakeBaneco es el banco falseado: concede el token, genera los QR, e informa el estado que la prueba le ponga.
type fakeBaneco struct {
	*httpclienttest.Fake
	code      int
	collected string
	failure   string
	// paid es la lista de QR cobrados del día, y refusesCancel el banco que no anula.
	paid          []map[string]any
	refusesCancel bool
	refusesLogin  bool
	// currency es la moneda en que pagaron, generated cuántos QR entregó, y
	// revoked cuántas consultas rechaza por un token que ya no sirve.
	currency  string
	generated int
	revoked   int
	// single manda el pago de statusQR como un objeto y no como una lista.
	single bool
}

// fails es el banco que contesta 200 pero con un error dentro.
func (b *fakeBaneco) fails(message string) {
	b.failure = message
}

func (b *fakeBaneco) collects(amount string) {
	b.code = 1
	b.collected = amount
}

// collectsNothing es el QR que el banco marca como cobrado sin ningún pago detrás.
func (b *fakeBaneco) collectsNothing() {
	b.code = 1
	b.collected = ""
}

func (b *fakeBaneco) annuls() {
	b.code = 9
	b.collected = ""
}

func (b *fakeBaneco) reported() map[string]any {
	if b.failure != "" {
		return map[string]any{"responseCode": 1, "message": b.failure}
	}

	reported := map[string]any{"statusQrCode": b.code, "responseCode": 0, "message": ""}
	if b.collected != "" {
		payment := map[string]any{
			"amount":      b.collected,
			"currency":    b.currency,
			"paymentDate": "2026-12-10",
			"paymentTime": "10:30:00",
		}
		if b.single {
			reported["payment"] = payment
		} else {
			reported["payment"] = []map[string]any{payment}
		}
	}

	return reported
}

// banecoStore arranca la tienda con el Banco Económico como adquirente y el
// banco falseado, así que ninguna prueba toca la red.
func banecoStore(t *testing.T) (*laraveltest.Client, *fakeBaneco) {
	t.Helper()

	client := tests.New(t, laraveltest.Env(map[string]string{
		"QR_PROVIDER":        "baneco",
		"QR_BANECO_BASE_URL": "https://gateway.baneco.test",
		"QR_BANECO_USERNAME": banecoUser,
		"QR_BANECO_PASSWORD": banecoPassword,
		"QR_BANECO_ACCOUNT":  banecoAccount,
		"QR_BANECO_AES_KEY":  banecoKey,
		"QR_BANECO_BRANCH":   "001",
		"QR_WEBHOOK_SECRET":  banecoSecret,
	}))

	bank := &fakeBaneco{currency: "BOB"}
	bank.Fake = httpclienttest.New(client).
		Respond("gateway.baneco.test/api/authentication/authenticate", httpclienttest.AnswerFunc(
			func(*httpclienttest.Request) httpclienttest.Answer {
				if bank.refusesLogin {
					return httpclienttest.JSON(map[string]any{"responseCode": 1, "message": "Credenciales de autenticación no valida"})
				}

				return httpclienttest.JSON(map[string]any{"token": "token-del-banco"})
			},
		)).
		Respond("gateway.baneco.test/api/qrsimple/generateQR", httpclienttest.AnswerFunc(
			func(*httpclienttest.Request) httpclienttest.Answer {
				bank.generated++

				// El primero es banecoQRID.
				return httpclienttest.JSON(map[string]any{
					"qrId":    fmt.Sprintf("QR-%07d", bank.generated),
					"qrImage": banecoImage,
				})
			},
		)).
		Respond("gateway.baneco.test/api/qrsimple/v2/statusQR/*", httpclienttest.AnswerFunc(
			func(*httpclienttest.Request) httpclienttest.Answer {
				if bank.revoked > 0 {
					bank.revoked--

					return httpclienttest.Status(http.StatusUnauthorized)
				}

				return httpclienttest.JSON(bank.reported())
			},
		)).
		Respond("gateway.baneco.test/api/qrsimple/cancelQR", httpclienttest.AnswerFunc(
			func(*httpclienttest.Request) httpclienttest.Answer {
				if bank.refusesCancel {
					return httpclienttest.JSON(map[string]any{"responseCode": 1, "message": "QR pagado"})
				}

				return httpclienttest.JSON(map[string]any{"responseCode": 0, "message": ""})
			},
		)).
		Respond("gateway.baneco.test/api/qrsimple/v2/paidQR/*", httpclienttest.AnswerFunc(
			func(*httpclienttest.Request) httpclienttest.Answer {
				return httpclienttest.JSON(map[string]any{"paymentList": bank.paid, "responseCode": 0})
			},
		)).
		Respond("gateway.baneco.test/api/accounts/queryMovements", httpclienttest.JSON(map[string]any{
			"responseCode":  0,
			"accountHeader": map[string]any{"currency": "BOB", "balance": 203.56, "balanceAvailable": 203.56},
			"accountDetailList": []map[string]any{{
				"transactionId": 1017849241, "date": "2026-10-01", "time": "22:03:53",
				"amount": 3.2, "description": "CREDITO ACH QR", "clienteNote": "VENTA CS000005",
			}},
		})).
		PreventStrayRequests()

	return client, bank
}

type banecoGenerated struct {
	TransactionID string          `json:"transactionId"`
	AccountCredit string          `json:"accountCredit"`
	Currency      string          `json:"currency"`
	Amount        numeric.Decimal `json:"amount"`
	Description   string          `json:"description"`
	DueDate       string          `json:"dueDate"`
	SingleUse     bool            `json:"singleUse"`
	ModifyAmount  bool            `json:"modifyAmount"`
	BranchCode    string          `json:"branchCode"`
}

// askedFor devuelve la llamada que el banco recibió en esa ruta.
func askedFor(t *testing.T, bank *fakeBaneco, path string) *httpclienttest.Request {
	t.Helper()

	for _, sent := range bank.Sent() {
		if strings.Contains(sent.URL, path) {
			return sent
		}
	}
	t.Fatalf("el banco nunca recibió una llamada a %s", path)

	return nil
}

// decrypted deshace el AES-256-CBC con el que viajan los campos sensibles,
// para comprobar que el banco recibe lo que la tienda configuró.
func decrypted(t *testing.T, value string) string {
	t.Helper()

	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		t.Fatalf("el campo cifrado no es base64: %v", err)
	}
	if len(raw) <= aes.BlockSize || len(raw)%aes.BlockSize != 0 {
		t.Fatalf("el campo cifrado mide %d bytes", len(raw))
	}

	block, err := aes.NewCipher([]byte(banecoKey))
	if err != nil {
		t.Fatal(err)
	}

	plain := make([]byte, len(raw)-aes.BlockSize)
	cipher.NewCBCDecrypter(block, raw[:aes.BlockSize]).CryptBlocks(plain, raw[aes.BlockSize:])

	padding := int(plain[len(plain)-1])
	if padding <= 0 || padding > aes.BlockSize || padding > len(plain) {
		t.Fatalf("el relleno PKCS#7 dice %d bytes de %d", padding, len(plain))
	}

	return string(plain[:len(plain)-padding])
}

// bankNotice es el aviso tal como lo publica el banco: el cobro va dentro de
// "payment".
func bankNotice() map[string]any {
	return map[string]any{"payment": map[string]any{
		"qrId":          banecoQRID,
		"transactionId": "3161056",
		"currency":      "BOB",
		"amount":        200,
	}}
}

// notify avisa del cobro como lo hace el banco: lleva el secreto en la URL,
// porque no manda ninguna cabecera nuestra.
func notify(client *laraveltest.Client, path string) *webtest.Response {
	return client.PostJSON(path, bankNotice())
}

func TestBanecoGeneratesTheQRTheCustomerScans(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)

	qr := requestQR(client, order)

	if qr.QRPayload == nil || *qr.QRPayload != "data:image/png;base64,"+banecoImage {
		t.Errorf("el cliente recibió el QR %v", qr.QRPayload)
	}
	if reference := latestPayment(t, client, order.Order.ID).QRReference; reference == nil || *reference != banecoQRID {
		t.Errorf("el pago guardó la referencia %v, se esperaba %s", reference, banecoQRID)
	}

	sent := askedFor(t, bank, "/api/qrsimple/generateQR")
	if !sent.HasHeader("Authorization", "Bearer token-del-banco") {
		t.Error("la generación del QR no llevó el token del banco")
	}

	generated, err := sent.JSON[banecoGenerated]()
	if err != nil {
		t.Fatal(err)
	}
	if code := storedOrder(t, client, order.Order.ID).Code(); generated.TransactionID != code {
		t.Errorf("el banco recibió la transacción %q, se esperaba %q", generated.TransactionID, code)
	}
	if !generated.Amount.Equal(numeric.MustParse("200.00")) || generated.Currency != "BOB" {
		t.Errorf("el banco recibió %s %s", generated.Amount, generated.Currency)
	}
	if !generated.SingleUse || generated.ModifyAmount {
		t.Errorf("un cobro de un pedido es de un solo uso y de monto fijo: %+v", generated)
	}
	if generated.DueDate != models.SalonDate(*qr.ExpiresAt) || generated.BranchCode != "001" {
		t.Errorf("el banco recibió el vencimiento %q y la sucursal %q", generated.DueDate, generated.BranchCode)
	}
}

func TestBanecoEncryptsTheCredentialsItSends(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)

	requestQR(client, order)

	login := askedFor(t, bank, "/api/authentication/authenticate").Data()
	if login["userName"] != banecoUser {
		t.Errorf("el banco recibió el usuario %v", login["userName"])
	}
	password, _ := login["password"].(string)
	if password == banecoPassword {
		t.Fatal("la contraseña viajó en claro")
	}
	if got := decrypted(t, password); got != banecoPassword {
		t.Errorf("la contraseña cifrada descifra a %q", got)
	}

	generated, err := askedFor(t, bank, "/api/qrsimple/generateQR").JSON[banecoGenerated]()
	if err != nil {
		t.Fatal(err)
	}
	if generated.AccountCredit == banecoAccount {
		t.Fatal("la cuenta de la tienda viajó en claro")
	}
	if got := decrypted(t, generated.AccountCredit); got != banecoAccount {
		t.Errorf("la cuenta cifrada descifra a %q", got)
	}
}

// El token se guarda en caché, así que un segundo cobro no vuelve a iniciar
// sesión: el banco bloquea al usuario de la API si se abusa de su login.
func TestBanecoReusesItsToken(t *testing.T) {
	client, bank := banecoStore(t)
	first := orderedShirt(t, client)
	second := orderedShirt(t, client)

	requestQR(client, first)
	requestQR(client, second)

	logins := 0
	for _, sent := range bank.Sent() {
		if strings.Contains(sent.URL, "/api/authentication/authenticate") {
			logins++
		}
	}
	if logins != 1 {
		t.Errorf("la tienda inició sesión %d veces, se esperaba 1", logins)
	}
}

func TestBanecoCompletesTheOrderOnceTheBankReportsThePayment(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "pending")
	if view := viewOrder(client, order); view.Status != "pending" {
		t.Fatalf("un aviso sin dinero detrás dejó el pedido %s", view.Status)
	}

	bank.collects("200.00")
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "paid")

	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid || stored.PaidAt == nil {
		t.Errorf("el pedido quedó %s", stored.Status)
	}
	if view := viewOrder(client, order); view.CanRequestQR || view.CanUploadVoucher {
		t.Error("un pedido pagado sigue pidiendo un pago")
	}
}

func TestBanecoSendsAShortPaymentToAReview(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	bank.collects("150.00")
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "review")

	view := viewOrder(client, order)
	if view.Status != "pending" || view.Payment == nil || view.Payment.Status != "review" {
		t.Fatalf("página del pedido inesperada %+v", view)
	}
	if reason := text(view.Payment.ReviewReason); !strings.Contains(reason, "150.00") || !strings.Contains(reason, "200.00") {
		t.Errorf("el motivo de la revisión %q no nombra ninguno de los dos montos", reason)
	}
}

// Un QR que el banco marca cobrado sin decir cuánto cobró no completa el
// pedido por su cuenta: lo resuelve una persona.
func TestBanecoPaidQRWithoutAPaymentWaitsForAPerson(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	bank.collectsNothing()
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "review")

	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPending {
		t.Errorf("el pedido quedó %s sin que nadie revisara el cobro", stored.Status)
	}
}

func TestBanecoAnnulledQRLetsTheCustomerTryAgain(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	qr := requestQR(client, order)

	bank.annuls()
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "rejected")

	view := viewOrder(client, order)
	if view.Status != "pending" || view.Payment == nil || view.Payment.Status != "rejected" || !view.CanRequestQR {
		t.Fatalf("página del pedido inesperada %+v", view)
	}
	if reason := text(view.Payment.RejectionReason); reason == "" {
		t.Error("el cliente no lee ningún motivo del rechazo")
	}
	if again := requestQR(client, order); again.ID == qr.ID {
		t.Error("el cliente recibió de vuelta el QR anulado")
	}
}

func TestBanecoWebhookNeedsTheSecret(t *testing.T) {
	client, _ := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	notify(client, "/webhooks/qr").AssertForbidden()
	notify(client, "/webhooks/qr/otro-secreto").AssertForbidden()
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK()
	client.WithHeader("X-QR-Webhook-Secret", banecoSecret).
		PostJSON("/webhooks/qr", bankNotice()).AssertOK()
}

// El banco reintenta el aviso hasta que le contestan en su formato.
func TestBanecoWebhookAnswersInTheBanksFormat(t *testing.T) {
	client, _ := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	notify(client, "/webhooks/qr/"+banecoSecret).
		AssertOK().
		AssertJSONPath("responseCode", 0).
		AssertJSONPath("message", "")
}

// Un error del banco no es un cobro pendiente: el aviso falla y el banco vuelve
// a mandarlo.
func TestBanecoStatusErrorIsNotAPendingPayment(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	bank.fails("servicio no disponible")

	notify(client, "/webhooks/qr/"+banecoSecret).AssertInternalServerError()
}

func (b *fakeBaneco) lists(amount string) {
	b.paid = []map[string]any{{
		"qrId": banecoQRID, "amount": amount, "currency": "BOB",
		"paymentDate": "2026-12-10T00:00:00", "paymentTime": "10:30:00", "senderName": "PEDRO PEREZ",
	}}
}

func TestBanecoAnnulsTheQRWhenTheOrderIsCancelled(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	stored := storedOrder(t, client, order.Order.ID)
	if err := actions.CancelOrder(client.Context(), &stored); err != nil {
		t.Fatal(err)
	}

	sent := askedFor(t, bank, "/api/qrsimple/cancelQR")
	if sent.Method != http.MethodDelete || sent.Data()["qrId"] != banecoQRID {
		t.Errorf("se anuló con %s %v", sent.Method, sent.Data())
	}
}

func TestBanecoMoneyForACancelledOrderWaitsForAPerson(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.refusesCancel = true

	stored := storedOrder(t, client, order.Order.ID)
	if err := actions.CancelOrder(client.Context(), &stored); err != nil {
		t.Fatal(err)
	}
	bank.collects("200.00")
	bank.lists("200.00")
	if err := actions.ReconcileBank(client.Context()); err != nil {
		t.Fatal(err)
	}

	if payment := latestPayment(t, client, order.Order.ID); payment.Status != models.PaymentReview {
		t.Errorf("el pago quedó %s", payment.Status)
	}
}

func TestBanecoPaidListCreditsAVoucherTheBankCollected(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.refusesCancel = true
	uploadVoucher(client, order, "123")

	bank.lists(latestPayment(t, client, order.Order.ID).Amount.String())
	if err := actions.ReconcileBank(client.Context()); err != nil {
		t.Fatal(err)
	}

	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid {
		t.Errorf("el pedido quedó %s", stored.Status)
	}
}

func TestOnlyTheOwnerSeesTheBankAccount(t *testing.T) {
	client, bank := banecoStore(t)
	bank.lists("200.00")

	boss := admin(client)
	owner := client.ActingAs(&boss)
	owner.Get("/bank/payments?date=2026-12-10").AssertOK()
	owner.Get("/bank/movements").AssertOK()

	for _, scope := range []string{models.AdminScopeApparel, models.AdminScopeSalon} {
		limited := admin(client)
		limited.AdminScope = &scope
		if err := model.Save(client.Context(), &limited); err != nil {
			t.Fatal(err)
		}
		client.ActingAs(&limited).Get("/bank/movements").AssertForbidden()
		client.ActingAs(&limited).Get("/bank/payments").AssertForbidden()
	}
}

func TestTheOwnerCancelsAQRFromTheList(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	payment := latestPayment(t, client, order.Order.ID)

	boss := admin(client)
	owner := client.ActingAs(&boss)
	owner.Get("/bank/qrs").AssertOK()

	path := fmt.Sprintf("/bank/qrs/%d/cancellation", payment.ID)
	bank.refusesCancel = true
	owner.PostJSON(path, nil).AssertConflict()
	if latestPayment(t, client, order.Order.ID).QRCancelledAt != nil {
		t.Fatal("quedó anulado aunque el banco se negó")
	}

	bank.refusesCancel = false
	owner.PostJSON(path, nil)
	if latestPayment(t, client, order.Order.ID).QRCancelledAt == nil {
		t.Fatal("el QR no quedó anulado")
	}
}

// requests cuenta las llamadas que el banco recibió en esa ruta.
func (b *fakeBaneco) requests(path string) int {
	count := 0
	for _, sent := range b.Sent() {
		if strings.Contains(sent.URL, path) {
			count++
		}
	}

	return count
}

// El aviso, el barrido y la página del cliente leen el pago a la vez.
func TestBanecoCreditsAnInstallmentOnce(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestInstallmentQR(client, order, "120")
	first := latestPayment(t, client, order.Order.ID)
	second := first

	bank.collects("120.00")
	for _, payment := range []*models.Payment{&first, &second} {
		if err := actions.Reconcile(client.Context(), payment); err != nil {
			t.Fatal(err)
		}
	}

	stored := storedOrder(t, client, order.Order.ID)
	if !stored.PaidAmount.Equal(numeric.MustParse("120.00")) || stored.Status != models.OrderPending {
		t.Errorf("el pedido quedó %s con %s abonados", stored.Status, stored.PaidAmount)
	}
}

func TestBanecoPaidPaymentStaysPaidWhenTwoAskAtOnce(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	first := latestPayment(t, client, order.Order.ID)
	second := first

	bank.collects("200.00")
	for _, payment := range []*models.Payment{&first, &second} {
		if err := actions.Reconcile(client.Context(), payment); err != nil {
			t.Fatal(err)
		}
	}

	if payment := latestPayment(t, client, order.Order.ID); payment.Status != models.PaymentPaid || second.Status != models.PaymentPaid {
		t.Errorf("el pago quedó %s, y el segundo lo leyó %s", payment.Status, second.Status)
	}
}

func TestBanecoLatePaymentIsCreditedInsteadOfAnotherQR(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	client.Travel(20 * time.Minute)
	viewOrder(client, order)

	bank.collects("200.00")
	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertConflict()

	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid {
		t.Errorf("el pedido quedó %s", stored.Status)
	}
}

func TestBanecoGivesNoNewQRWhileTheOldOneIsPayable(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	client.Travel(20 * time.Minute)
	viewOrder(client, order)

	bank.refusesCancel = true
	asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertConflict()
	if asked := bank.requests("generateQR"); asked != 1 {
		t.Errorf("la tienda pidió %d QR", asked)
	}

	// Al día siguiente el banco ya no cobra el viejo, aunque no lo anule.
	client.Travel(24 * time.Hour)
	requestQR(client, order)
}

func TestBanecoRejectionOfCollectedMoneyIsFinal(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.collects("150.00")
	bank.lists("150.00")
	notify(client, "/webhooks/qr/"+banecoSecret).AssertJSONPath("status", "review")

	boss := admin(client)
	payment := latestPayment(t, client, order.Order.ID)
	if err := actions.RejectPayment(client.Context(), &payment, &boss, "Se devolvió"); err != nil {
		t.Fatal(err)
	}
	if err := actions.ReconcileBank(client.Context()); err != nil {
		t.Fatal(err)
	}

	if payment := latestPayment(t, client, order.Order.ID); payment.Status != models.PaymentRejected {
		t.Errorf("el pago quedó %s", payment.Status)
	}
}

// Quien rechazó no sabía que el banco lo iba a cobrar: se le avisa una vez.
func TestBanecoMoneyAfterARejectionIsReviewedOnce(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.lists("200.00")
	boss := admin(client)

	for _, want := range []models.PaymentStatus{models.PaymentReview, models.PaymentRejected} {
		payment := latestPayment(t, client, order.Order.ID)
		if err := actions.RejectPayment(client.Context(), &payment, &boss, "No llegó"); err != nil {
			t.Fatal(err)
		}
		if err := actions.ReconcileBank(client.Context()); err != nil {
			t.Fatal(err)
		}
		if got := latestPayment(t, client, order.Order.ID).Status; got != want {
			t.Fatalf("el pago quedó %s, se esperaba %s", got, want)
		}
	}
}

func TestBanecoStopsLoggingInAfterARefusal(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	bank.refusesLogin = true

	for range 3 {
		asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertInternalServerError()
	}
	if logins := bank.requests("authenticate"); logins != 1 {
		t.Errorf("la tienda intentó entrar %d veces", logins)
	}

	bank.refusesLogin = false
	client.Travel(16 * time.Minute)
	requestQR(client, order)
}

func TestBanecoOverpaymentWaitsForAPerson(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.refusesCancel = true

	stored := storedOrder(t, client, order.Order.ID)
	boss := admin(client)
	if _, err := actions.RecordPayment(client.Context(), &stored, numeric.MustParse("150"), nil, nil, &boss); err != nil {
		t.Fatal(err)
	}
	bank.collects("200.00")
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "review")

	if paid := storedOrder(t, client, order.Order.ID).PaidAmount; !paid.Equal(numeric.MustParse("150.00")) {
		t.Errorf("el pedido quedó con %s abonados", paid)
	}
}

func TestBanecoVoucherAnnulsAnExpiredQR(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	client.Travel(20 * time.Minute)
	viewOrder(client, order)

	uploadVoucher(client, order, "123")

	if bank.requests("cancelQR") != 1 {
		t.Error("el QR vencido sigue pagable después del comprobante")
	}
}

func TestBanecoRenewsATokenTheBankRevoked(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	bank.collects("200.00")
	bank.revoked = 1
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "paid")

	if logins := bank.requests("authenticate"); logins != 2 {
		t.Errorf("la tienda entró %d veces, se esperaban 2", logins)
	}
}

func TestBanecoPaymentInAnotherCurrencyWaitsForAPerson(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	bank.currency = "USD"
	bank.collects("200.00")
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "review")
}

func TestTheQRListLeavesTheImagesOut(t *testing.T) {
	client, _ := banecoStore(t)
	requestQR(client, orderedShirt(t, client))

	boss := admin(client)
	client.ActingAs(&boss).Get("/bank/qrs").AssertOK().AssertSee(banecoQRID).AssertDontSee(banecoImage)
}

// Confirmar sin corregir el monto tampoco puede acreditar más que el saldo.
func TestVerifyingCannotCreditMoreThanTheBalance(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.refusesCancel = true

	stored := storedOrder(t, client, order.Order.ID)
	boss := admin(client)
	if _, err := actions.RecordPayment(client.Context(), &stored, numeric.MustParse("150"), nil, nil, &boss); err != nil {
		t.Fatal(err)
	}

	payment, err := model.Query[models.Payment]().WhereEq("qr_reference", banecoQRID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.VerifyPayment(client.Context(), &payment, &boss, nil); err == nil {
		t.Error("se acreditaron 200 sobre un saldo de 50")
	}
}

// Sin un banco de verdad, producción arranca pero no entrega QR falsos.
func TestProductionNeverCollectsWithTheSandbox(t *testing.T) {
	for _, vars := range []map[string]string{
		{"APP_ENV": "production"},
		{"APP_ENV": "production", "QR_PROVIDER": "sandbox"},
		{"APP_ENV": "production", "QR_PROVIDER": "banecoo"},
	} {
		if built := services.New(config.NewEnv(vars), nil); built.QR != nil || built.Sandbox != nil {
			t.Errorf("con %v la tienda cobraría con %T", vars, built.QR)
		}
	}

	if services.New(config.NewEnv(map[string]string{"APP_ENV": "production", "QR_PROVIDER": "baneco"}), nil).QR == nil {
		t.Error("la tienda no cobra con el banco configurado")
	}
}

// El documento del banco describe el pago de statusQR como un objeto.
func TestBanecoReadsAPaymentSentAsAnObject(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)

	bank.single = true
	bank.collects("200.00")
	notify(client, "/webhooks/qr/"+banecoSecret).AssertOK().AssertJSONPath("status", "paid")
}

// Sin sucursal configurada no viaja un branchCode vacío.
func TestBanecoLeavesOutAMissingBranch(t *testing.T) {
	client, bank := banecoStore(t)
	services.From(client.Context()).QR.(*acquirer.Baneco).Branch = ""
	requestQR(client, orderedShirt(t, client))

	if _, sent := askedFor(t, bank, "/api/qrsimple/generateQR").Data()["branchCode"]; sent {
		t.Error("el banco recibió un branchCode vacío")
	}
}

// Quien confirma a mano un QR que el cliente todavía puede pagar lo anula,
// para que un cobro posterior no entre sin dejar rastro.
func TestVerifyingByHandAnnulsTheLiveQR(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	payment := latestPayment(t, client, order.Order.ID)
	boss := admin(client)

	if err := actions.VerifyPayment(client.Context(), &payment, &boss, nil); err != nil {
		t.Fatal(err)
	}

	if bank.requests("cancelQR") != 1 {
		t.Error("el QR sigue pagable en el banco")
	}
	if stored := latestPayment(t, client, order.Order.ID); stored.Status != models.PaymentPaid || stored.QRCancelledAt == nil {
		t.Errorf("el pago quedó %s, anulado %v", stored.Status, stored.QRCancelledAt)
	}
}

func TestRejectingByHandAnnulsTheLiveQR(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	payment := latestPayment(t, client, order.Order.ID)
	boss := admin(client)

	if err := actions.RejectPayment(client.Context(), &payment, &boss, "No llegó"); err != nil {
		t.Fatal(err)
	}

	if stored := latestPayment(t, client, order.Order.ID); stored.Status != models.PaymentRejected || stored.QRCancelledAt == nil {
		t.Errorf("el pago quedó %s, anulado %v", stored.Status, stored.QRCancelledAt)
	}
	if bank.requests("cancelQR") != 1 {
		t.Error("el QR sigue pagable en el banco")
	}
}

// Si el banco no anula el QR, puede que ya esté cobrado: nadie lo decide a ciegas.
func TestNoDecisionByHandWhileTheBankKeepsTheQR(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	payment := latestPayment(t, client, order.Order.ID)
	boss := admin(client)
	bank.refusesCancel = true

	if err := actions.VerifyPayment(client.Context(), &payment, &boss, nil); err == nil {
		t.Fatal("se confirmó un QR que el banco no quiso anular")
	}
	if stored := storedOrder(t, client, order.Order.ID); !stored.PaidAmount.IsZero() {
		t.Errorf("el pedido quedó con %s abonados", stored.PaidAmount)
	}
}

// Abrir la lista de cobros no acredita nada; conciliar el día sí.
func TestTheOwnerReconcilesADayOnPurpose(t *testing.T) {
	client, bank := banecoStore(t)
	order := orderedShirt(t, client)
	requestQR(client, order)
	bank.refusesCancel = true
	uploadVoucher(client, order, "123")
	bank.lists(latestPayment(t, client, order.Order.ID).Amount.String())

	boss := admin(client)
	owner := client.ActingAs(&boss)
	owner.Get("/bank/payments?date=2026-12-10").AssertOK().
		AssertProp("totals.0.currency", "BOB").
		AssertProp("totals.0.count", 1)
	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPending {
		t.Fatalf("mirar la lista dejó el pedido %s", stored.Status)
	}

	owner.PostJSON("/bank/reconciliations", map[string]any{"date": "2026-12-10"}).AssertRedirect("/bank/payments?date=2026-12-10")
	if stored := storedOrder(t, client, order.Order.ID); stored.Status != models.OrderPaid {
		t.Errorf("la conciliación dejó el pedido %s", stored.Status)
	}
}
