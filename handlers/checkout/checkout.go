package checkout

import (
	"log/slog"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/customerauth"
	"app/models"
	"app/rules"
	"app/storefront"
)

// Customer is who the storefront says is buying. The phone is the one piece
// that identifies them: most customers of the store have no email, and reach
// the store through WhatsApp.
type Customer struct {
	Name  string  `json:"name"`
	Phone string  `json:"phone"`
	Email *string `json:"email" transform:"lowercase"`
}

func (c *Customer) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&c.Phone, rules.Required, rules.Phone).Label("el teléfono"),
		rule.Field(&c.Email, rules.Email).Label("el correo"),
	)
}

type Item struct {
	VariantID int64 `json:"variant_id"`
	Quantity  int64 `json:"quantity"`
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.Quantity, rules.Required, rules.Between(1, 99)).Label("la cantidad").Invalid("Escribe un número entero."),
	)
}

type PlaceOrder struct {
	Customer Customer `json:"customer"`
	Items    []Item   `json:"items"`
}

func (f *PlaceOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rules.Required, rules.Between(1, 50)).Label("los productos"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PlaceOrder]()
	if err != nil {
		return web.Fail(err)
	}

	lines := make([]actions.Line, len(form.Items))
	for i, item := range form.Items {
		lines[i] = actions.Line{VariantID: item.VariantID, Quantity: item.Quantity}
	}

	customer := actions.Customer{
		Name:  form.Customer.Name,
		Phone: form.Customer.Phone,
	}
	if form.Customer.Email != nil {
		customer.Email = *form.Customer.Email
	}

	// An account is optional: a visitor still buys with the form alone. When the
	// browser carries one, the order is the account's, and the carnet and the
	// city travel with it for the invoice the store will issue later.
	buyer, err := customerauth.User(r)
	if err != nil {
		return web.Fail(err)
	}
	if buyer != nil {
		customer.UserID = &buyer.ID
		customer.CI = buyer.CI
		customer.City = buyer.City
		if customer.Email == "" {
			customer.Email = buyer.Email
		}
	}

	order, token, err := actions.PlaceOrder(r, customer, lines)
	if err != nil {
		return web.Fail(err)
	}

	if err := loadOrder(r, &order); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"order": storefront.NewOrder(r, order), "token": token})
}

// Show answers the payment page's polling with the order's current state, after
// asking the bank about a payment the customer may have just completed.
func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Sync(r, &order); err != nil {
		slog.WarnContext(r, "The payment page could not reach the QR acquirer.", "order_id", order.ID, "error", err)
	}
	if err := loadOrder(r, &order); err != nil {
		return web.Fail(err)
	}

	return web.JSON(storefront.NewOrder(r, order))
}

// loadOrder reads everything the payment page shows about an order.
func loadOrder(r *web.Request, order *models.Order) error {
	if err := model.LoadQuery(r, order, "items.product.images", models.ImagesInOrder); err != nil {
		return err
	}
	if err := model.Load(r, order, "items.product.category"); err != nil {
		return err
	}

	return model.Load(r, order, "payments")
}
