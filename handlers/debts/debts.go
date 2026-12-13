// Package debts es el registro de lo que los clientes le deben a la tienda:
// cuánto debe cada uno, y la carga de las deudas que ya traían de antes.
package debts

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	owed, err := actions.Debts(r)
	if err != nil {
		return web.Fail(err)
	}

	total := numeric.Decimal{}
	for _, debt := range owed {
		total = total.Add(debt.Balance)
	}

	return inertia.Render("Debts/Index", inertia.Props{
		"debts":   owed,
		"balance": models.Bolivianos(total),
		"cities":  models.Cities,
	})
}

// RecordDebt es una deuda de antes del sistema, como la tienda la tiene anotada
// hoy: a quién, cuánto, y de qué era.
type RecordDebt struct {
	Name   string          `json:"name"`
	Phone  string          `json:"phone"`
	City   *string         `json:"city"`
	Amount numeric.Decimal `json:"amount"`
	Note   *string         `json:"note"`
}

func (f *RecordDebt) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required, rules.MaxChars(255)).Label("el nombre"),
		rule.Field(&f.Phone, rules.Required, rules.Phone).Label("el teléfono"),
		rule.Field(&f.City, rules.OneOf(models.Cities...)).Label("la ciudad"),
		rule.Field(&f.Amount, rules.Required).Label("el monto"),
		rule.Field(&f.Note, rules.MaxChars(200)).Label("el detalle"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RecordDebt]()
	if err != nil {
		return web.Fail(err)
	}

	customer := actions.Customer{Name: form.Name, Phone: form.Phone, City: form.City}

	// Si el cliente ya tiene cuenta, la deuda es de esa cuenta: así la ve en
	// «Mis pedidos» y la puede abonar desde la vitrina sin pedir su enlace.
	account, err := model.Query[models.User]().WhereEq("phone", models.NormalizePhone(form.Phone)).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		customer.UserID = &account.ID
		customer.Email = account.Email
	}

	order, token, err := actions.RecordDebt(r, customer, form.Amount, form.Note)
	if err != nil {
		return web.Fail(err)
	}

	// El token solo se entrega una vez. Va en el aviso para que quien la cargó
	// pueda mandarle el enlace al cliente por WhatsApp ahora mismo.
	inertia.Flash(r, "toast", "Deuda de Bs "+order.Total.String()+" cargada a "+order.CustomerName+".")
	inertia.Flash(r, "link", fmt.Sprintf("%s/pago/%d?token=%s", services.From(r).StorefrontURL, order.ID, token))

	return web.RedirectRoute("debts.index")
}
