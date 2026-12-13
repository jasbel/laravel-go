package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
)

func admin(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.Admin))
}

// namedProduct creates an active product with the given name, without variants.
func namedProduct(client *laraveltest.Client, category models.Category, name, price string) models.Product {
	return client.Create(factories.Product.For("category", category), func(p *models.Product) {
		p.Name = name
		p.Price = numeric.MustParse(price)
	})
}

// product creates an active product that costs price, with one variant per size holding stock units.
func product(client *laraveltest.Client, category models.Category, price string, stock int64, sizes ...string) (models.Product, []models.ProductVariant) {
	created := namedProduct(client, category, "Camisa de prueba "+client.Faker().Word(), price)

	variants := client.CreateMany(len(sizes), factories.ProductVariant.Sequence(func(_ *factory.Faker, v *models.ProductVariant, i int) {
		v.ProductID = created.ID
		v.Size = sizes[i]
	}), func(v *models.ProductVariant) {
		v.Stock = stock
	})

	return created, variants
}

func size(variants []models.ProductVariant, name string) models.ProductVariant {
	for _, variant := range variants {
		if variant.Size == name {
			return variant
		}
	}

	panic("no variant of size " + name)
}

type placedOrder struct {
	Order struct {
		ID int64 `json:"id"`
	} `json:"order"`
	Token string `json:"token"`
}

// placeOrder goes through the checkout as a customer does.
func placeOrder(client *laraveltest.Client, lines ...actions.Line) placedOrder {
	return placeOrderFor(client, "Ana@Example.com", lines...)
}

// placeOrderFor buys under one address, which is what links a guest order to an
// account once that address is verified.
func placeOrderFor(client *laraveltest.Client, email string, lines ...actions.Line) placedOrder {
	return checkout(client, map[string]any{"name": "Ana Pérez", "phone": "70712345", "email": email}, lines...)
}

// deliveryOptionFor devuelve la primera opción de entrega activa para la ciudad dada.
func deliveryOptionFor(client *laraveltest.Client, city string) models.DeliveryOption {
	options, err := models.DeliveryOptionsForCity(client.Context(), city)
	if err != nil {
		panic(err)
	}
	if len(options) == 0 {
		panic("no delivery option for " + city)
	}

	return options[0]
}

// checkout posts the checkout form as the storefront sends it.
func checkout(client *laraveltest.Client, customer map[string]any, lines ...actions.Line) placedOrder {
	items := make([]map[string]any, len(lines))
	for i, line := range lines {
		items[i] = map[string]any{"variant_id": line.VariantID, "quantity": line.Quantity}
	}

	// La ciudad y la opción de entrega se le piden a todo el que compra, así que
	// un test al que no le importan igual manda valores válidos.
	if _, chosen := customer["city"]; !chosen {
		customer["city"] = models.Cities[0]
	}
	city, _ := customer["city"].(string)
	option := deliveryOptionFor(client, city)

	return client.PostJSON("/api/orders", map[string]any{
		"customer":           customer,
		"items":              items,
		"delivery_option_id": option.ID,
	}).AssertCreated().JSON[placedOrder]()
}

// shirt is a product with five units of one size, for the tests that only need
// something to buy.
func shirt(client *laraveltest.Client) models.ProductVariant {
	category := client.Create(factories.Category)
	_, variants := product(client, category, "100.00", 5, "M")

	return variants[0]
}

type accountView struct {
	Name     string  `json:"name"`
	LastName *string `json:"last_name"`
	Email    string  `json:"email"`
	Verified bool    `json:"verified"`
	Phone    *string `json:"phone"`
	City     *string `json:"city"`
	CI       *string `json:"ci"`
}

// registration is what the storefront's form sends, with whatever the caller changes.
func registration(email string, change ...func(map[string]any)) map[string]any {
	form := map[string]any{
		"name":                  "Ana",
		"last_name":             "Pérez",
		"email":                 email,
		"phone":                 "70712345",
		"city":                  models.Cities[0],
		"ci":                    "7654321",
		"password":              "contraseña-larga",
		"password_confirmation": "contraseña-larga",
	}
	for _, apply := range change {
		apply(form)
	}

	return form
}

