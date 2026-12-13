// Package perfumeagreementrejections rechaza una solicitud de rebaja pendiente.
package perfumeagreementrejections

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type RejectionForm struct {
	Reason *string `json:"reason"`
}

func (f *RejectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rules.MaxChars(400)).Label("el motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	agreement, err := model.Query[models.PriceAgreement]().
		WhereEq("section", models.SectionPerfumes).
		FromRoute(r, "agreement")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RejectionForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RejectAgreement(r, &agreement, models.CurrentUser(r), form.Reason); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Propuesta rechazada.")

	return web.RedirectRoute("perfumes.agreements.show", "agreement", &agreement)
}
