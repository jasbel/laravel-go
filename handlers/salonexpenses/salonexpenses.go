// Package salonexpenses registra la plata que sale del salón: insumos,
// publicidad, alquiler y los gastos chicos que se anotan desde el celular el
// mismo día en que pasan.
package salonexpenses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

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

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	from, to := models.SalonRange(r, query.From, query.To)

	expenses, err := model.Query[models.SalonExpense]().
		WhereBetween("expense_date", from, to).
		With("created_by").
		OrderByDesc("expense_date").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	total := numeric.Decimal{}
	for _, expense := range expenses {
		total = total.Add(expense.Amount)
	}

	return inertia.Render("Salon/Expenses/Index", inertia.Props{
		"from":       from,
		"to":         to,
		"expenses":   expenses,
		"total":      models.Bolivianos(total),
		"categories": models.SalonExpenseCategories,
		"methods":    models.SalonOutflowMethods,
	})
}

type ExpenseForm struct {
	Date        string          `json:"date"`
	Category    string          `json:"category"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	Method      string          `json:"method"`
	Receipt     *web.Upload     `json:"receipt"`
}

func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Category, rules.Required, rules.OneOf(models.SalonExpenseCategories...)).Label("la categoría"),
		rule.Field(&f.Description, rules.Required, rules.MaxChars(255)).Label("la descripción"),
		rule.Field(&f.Amount, rules.Required).Label("el monto"),
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.SalonOutflowMethods...)).Label("la forma de pago"),
		rule.Field(&f.Receipt, rules.Image, rules.MaxKB(5120)).Label("la foto del recibo"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}

	amount := models.Bolivianos(form.Amount)
	if amount.Sign() <= 0 {
		return web.Invalid("amount", "El monto tiene que ser mayor a cero.")
	}

	day := form.Date
	if !models.IsSalonDate(day) {
		day = models.SalonToday(r)
	}

	expense := models.SalonExpense{
		ExpenseDate: day,
		Category:    form.Category,
		Description: form.Description,
		Amount:      amount,
		Method:      form.Method,
	}

	// El recibo puede tener datos del proveedor, así que vive en el disco
	// privado y solo sale por la ruta del panel.
	if form.Receipt != nil {
		path, err := form.Receipt.Store(r, storage.Use("local"), "salon/receipts")
		if err != nil {
			return web.Fail(err)
		}
		expense.ReceiptPath = &path
	}
	if user := models.CurrentUser(r); user != nil {
		expense.CreatedByID = &user.ID
	}

	if err := model.Create(r, &expense); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Egreso registrado.")

	return web.RedirectRoute("salon.expenses.index")
}

// Receipt sirve la foto del recibo, que vive en el disco privado.
func Receipt(r *web.Request) *web.Response {
	expense, err := model.FromRoute[models.SalonExpense](r, "expense")
	if err != nil {
		return web.Fail(err)
	}
	if !expense.HasReceipt() {
		return web.Abort(404)
	}

	return web.DiskFile(storage.Use("local"), *expense.ReceiptPath)
}

func Destroy(r *web.Request) *web.Response {
	expense, err := model.FromRoute[models.SalonExpense](r, "expense")
	if err != nil {
		return web.Fail(err)
	}

	// Un balance cerrado ya contó este gasto: borrarlo después descuadra el
	// arqueo guardado, así que solo se borra lo de hoy en adelante.
	closed, err := model.Query[models.SalonCashClosure]().
		WhereEq("closure_date", expense.ExpenseDate).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if closed {
		return web.Invalid("description", "Ese día ya cerró caja, así que el gasto no se puede borrar. Anota otro para compensar.")
	}

	if err := model.Delete(r, &expense); err != nil {
		return web.Fail(err)
	}
	if expense.HasReceipt() {
		storage.Use("local").Delete(r, *expense.ReceiptPath)
	}

	inertia.Flash(r, "toast", "Egreso eliminado.")

	return web.Back()
}
