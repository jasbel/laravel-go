// Package perfumeagreements administra los acuerdos y solicitudes de rebaja en
// la sección de perfumería: bandeja de propuestas web y creación rápida de
// enlaces de precio especial para enviar por WhatsApp.
package perfumeagreements

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type Filters struct {
	Status string `json:"status"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("", "pending", "active", "redeemed", "closed")),
	)
}

type AgreementItemInput struct {
	ProductID       int64            `json:"product_id"`
	VariantID       *int64           `json:"variant_id"`
	Quantity        int64            `json:"quantity"`
	AgreedUnitPrice *numeric.Decimal `json:"agreed_unit_price"`
}

func (i *AgreementItemInput) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProductID, rules.Required, rules.AtLeast(1)).Label("el perfume"),
		rule.Field(&i.Quantity, rules.Required, rules.Between(1, 50)).Label("la cantidad").Invalid("Escribe un número entero."),
		rule.Field(&i.AgreedUnitPrice, rules.AtLeast(0)).Label("el precio acordado"),
	)
}

type CreateForm struct {
	Items         []AgreementItemInput `json:"items"`
	AgreedTotal   *numeric.Decimal     `json:"agreed_total"`
	CustomerName  *string              `json:"customer_name"`
	CustomerPhone *string              `json:"customer_phone"`
	SellerNote    *string              `json:"seller_note"`
	ExpiresHours  int64                `json:"expires_hours"`
}

func (f *CreateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rules.Required, rule.Max(20)).Label("los perfumes"),
		rule.Field(&f.AgreedTotal, rules.AtLeast(0)).Label("el precio acordado").Invalid("Escribe un precio válido."),
		rule.Field(&f.CustomerName, rules.MaxChars(150)).Label("el cliente"),
		rule.Field(&f.CustomerPhone, rules.MaxChars(20)).Label("el WhatsApp"),
		rule.Field(&f.SellerNote, rules.MaxChars(400)).Label("la nota"),
		rule.Field(&f.ExpiresHours, rules.Between(0, 720)).Label("las horas de vigencia"),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	_ = actions.ExpireAgreements(r)

	query := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		With("items", "reviewed_by", "redeemed_order")

	switch filters.Status {
	case "pending":
		query = query.WhereEq("status", models.AgreementPending)
	case "active":
		query = query.WhereIn("status", []models.AgreementStatus{models.AgreementApproved, models.AgreementCountered})
	case "redeemed":
		query = query.WhereEq("status", models.AgreementRedeemed)
	case "closed":
		query = query.WhereIn("status", []models.AgreementStatus{models.AgreementRejected, models.AgreementExpired, models.AgreementCancelled})
	}

	agreements, err := query.Latest("created_at").Limit(200).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingCount, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		WhereEq("status", models.AgreementPending).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Agreements/Index", inertia.Props{
		"agreements":   agreements,
		"status":       filters.Status,
		"pendingCount": pendingCount,
	})
}

func Create(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().
		Scope(models.Perfumes).
		Scope(models.WithGallery).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.LoadPerfumeSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Agreements/Create", inertia.Props{
		"products":     products,
		"defaultHours": settings.AgreementHours,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CreateForm]()
	if err != nil {
		return web.Fail(err)
	}

	items := make([]actions.SellerOfferItem, len(form.Items))
	for i, item := range form.Items {
		items[i] = actions.SellerOfferItem{
			ProductID:       item.ProductID,
			VariantID:       item.VariantID,
			Quantity:        item.Quantity,
			AgreedUnitPrice: item.AgreedUnitPrice,
		}
	}

	agreement, err := actions.CreateSellerAgreement(r, models.CurrentUser(r), actions.SellerOffer{
		Items:         items,
		AgreedTotal:   form.AgreedTotal,
		CustomerName:  form.CustomerName,
		CustomerPhone: form.CustomerPhone,
		SellerNote:    form.SellerNote,
		ExpiresHours:  form.ExpiresHours,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Acuerdo creado. Comparte el enlace o código por WhatsApp.")

	return web.RedirectRoute("perfumes.agreements.show", "agreement", &agreement)
}

func Show(r *web.Request) *web.Response {
	_ = actions.ExpireAgreements(r)

	agreement, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		WithQuery("items.product.images", models.ImagesInOrder).
		With("reviewed_by", "redeemed_order").
		FromRoute(r, "agreement")
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.LoadPerfumeSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Perfumes/Agreements/Show", inertia.Props{
		"agreement":    agreement,
		"defaultHours": settings.AgreementHours,
	})
}

func Destroy(r *web.Request) *web.Response {
	agreement, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "agreement")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CancelAgreement(r, &agreement, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Acuerdo cancelado.")

	return web.RedirectRoute("perfumes.agreements.show", "agreement", &agreement)
}
