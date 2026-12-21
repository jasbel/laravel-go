// Package cashmovements anota la plata que entra o sale de una caja sin pasar
// por un pedido: los gastos del día y las ventas cobradas fuera del sistema.
package cashmovements

import (
	"strconv"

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

type MovementForm struct {
	Date        string          `json:"date"`
	Direction   string          `json:"direction"`
	Category    string          `json:"category"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	Method      string          `json:"method"`
	Receipt     *web.Upload     `json:"receipt"`
}

func (f *MovementForm) Rules() validation.Rules {
	categories := models.CashExpenseCategories
	if f.Direction == models.CashIn {
		categories = models.CashIncomeCategories
	}

	return validation.For(f,
		rule.Field(&f.Date, rules.MaxChars(10)).Label("el día"),
		rule.Field(&f.Direction, rules.Required, rules.OneOf(models.CashDirections...)).Label("si entra o sale"),
		rule.Field(&f.Category, rules.Required, rules.OneOf(categories...)).Label("la categoría"),
		rule.Field(&f.Description, rules.Required, rules.MaxChars(255)).Label("el detalle"),
		rule.Field(&f.Amount, rules.Required).Label("el monto"),
		rule.Field(&f.Method, rules.Required, rules.OneOf(models.CashMethods...)).Label("la forma de pago"),
		rule.Field(&f.Receipt, rules.Image, rules.MaxKB(5120)).Label("la foto del recibo"),
	)
}

func Store(r *web.Request) *web.Response {
	register, err := model.FromRoute[models.CashRegister](r, "register")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MovementForm]()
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

	movement := models.CashMovement{
		CashRegisterID: register.ID,
		MovementDate:   day,
		Direction:      form.Direction,
		Category:       form.Category,
		Description:    form.Description,
		Amount:         amount,
		Method:         form.Method,
	}

	// El recibo puede tener datos del proveedor: vive en el disco privado y
	// solo sale por la ruta del panel.
	if form.Receipt != nil {
		path, err := form.Receipt.Store(r, storage.Use("local"), "cash/receipts")
		if err != nil {
			return web.Fail(err)
		}
		movement.ReceiptPath = &path
	}
	if user := models.CurrentUser(r); user != nil {
		movement.CreatedByID = &user.ID
	}

	if err := model.Create(r, &movement); err != nil {
		return web.Fail(err)
	}

	if movement.Direction == models.CashIn {
		inertia.Flash(r, "toast", "Ingreso anotado.")
	} else {
		inertia.Flash(r, "toast", "Egreso anotado.")
	}

	return web.Redirect(showURL(register, day))
}

// Receipt sirve la foto del recibo, que vive en el disco privado.
func Receipt(r *web.Request) *web.Response {
	movement, err := movementFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if !movement.HasReceipt() {
		return web.Abort(404)
	}

	return web.DiskFile(storage.Use("local"), *movement.ReceiptPath)
}

func Destroy(r *web.Request) *web.Response {
	movement, err := movementFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	// Un día cerrado ya contó este movimiento: borrarlo descuadra el arqueo
	// guardado.
	closed, err := model.Query[models.CashClosure]().
		WhereEq("cash_register_id", movement.CashRegisterID).
		WhereEq("closure_date", movement.MovementDate).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if closed {
		return web.Invalid("description", "Ese día ya cerró caja, así que el movimiento no se puede borrar. Anota otro para compensar.")
	}

	if err := model.Delete(r, &movement); err != nil {
		return web.Fail(err)
	}
	if movement.HasReceipt() {
		storage.Use("local").Delete(r, *movement.ReceiptPath)
	}

	inertia.Flash(r, "toast", "Movimiento eliminado.")

	return web.Back()
}

// movementFromRoute busca el movimiento dentro de su caja, para que el de una
// caja nunca se abra por la dirección de otra.
func movementFromRoute(r *web.Request) (models.CashMovement, error) {
	register, err := model.FromRoute[models.CashRegister](r, "register")
	if err != nil {
		return models.CashMovement{}, err
	}

	return model.Related[models.CashMovement](&register, "movements").FromRoute(r, "movement")
}

func showURL(register models.CashRegister, day string) string {
	return "/cash/" + strconv.FormatInt(register.ID, 10) + "?from=" + day + "&to=" + day
}
