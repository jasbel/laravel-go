package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// Las clases de producto del inventario. Por ahora el salón controla sus
// tintes; los demás productos entran después con su propia categoría.
const (
	SalonProductDyes    = "tintes"
	SalonProductStyling = "peinado"
	SalonProductOther   = "otros"
)

var SalonProductCategories = []string{SalonProductDyes, SalonProductStyling, SalonProductOther}

var SalonProductCategoryLabels = map[string]string{
	SalonProductDyes:    "Tintes",
	SalonProductStyling: "Peinado",
	SalonProductOther:   "Otros",
}

// Cómo gana quien vende un producto: un porcentaje de lo vendido o un monto por
// envase. Vacío es que la venta no paga comisión.
const (
	SalonSalePercent = "percent"
	SalonSaleAmount  = "amount"
)

// En qué se cuenta el stock: el tinte se gasta por gramo, un líquido por
// mililitro y lo que no se fracciona por unidad.
const (
	SalonUnitGram       = "g"
	SalonUnitMilliliter = "ml"
	SalonUnitPiece      = "u"
)

var SalonProductUnits = []string{SalonUnitGram, SalonUnitMilliliter, SalonUnitPiece}

// Por qué cambió el stock.
const (
	SalonStockPurchase = "purchase"
	SalonStockUse      = "use"
	SalonStockSale     = "sale"
	SalonStockAdjust   = "adjust"
)

var SalonStockKindLabels = map[string]string{
	SalonStockPurchase: "Entrada",
	SalonStockUse:      "Usado en servicio",
	SalonStockSale:     "Venta",
	SalonStockAdjust:   "Ajuste por conteo",
}

// SalonProduct es algo que el salón tiene en su estante: un tinte de una marca y
// un tono. El stock está en la unidad en que se gasta y el envase dice cuánto
// trae lo que se compra y se vende entero.
type SalonProduct struct {
	ID       int64   `json:"id"`
	Category string  `json:"category"`
	Brand    string  `json:"brand"`
	Line     *string `json:"line"`
	Shade    *string `json:"shade"`
	Name     string  `json:"name"`
	Unit     string  `json:"unit"`
	// PackageSize es cuánto trae un envase en la unidad del stock: 60 g un tubo.
	PackageSize  numeric.Decimal `json:"package_size"`
	PackageCost  numeric.Decimal `json:"package_cost" db:",default"`
	PackagePrice numeric.Decimal `json:"package_price" db:",default"`
	Sellable     bool            `json:"sellable" db:",default"`
	Stock        numeric.Decimal `json:"stock" db:",default"`
	MinStock     numeric.Decimal `json:"min_stock" db:",default"`
	Active       bool            `json:"active" db:",default"`
	ImagePath    *string         `json:"image_path"`
	// CommissionKind y CommissionValue son lo que gana quien lo vende.
	CommissionKind  *string         `json:"commission_kind"`
	CommissionValue numeric.Decimal `json:"commission_value" db:",default"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// SaleCommission es lo que gana la especialista por vender esos envases en ese
// total.
func (p SalonProduct) SaleCommission(packages, amount numeric.Decimal) numeric.Decimal {
	if p.CommissionKind == nil {
		return numeric.Decimal{}
	}
	switch *p.CommissionKind {
	case SalonSalePercent:
		return Bolivianos(amount.Mul(p.CommissionValue).Div(numeric.FromInt(100), 4))
	case SalonSaleAmount:
		return Bolivianos(packages.Mul(p.CommissionValue))
	default:
		return numeric.Decimal{}
	}
}

// Label es como la cajera lo reconoce en el estante: «Igora Royal 7.1 Rubio ceniza».
func (p SalonProduct) Label() string {
	parts := []string{p.Brand}
	if p.Line != nil && *p.Line != "" {
		parts = append(parts, *p.Line)
	}
	if p.Shade != nil && *p.Shade != "" {
		parts = append(parts, *p.Shade)
	}
	parts = append(parts, p.Name)

	return strings.Join(parts, " ")
}

// UnitCost es lo que cuesta una unidad del stock: un gramo de tinte.
func (p SalonProduct) UnitCost() numeric.Decimal {
	if p.PackageSize.Sign() <= 0 {
		return numeric.Decimal{}
	}

	return p.PackageCost.Div(p.PackageSize, 4)
}

func (p SalonProduct) IsLow() bool {
	return p.Stock.Cmp(p.MinStock) <= 0
}

// WithoutCosts deja el producto como lo ve la cajera: sabe cuánto hay y a cuánto
// se vende, pero no cuánto lo pagó el salón.
func (p SalonProduct) WithoutCosts() SalonProduct {
	p.PackageCost = numeric.Decimal{}

	return p
}

// SalonStockMovement es un cambio en el stock de un producto: lo que entró de un
// proveedor, lo que se gastó en una atención, lo que se vendió o lo que corrigió
// un conteo.
type SalonStockMovement struct {
	ID           int64           `json:"id"`
	ProductID    int64           `json:"product_id"`
	MovementDate string          `json:"movement_date"`
	Kind         string          `json:"kind"`
	Quantity     numeric.Decimal `json:"quantity"`
	UnitCost     numeric.Decimal `json:"unit_cost" db:",default"`
	// AppointmentID une el gasto a la atención en que se usó, que es lo que da
	// el costo real de un servicio.
	AppointmentID *int64 `json:"appointment_id"`
	ExpenseID     *int64 `json:"expense_id"`
	// SaleID une la venta de mostrador; Amount es a cuánto se vendió lo que
	// salió como venta, que es lo que suma a las ventas del salón.
	SaleID      *int64          `json:"sale_id"`
	Amount      numeric.Decimal `json:"amount" db:",default"`
	Note        *string         `json:"note"`
	CreatedByID *int64          `json:"created_by_id"`
	// StylistID es quién gastó o vendió el producto.
	StylistID        *int64          `json:"stylist_id"`
	CommissionAmount numeric.Decimal `json:"commission_amount" db:",default"`
	PayoutID         *int64          `json:"payout_id"`
	// ExpectedQuantity es lo que el servicio preveía gastar; nulo cuando el
	// producto no estaba en la lista del servicio.
	ExpectedQuantity *numeric.Decimal `json:"expected_quantity"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Stylist     *SalonStylist     `json:"stylist,omitzero" model:"belongs_to"`
	Product     *SalonProduct     `json:"product,omitzero" model:"belongs_to"`
	Appointment *SalonAppointment `json:"appointment,omitzero" model:"belongs_to"`
	Sale        *SalonSale        `json:"sale,omitzero" model:"belongs_to"`
	CreatedBy   *User             `json:"created_by,omitzero" model:"belongs_to"`
}

