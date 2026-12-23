package checkout

import (
	"context"
	"log/slog"
	"strings"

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
//
// La ciudad es donde se entrega el pedido, así que es del pedido y no solo de
// la cuenta de quien compra.
type Customer struct {
	Name  string  `json:"name"`
	Phone string  `json:"phone"`
	City  string  `json:"city"`
	Email *string `json:"email" transform:"lowercase"`
}

func (c *Customer) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&c.Phone, rules.Required, rules.Phone).Label("el teléfono"),
		rule.Field(&c.City, rules.Required, rules.OneOf(models.Cities...)).Label("la ciudad"),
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

// Pack es una docena surtida, o la cuarta o la media de ella: el cliente
// reparte las unidades entre las tallas del producto. El precio no viaja en la
// petición, lo pone la API con la cuenta del comprador.
type Pack struct {
	ProductID int64  `json:"product_id"`
	Units     int64  `json:"units"`
	Sizes     []Item `json:"sizes"`
}

func (p *Pack) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Units, rules.Required, rules.OneOf(models.PackUnits...)).Label("el paquete").Invalid("Elige un paquete."),
		rule.Field(&p.Sizes, rules.Required, rules.Between(1, 20)).Label("las tallas del paquete"),
	)
}

type PlaceOrder struct {
	Customer         Customer `json:"customer"`
	Items            []Item   `json:"items"`
	Packs            []Pack   `json:"packs"`
	DeliveryOptionID *int64   `json:"delivery_option_id"`
	DeliveryNote     *string  `json:"delivery_note"`
	// Shop es el dominio de la tienda donde se compra: la de una marca solo
	// vende lo suyo.
	Shop string `json:"shop"`
}

func (f *PlaceOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Max(50)).Label("los productos"),
		rule.Field(&f.Packs, rule.Max(20)).Label("los paquetes"),
		rule.Field(&f.DeliveryNote, rules.MaxChars(500)).Label("la aclaración de entrega"),
		rule.Field(&f.Shop, rule.Max(120)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PlaceOrder]()
	if err != nil {
		return web.Fail(err)
	}

	if len(form.Items) == 0 && len(form.Packs) == 0 {
		return web.Invalid("items", "Tu carrito está vacío.")
	}

	shop, err := models.ShopFor(r, form.Shop)
	if err != nil {
		return web.Fail(err)
	}

	basket := actions.Basket{Lines: make([]actions.Line, len(form.Items)), Shop: shop}
	for i, item := range form.Items {
		basket.Lines[i] = actions.Line{VariantID: item.VariantID, Quantity: item.Quantity}
	}
	for _, pack := range form.Packs {
		sizes := make([]actions.Line, len(pack.Sizes))
		for i, size := range pack.Sizes {
			sizes[i] = actions.Line{VariantID: size.VariantID, Quantity: size.Quantity}
		}
		basket.Packs = append(basket.Packs, actions.Pack{ProductID: pack.ProductID, Units: pack.Units, Sizes: sizes})
	}

	option, err := resolveDeliveryOption(r, form.Customer.City, form.DeliveryOptionID)
	if err != nil {
		return web.Fail(err)
	}

	customer := actions.Customer{
		Name:         form.Customer.Name,
		Phone:        form.Customer.Phone,
		City:         &form.Customer.City,
		DeliveryNote: trimmed(form.DeliveryNote),
	}
	if option != nil {
		customer.DeliveryOptionID = &option.ID
		customer.DeliveryOptionName = &option.Name
		customer.DeliveryOptionDetail = option.Description
	}
	if form.Customer.Email != nil {
		customer.Email = *form.Customer.Email
	}

	// An account is optional: a visitor still buys with the form alone. When the
	// browser carries one, the order is the account's, and the carnet travels
	// with it for the invoice the store will issue later.
	//
	// La ciudad sale del formulario en los dos casos: el cliente puede estar de
	// viaje y recibir este pedido en una ciudad distinta a la de su cuenta.
	buyer, err := customerauth.User(r)
	if err != nil {
		return web.Fail(err)
	}
	if buyer != nil {
		customer.UserID = &buyer.ID
		customer.CI = buyer.CI
		if customer.Email == "" {
			customer.Email = buyer.Email
		}
	}

	order, token, err := actions.PlaceOrder(r, customer, basket)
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

func resolveDeliveryOption(ctx context.Context, city string, optionID *int64) (*models.DeliveryOption, error) {
	available, err := models.DeliveryOptionsForCity(ctx, city)
	if err != nil {
		return nil, err
	}
	if optionID == nil {
		if len(available) > 0 {
			return nil, rules.Fail("delivery_option_id", "Debes elegir una opción de entrega.")
		}

		return nil, nil
	}

	for i := range available {
		if available[i].ID == *optionID {
			return &available[i], nil
		}
	}

	return nil, rules.Fail("delivery_option_id", "Esa opción de entrega no está disponible para la ciudad elegida.")
}

func trimmed(value *string) *string {
	if value == nil {
		return nil
	}
	if clean := strings.TrimSpace(*value); clean != "" {
		return &clean
	}

	return nil
}
