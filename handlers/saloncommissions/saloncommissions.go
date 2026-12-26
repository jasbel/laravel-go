// Package saloncommissions muestra lo que cada especialista ganó y lo que se le
// debe, y registra las liquidaciones y los adelantos.
package saloncommissions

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

type Range struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (q *Range) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.From, rule.Max(10)),
		rule.Field(&q.To, rule.Max(10)),
	)
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Range]()
	if err != nil {
		return web.Fail(err)
	}

	from, to := models.SalonRange(r, query.From, query.To)

	rows, err := actions.SalonCommissions(r, from, to)
	if err != nil {
		return web.Fail(err)
	}

	payouts, err := model.Query[models.SalonPayout]().
		With("stylist").
		OrderByDesc("payout_date").
		OrderByDesc("id").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Salon/Commissions/Index", inertia.Props{
		"from":        from,
		"to":          to,
		"commissions": rows,
		"payouts":     payouts,
		"methods":     models.SalonOutflowMethods,
	})
}

type PayoutForm struct {
	StylistID  int64           `json:"stylist_id"`
	Kind       string          `json:"kind"`
	Amount     numeric.Decimal `json:"amount"`
	Method     string          `json:"method"`
	PeriodFrom string          `json:"period_from"`
	PeriodTo   string          `json:"period_to"`
	Note       *string         `json:"note"`
}

func (f *PayoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StylistID, rules.Required, model.Exists[models.SalonStylist]()).Label("la especialista"),
		rule.Field(&f.Kind, rules.Required, rules.OneOf(models.SalonPayoutKinds...)).Label("el tipo de pago"),
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.SalonOutflowMethods...)).Label("la forma de pago"),
		rule.Field(&f.Note, rules.MaxChars(255)).Label("la nota"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PayoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	_, err = actions.PaySalonCommissions(r, actions.SalonPayoutRequest{
		StylistID:  form.StylistID,
		Kind:       form.Kind,
		Amount:     form.Amount,
		Method:     form.Method,
		PeriodFrom: form.PeriodFrom,
		PeriodTo:   form.PeriodTo,
		Note:       form.Note,
		CreatedBy:  models.CurrentUser(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Pago registrado.")

	return web.RedirectRoute("salon.commissions.index")
}