// Cost es lo que le costó al salón lo que salió del estante en este movimiento.
func (m SalonStockMovement) Cost() numeric.Decimal {
	return Bolivianos(m.Quantity.Abs().Mul(m.UnitCost))
}

// Excess es lo gastado por encima de lo previsto, en la unidad del stock.
func (m SalonStockMovement) Excess() numeric.Decimal {
	if m.ExpectedQuantity == nil {
		return numeric.Decimal{}
	}
	over := m.Quantity.Abs().Sub(*m.ExpectedQuantity)
	if over.Sign() < 0 {
		return numeric.Decimal{}
	}

	return over
}

// SalonServiceProduct es lo máximo que un servicio prevé gastar de un producto.
type SalonServiceProduct struct {
	ID        int64           `json:"id"`
	ServiceID int64           `json:"service_id"`
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	Product *SalonProduct `json:"product,omitzero" model:"belongs_to"`
}

// SalonServiceUses son las listas de productos previstos de todos los servicios.
func SalonServiceUses(ctx context.Context) ([]SalonServiceProduct, error) {
	return model.Query[SalonServiceProduct]().OrderBy("id").Get(ctx)
}

// SalonSale es una venta de mostrador: productos que la clienta se lleva sin
// atenderse. Se cobra entera en el momento.
type SalonSale struct {
	ID          int64           `json:"id"`
	SaleDate    string          `json:"sale_date"`
	ClientID    *int64          `json:"client_id"`
	ClientName  *string         `json:"client_name"`
	Total       numeric.Decimal `json:"total"`
	Notes       *string         `json:"notes"`
	CreatedByID *int64          `json:"created_by_id"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Lines    []SalonStockMovement `json:"lines,omitzero" model:"has_many,foreign_key=sale_id"`
	Payments []SalonSalePayment   `json:"payments,omitzero" model:"has_many,foreign_key=sale_id"`
}

// SalonSalePayment es una forma en que se pagó una venta de mostrador.
type SalonSalePayment struct {
	ID        int64           `json:"id"`
	SaleID    int64           `json:"sale_id"`
	Amount    numeric.Decimal `json:"amount"`
	Method    string          `json:"method"`
	PaidDate  string          `json:"paid_date"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// SalonShelf son los productos activos como los elige la caja, por marca y tono.
// A la cajera le llegan sin costo.
func SalonShelf(ctx context.Context, user *User) ([]SalonProduct, error) {
	products, err := model.Query[SalonProduct]().
		WhereEq("active", true).
		OrderBy("brand").
		OrderBy("shade").
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if user.IsSalonCashier() {
		for i := range products {
			products[i] = products[i].WithoutCosts()
		}
	}

	return products, nil
}
