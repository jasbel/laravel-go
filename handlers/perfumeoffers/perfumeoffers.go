// Package perfumeoffers recibe las propuestas de rebaja que envían los clientes
// desde la vitrina y expone los acuerdos por código o enlace secreto.
package perfumeoffers

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/customerauth"
	"app/models"
	"app/rules"
	"app/storefront"
)

type OfferForm struct {
	ProductID     int64           `json:"product_id"`
	VariantID     *int64          `json:"variant_id"`
	Quantity      int64           `json:"quantity"`
	ProposedTotal numeric.Decimal `json:"proposed_total"`
	CustomerName  string          `json:"customer_name"`
	CustomerPhone string          `json:"customer_phone"`
	Note          *string         `json:"note"`
}

func (f *OfferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rules.Required, rules.AtLeast(1)).Label("el perfume"),
		rule.Field(&f.Quantity, rules.Required, rules.Between(1, 50)).Label("la cantidad").Invalid("Escribe una cantidad válida."),
		rule.Field(&f.ProposedTotal, rules.Required, rules.AtLeast(1)).Label("el precio propuesto").Invalid("Escribe un monto válido."),
		rule.Field(&f.CustomerName, rules.Required, rules.MaxChars(150)).Label("tu nombre"),
		rule.Field(&f.CustomerPhone, rules.Required, rules.Phone).Label("tu WhatsApp"),
		rule.Field(&f.Note, rules.MaxChars(400)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[OfferForm]()
	if err != nil {
		return web.Fail(err)
	}

	var userID *int64
	if buyer, err := customerauth.User(r); err == nil && buyer != nil {
		userID = &buyer.ID
	}

	agreement, err := actions.RequestOffer(r, actions.OfferRequest{
		ProductID:     form.ProductID,
		VariantID:     form.VariantID,
		Quantity:      form.Quantity,
		ProposedTotal: form.ProposedTotal,
		CustomerName:  form.CustomerName,
		CustomerPhone: form.CustomerPhone,
		UserID:        userID,
		Note:          form.Note,
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := model.LoadQuery(r, &agreement, "items.product.images", models.ImagesInOrder); err != nil {
		return web.Fail(err)
	}

	return web.Created(storefront.NewAgreementView(r, agreement))
}

func Show(r *web.Request) *web.Response {
	key := r.PathValue("key")
	agreement, err := actions.FindAgreementByKey(r, key)
	if err != nil {
		return web.Fail(err)
	}
	if agreement == nil {
		return web.Abortf(http.StatusNotFound, "No encontramos ese acuerdo o código de rebaja.")
	}

	return web.JSON(storefront.NewAgreementView(r, *agreement))
}
