// Package perfumecheckout registra pedidos exclusivos de perfumería: exige
// entrega personal en las ciudades habilitadas (Cochabamba), soporta acuerdos
// de rebaja por código/enlace y permite elegir pago contra entrega o QR previo.
package perfumecheckout

import (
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
		rule.Field(&i.VariantID, rules.Required, rules.AtLeast(1)).Label("el perfume"),
		rule.Field(&i.Quantity, rules.Required, rules.Between(1, 50)).Label("la cantidad").Invalid("Escribe un número entero."),
	)
}

type PlacePerfumeOrder struct {
	Customer         Customer           `json:"customer"`
	Items            []Item             `json:"items"`
	AgreementKey     *string            `json:"agreement"`
	PaymentMode      models.PaymentMode `json:"payment_mode"`
	DeliveryOptionID *int64             `json:"delivery_option_id"`
	DeliveryNote     *string            `json:"delivery_note"`
}

func (f *PlacePerfumeOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Max(50)).Label("los perfumes"),
		rule.Field(&f.AgreementKey, rules.MaxChars(80)).Label("el acuerdo"),
		rule.Field(&f.PaymentMode, rule.In(models.PaymentMode(""), models.PaymentModePrepaid, models.PaymentModeOnDelivery)).Label("la forma de pago"),
		rule.Field(&f.DeliveryNote, rules.MaxChars(500)).Label("la aclaración de entrega"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PlacePerfumeOrder]()
	if err != nil {
		return web.Fail(err)
	}

	hasAgreement := form.AgreementKey != nil && strings.TrimSpace(*form.AgreementKey) != ""
	if len(form.Items) == 0 && !hasAgreement {
		return web.Invalid("items", "Tu carrito de perfumes está vacío.")
	}

	lines := make([]actions.Line, len(form.Items))
	for i, item := range form.Items {
		lines[i] = actions.Line{VariantID: item.VariantID, Quantity: item.Quantity}
	}

	customer := actions.Customer{
		Name:         strings.TrimSpace(form.Customer.Name),
		Phone:        form.Customer.Phone,
		City:         &form.Customer.City,
		DeliveryNote: trimmed(form.DeliveryNote),
	}
	if form.DeliveryOptionID != nil {
		option, err := model.Find[models.DeliveryOption](r, *form.DeliveryOptionID)
		if err == nil {
			customer.DeliveryOptionID = &option.ID
			customer.DeliveryOptionName = &option.Name
			customer.DeliveryOptionDetail = option.Description
		} else {
			customer.DeliveryOptionID = form.DeliveryOptionID
		}
	}
	if form.Customer.Email != nil {
		customer.Email = *form.Customer.Email
	}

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

	order, token, err := actions.PlacePerfumeOrder(r, actions.PerfumeCheckout{
		Customer:     customer,
		Lines:        lines,
		AgreementKey: form.AgreementKey,
		PaymentMode:  form.PaymentMode,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := loadOrder(r, &order); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"order": storefront.NewOrder(r, order), "token": token})
}

func loadOrder(r *web.Request, order *models.Order) error {
	if err := model.LoadQuery(r, order, "items.product.images", models.ImagesInOrder); err != nil {
		return err
	}
	if err := model.Load(r, order, "items.product.category"); err != nil {
		return err
	}

	return model.Load(r, order, "payments")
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
