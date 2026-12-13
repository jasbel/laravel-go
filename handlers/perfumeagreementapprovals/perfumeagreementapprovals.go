// Package perfumeagreementapprovals aprueba o contraoferta una solicitud de
// rebaja pendiente en perfumería.
package perfumeagreementapprovals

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

type ApprovalForm struct {
	AgreedTotal  *numeric.Decimal `json:"agreed_total"`
	SellerNote   *string          `json:"seller_note"`
	ExpiresHours int64            `json:"expires_hours"`
}

func (f *ApprovalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AgreedTotal, rules.AtLeast(0)).Label("el precio acordado").Invalid("Escribe un precio válido."),
		rule.Field(&f.SellerNote, rules.MaxChars(400)).Label("la nota"),
		rule.Field(&f.ExpiresHours, rules.Between(0, 720)).Label("las horas de vigencia"),
	)
}

func Store(r *web.Request) *web.Response {
	agreement, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "agreement")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ApprovalForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ApproveAgreement(r, &agreement, models.CurrentUser(r), form.AgreedTotal, form.SellerNote, form.ExpiresHours); err != nil {
		return web.Fail(err)
	}

	if agreement.Status == models.AgreementCountered {
		inertia.Flash(r, "toast", "Contraoferta guardada. Comparte el enlace por WhatsApp.")
	} else {
		inertia.Flash(r, "toast", "Propuesta aprobada. Ya puedes enviar el enlace por WhatsApp.")
	}

	return web.RedirectRoute("perfumes.agreements.show", "agreement", &agreement)
}