// register opens an account through the API, as the storefront does. The session
// stays in the client's cookie jar, which is what a browser does with it.
func register(client *laraveltest.Client, email string) accountView {
	return client.PostJSON("/api/account", registration(email)).AssertCreated().JSON[accountView]()
}

// customer opens an account in a browser of its own, which is how one test has
// two customers at once: each browser keeps the session it was given.
func customer(client *laraveltest.Client, email, ci string) *laraveltest.Client {
	browser := client.NewBrowser()
	browser.PostJSON("/api/account", registration(email, func(form map[string]any) {
		form["ci"] = ci
	})).AssertCreated()

	return browser
}

func storedUser(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}

type paymentView struct {
	ID              int64      `json:"id"`
	Status          string     `json:"status"`
	Amount          string     `json:"amount"`
	QRPayload       *string    `json:"qr_payload"`
	ExpiresAt       *time.Time `json:"expires_at"`
	VoucherURL      *string    `json:"voucher_url"`
	Note            *string    `json:"note"`
	ReviewReason    *string    `json:"review_reason"`
	RejectionReason *string    `json:"rejection_reason"`
}

type orderView struct {
	ID               int64         `json:"id"`
	Status           string        `json:"status"`
	Kind             string        `json:"kind"`
	Total            string        `json:"total"`
	Paid             string        `json:"paid"`
	Balance          string        `json:"balance"`
	MinPayment       string        `json:"min_payment"`
	CanRequestQR     bool          `json:"can_request_qr"`
	CanUploadVoucher bool          `json:"can_upload_voucher"`
	Payment          *paymentView  `json:"payment"`
	Payments         []paymentView `json:"payments"`
}

func orderPath(order placedOrder, suffix string) string {
	return "/api/orders/" + strconv.FormatInt(order.Order.ID, 10) + suffix
}

func asCustomer(client *laraveltest.Client, order placedOrder) *laraveltest.Client {
	return client.WithHeader("X-Order-Token", order.Token)
}

func viewOrder(client *laraveltest.Client, order placedOrder) orderView {
	return asCustomer(client, order).GetJSON(orderPath(order, "")).AssertOK().JSON[orderView]()
}

func requestQR(client *laraveltest.Client, order placedOrder) paymentView {
	return asCustomer(client, order).PostJSON(orderPath(order, "/qr"), nil).AssertSuccessful().JSON[paymentView]()
}

// requestInstallmentQR pide el QR de un abono, que es como paga el cliente que
// cubre su pedido por partes.
func requestInstallmentQR(client *laraveltest.Client, order placedOrder, amount string) paymentView {
	return asCustomer(client, order).PostJSON(orderPath(order, "/qr"), map[string]any{"amount": amount}).
		AssertSuccessful().JSON[paymentView]()
}

func image(name string) webtest.File {
	return webtest.FakeImage("images", name, 64, 64)
}

func voucherFile() webtest.File {
	return webtest.FakeImage("voucher", "comprobante.png", 320, 480)
}

func uploadVoucher(client *laraveltest.Client, order placedOrder, note string) paymentView {
	return asCustomer(client, order).Upload(orderPath(order, "/voucher"), url.Values{"note": {note}}, voucherFile()).
		AssertCreated().JSON[paymentView]()
}

func latestPayment(t *testing.T, client *laraveltest.Client, orderID int64) models.Payment {
	t.Helper()

	payment, err := model.Query[models.Payment]().WhereEq("order_id", orderID).Latest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return payment
}

// payCharge makes the sandbox bank report that the customer paid the QR, with the amount it says.
func payCharge(t *testing.T, client *laraveltest.Client, payment models.Payment, amount string) {
	t.Helper()

	if err := services.From(client.Context()).Sandbox.Pay(*payment.QRReference, numeric.MustParse(amount)); err != nil {
		t.Fatal(err)
	}
}

func storedOrder(t *testing.T, client *laraveltest.Client, orderID int64) models.Order {
	t.Helper()

	order, err := model.Find[models.Order](client.Context(), orderID)
	if err != nil {
		t.Fatal(err)
	}

	return order
}
