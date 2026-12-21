// Package cashbalances muestra las cajas de los negocios: cuáles tiene abiertas
// quien entra y, en cada una, lo que entró, lo que salió y el arqueo del día.
package cashbalances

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

func Index(r *web.Request) *web.Response {
	registers, err := models.CashRegistersFor(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	// Con una sola caja no hay nada que elegir.
	if len(registers) == 1 {
		return web.Redirect(registers[0].Href())
	}

	links := make([]models.CashLink, 0, len(registers))
	for _, register := range registers {
		links = append(links, register.Link())
	}

	return inertia.Render("Cash/Index", inertia.Props{
		"registers": links,
		"owner":     models.CurrentUser(r).EffectiveAdminScope() == models.AdminScopeAll,
	})
}

type Filters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.From, rules.MaxChars(10)).Label("el desde"),
		rule.Field(&f.To, rules.MaxChars(10)).Label("el hasta"),
	)
}

func Show(r *web.Request) *web.Response {
	register, err := model.FromRoute[models.CashRegister](r, "register")
	if err != nil {
		return web.Fail(err)
	}

	// El salón tiene su balance propio, con ventas y comisiones.
	if register.IsSalon() {
		return web.Redirect(register.Href())
	}

	query, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	// La caja se abre en el día de hoy, que es lo que se cuenta a diario.
	from, to := models.SalonToday(r), models.SalonToday(r)
	if query.From != "" || query.To != "" {
		from, to = models.SalonRange(r, query.From, query.To)
	}

	report, err := actions.CashRegisterReport(r, register, from, to)
	if err != nil {
		return web.Fail(err)
	}

	movements, err := model.Query[models.CashMovement]().
		WhereEq("cash_register_id", register.ID).
		WhereBetween("movement_date", from, to).
		With("created_by").
		OrderByDesc("movement_date").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var closure *models.CashClosure
	if from == to {
		found, err := model.Query[models.CashClosure]().
			WhereEq("cash_register_id", register.ID).
			WhereEq("closure_date", from).
			First(r)
		if err == nil {
			closure = &found
		}
	}

	return inertia.Render("Cash/Show", inertia.Props{
		"register":  register,
		"from":      from,
		"to":        to,
		"report":    report,
		"movements": movements,
		"closure":   closure,
		"income":    models.CashIncomeCategories,
		"expenses":  models.CashExpenseCategories,
		"methods":   models.CashMethods,
		"labels":    models.CashCategoryLabels,
	})
}
