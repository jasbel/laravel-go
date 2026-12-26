package models

import (
	"time"

	"go.laravel.com/numeric"
)

// Las clases de egreso del salón. Publicidad va aparte porque es la que se cruza
// con el origen de las citas para saber si TikTok devolvió lo invertido.
const (
	SalonExpenseSupplies  = "insumos"
	SalonExpenseAds       = "publicidad"
	SalonExpenseRent      = "alquiler"
	SalonExpenseUtilities = "servicios_basicos"
	SalonExpenseWages     = "sueldos"
	SalonExpenseOther     = "otros"
)

var SalonExpenseCategories = []string{
	SalonExpenseSupplies,
	SalonExpenseAds,
	SalonExpenseRent,
	SalonExpenseUtilities,
	SalonExpenseWages,
	SalonExpenseOther,
}

var SalonExpenseLabels = map[string]string{
	SalonExpenseSupplies:  "Insumos",
	SalonExpenseAds:       "Publicidad",
	SalonExpenseRent:      "Alquiler",
	SalonExpenseUtilities: "Servicios básicos",
	SalonExpenseWages:     "Sueldos",
	SalonExpenseOther:     "Otros",
}

// Una liquidación paga comisiones ya ganadas; un adelanto entrega plata antes de
// ganarla y se descuenta del saldo.
const (
	SalonPayoutCommission = "commission"
	SalonPayoutAdvance    = "advance"
)

var SalonPayoutKinds = []string{SalonPayoutCommission, SalonPayoutAdvance}

// SalonPayout es plata entregada a una especialista: la liquidación de un período o
// un adelanto.
type SalonPayout struct {
	ID          int64           `json:"id"`
	StylistID   int64           `json:"stylist_id"`
	PayoutDate  string          `json:"payout_date"`
	PeriodFrom  *string         `json:"period_from"`
	PeriodTo    *string         `json:"period_to"`
	Kind        string          `json:"kind"`
	Amount      numeric.Decimal `json:"amount"`
	Method      string          `json:"method"`
	Note        *string         `json:"note"`
	CreatedByID *int64          `json:"created_by_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Stylist   *SalonStylist `json:"stylist,omitzero" model:"belongs_to"`
	CreatedBy *User         `json:"created_by,omitzero" model:"belongs_to"`
}

// SalonExpense es un gasto del salón, cargado desde el celular el mismo día.
type SalonExpense struct {
	ID          int64           `json:"id"`
	ExpenseDate string          `json:"expense_date"`
	Category    string          `json:"category"`
	Description string          `json:"description"`
	Amount      numeric.Decimal `json:"amount"`
	Method      string          `json:"method"`
	// ReceiptPath viaja al panel solo para saber si hay foto que mirar; el
	// archivo en sí sale por su ruta autenticada.
	ReceiptPath *string   `json:"receipt_path"`
	CreatedByID *int64    `json:"created_by_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	CreatedBy *User `json:"created_by,omitzero" model:"belongs_to"`
}

func (e SalonExpense) HasReceipt() bool {
	return e.ReceiptPath != nil
}

func (e SalonExpense) CategoryLabel() string {
	if label, ok := SalonExpenseLabels[e.Category]; ok {
		return label
	}

	return e.Category
}

// SalonCashClosure es el arqueo de un día: lo que la caja debía tener, lo que se
// contó, y el resumen contable con el que se cerró.
type SalonCashClosure struct {
	ID             int64           `json:"id"`
	ClosureDate    string          `json:"closure_date"`
	OpeningCash    numeric.Decimal `json:"opening_cash" db:",default"`
	ExpectedCash   numeric.Decimal `json:"expected_cash"`
	CountedCash    numeric.Decimal `json:"counted_cash"`
	CashDifference numeric.Decimal `json:"cash_difference"`
	GrossSales     numeric.Decimal `json:"gross_sales"`
	TotalDiscounts numeric.Decimal `json:"total_discounts"`
	NetSales       numeric.Decimal `json:"net_sales"`
	CashIn         numeric.Decimal `json:"cash_in"`
	BankIn         numeric.Decimal `json:"bank_in"`
	CashOut        numeric.Decimal `json:"cash_out"`
	BankOut        numeric.Decimal `json:"bank_out"`
	// CommissionsGenerated es lo que las especialistas ganaron ese día, se les haya
	// pagado o no: es gasto devengado, no plata que salió de la caja.
	CommissionsGenerated numeric.Decimal `json:"commissions_generated"`
	NetProfit            numeric.Decimal `json:"net_profit"`
	Notes                *string         `json:"notes"`
	ClosedByID           *int64          `json:"closed_by_id"`
	ClosedAt             *time.Time      `json:"closed_at"`
	// StaleAt es cuándo se corrigió algo de este día después de cerrarlo: el
	// cierre ya no cuadra con el balance y hay que volver a cerrar.
	StaleAt   *time.Time `json:"stale_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	ClosedBy *User `json:"closed_by,omitzero" model:"belongs_to"`
}
