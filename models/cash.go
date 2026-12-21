package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// CashRegister es la caja de un negocio. Las de las secciones nacen con la
// migración y solo se prenden o apagan; las que no tienen sección son negocios
// que el administrador creó a mano y que solo llevan caja.
type CashRegister struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Section   *string   `json:"section"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Movements []CashMovement `json:"movements,omitzero" model:"has_many"`
	Closures  []CashClosure  `json:"closures,omitzero" model:"has_many"`
}

// IsCustom reporta si la caja es de un negocio creado a mano, que es la única
// que se puede renombrar o borrar.
func (c CashRegister) IsCustom() bool {
	return c.Section == nil
}

func (c CashRegister) IsSalon() bool {
	return c.Section != nil && StoreSection(*c.Section) == SectionSalon
}

// Href es dónde se abre la caja: el salón conserva su balance propio, que suma
// comisiones y ventas además del arqueo.
func (c CashRegister) Href() string {
	if c.IsSalon() {
		return "/salon/balance"
	}

	return "/cash/" + strconv.FormatInt(c.ID, 10)
}

// CashLink es lo que el menú del panel necesita de una caja.
type CashLink struct {
	ID      int64   `json:"id"`
	Name    string  `json:"name"`
	Section *string `json:"section"`
	Href    string  `json:"href"`
}

func (c CashRegister) Link() CashLink {
	return CashLink{ID: c.ID, Name: c.Name, Section: c.Section, Href: c.Href()}
}

// CanUseCashRegister decide quién abre una caja: la de una sección, quien
// administra esa sección; la de un negocio creado a mano, el administrador
// general.
func (u *User) CanUseCashRegister(register CashRegister) bool {
	if register.Section == nil {
		return u.EffectiveAdminScope() == AdminScopeAll
	}

	return u.CanAccessSection(StoreSection(*register.Section))
}

// CashRegistersFor son las cajas prendidas que el usuario puede abrir.
func CashRegistersFor(ctx context.Context, user *User) ([]CashRegister, error) {
	if user == nil || !user.IsAdmin {
		return nil, nil
	}

	registers, err := model.Query[CashRegister]().
		WhereEq("enabled", true).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	usable := make([]CashRegister, 0, len(registers))
	for _, register := range registers {
		if user.CanUseCashRegister(register) {
			usable = append(usable, register)
		}
	}

	return usable, nil
}

// Hacia dónde va un movimiento anotado a mano.
const (
	CashIn  = "in"
	CashOut = "out"
)

var CashDirections = []string{CashIn, CashOut}

// Las formas en que entra o sale la plata. Todo lo que no es efectivo va al
// banco, que es lo que separa el arqueo del cajón del resto.
const (
	CashMethodCash     = "cash"
	CashMethodQR       = "qr"
	CashMethodTransfer = "transfer"
	CashMethodCard     = "card"
)

var CashMethods = []string{CashMethodCash, CashMethodQR, CashMethodTransfer, CashMethodCard}

var CashMethodLabels = map[string]string{
	CashMethodCash:     "Efectivo",
	CashMethodQR:       "QR",
	CashMethodTransfer: "Transferencia",
	CashMethodCard:     "Tarjeta",
}

// Las clases de movimiento. Los ingresos a mano son lo que no pasa por un
// pedido: una venta de mostrador, el fondo que alguien pone en la caja.
var CashIncomeCategories = []string{"venta", "aporte", "otros_ingresos"}

var CashExpenseCategories = []string{"mercaderia", "publicidad", "alquiler", "servicios_basicos", "sueldos", "transporte", "retiro", "otros"}

var CashCategoryLabels = map[string]string{
	"venta":             "Venta en mano",
	"aporte":            "Aporte o fondo",
	"otros_ingresos":    "Otros ingresos",
	"mercaderia":        "Mercadería e insumos",
	"publicidad":        "Publicidad",
	"alquiler":          "Alquiler",
	"servicios_basicos": "Servicios básicos",
	"sueldos":           "Sueldos",
	"transporte":        "Transporte y envíos",
	"retiro":            "Retiro del dueño",
	"otros":             "Otros gastos",
}

// CashMovement es plata que entra o sale de una caja y que no sale de un pedido:
// los gastos del día y los ingresos que se cobran fuera del sistema.
type CashMovement struct {
	ID             int64           `json:"id"`
	CashRegisterID int64           `json:"cash_register_id"`
	MovementDate   string          `json:"movement_date"`
	Direction      string          `json:"direction"`
	Category       string          `json:"category"`
	Description    string          `json:"description"`
	Amount         numeric.Decimal `json:"amount"`
	Method         string          `json:"method"`
	// ReceiptPath viaja al panel solo para saber si hay foto que mirar; el
	// archivo sale por su ruta autenticada.
	ReceiptPath *string   `json:"receipt_path"`
	CreatedByID *int64    `json:"created_by_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to"`
}

func (m CashMovement) HasReceipt() bool {
	return m.ReceiptPath != nil
}

func (m CashMovement) IsCash() bool {
	return m.Method == CashMethodCash
}

// CashClosure es el arqueo de un día en una caja: lo que debía tener, lo que se
// contó y lo que entró y salió, congelado al cerrar.
type CashClosure struct {
	ID             int64           `json:"id"`
	CashRegisterID int64           `json:"cash_register_id"`
	ClosureDate    string          `json:"closure_date"`
	OpeningCash    numeric.Decimal `json:"opening_cash" db:",default"`
	ExpectedCash   numeric.Decimal `json:"expected_cash"`
	CountedCash    numeric.Decimal `json:"counted_cash"`
	CashDifference numeric.Decimal `json:"cash_difference"`
	CashIn         numeric.Decimal `json:"cash_in"`
	BankIn         numeric.Decimal `json:"bank_in"`
	CashOut        numeric.Decimal `json:"cash_out"`
	BankOut        numeric.Decimal `json:"bank_out"`
	Notes          *string         `json:"notes"`
	ClosedByID     *int64          `json:"closed_by_id"`
	ClosedAt       *time.Time      `json:"closed_at"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`

	ClosedBy *User `json:"closed_by,omitzero" model:"belongs_to"`
}
