package models

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// Los paquetes con los que la tienda vende al por mayor, en unidades. La
// docena se surte entre las tallas: el cliente reparte las doce prendas en las
// tallas que quiera.
const (
	PackQuarter int64 = 3
	PackHalf    int64 = 6
	PackDozen   int64 = 12
)

var PackUnits = []int64{PackQuarter, PackHalf, PackDozen}

func IsPack(units int64) bool {
	for _, known := range PackUnits {
		if known == units {
			return true
		}
	}

	return false
}

// PackLabel es el nombre con el que la tienda llama a un paquete.
func PackLabel(units int64) string {
	switch units {
	case PackQuarter:
		return "Cuarta"
	case PackHalf:
		return "Media docena"
	case PackDozen:
		return "Docena"
	}

	return "Paquete"
}

// PackPrice es lo que cuesta un paquete de units unidades: la cuarta y la
// media docena salen proporcionales al precio de la docena.
func PackPrice(dozen numeric.Decimal, units int64) numeric.Decimal {
	if units == PackDozen {
		return dozen.Round(2)
	}

	return dozen.Mul(numeric.FromInt(units)).Div(numeric.FromInt(PackDozen), 2)
}

// SplitPackPrice reparte el precio de un paquete entre las tallas que lo
// componen, y le deja el sobrante a la primera, para que los subtotales sumen
// exactamente lo que el cliente va a pagar.
func SplitPackPrice(price numeric.Decimal, quantities []int64) []numeric.Decimal {
	var units int64
	for _, quantity := range quantities {
		units += quantity
	}

	shares := make([]numeric.Decimal, len(quantities))
	if units == 0 {
		return shares
	}

	rest := price
	for i := len(quantities) - 1; i > 0; i-- {
		shares[i] = price.Mul(numeric.FromInt(quantities[i])).Div(numeric.FromInt(units), 2)
		rest = rest.Sub(shares[i])
	}
	shares[0] = rest

	return shares
}

// Una PriceRule es un precio sugerido: lo que la pantalla de captura propone
// cuando el producto cae en una categoría, lleva una palabra en el nombre o
// está en un rango de tallas. Sugiere, nunca obliga.
type PriceRule struct {
	ID         int64           `json:"id"`
	CategoryID *int64          `json:"category_id"`
	Keyword    *string         `json:"keyword"`
	FromSize   *string         `json:"from_size"`
	ToSize     *string         `json:"to_size"`
	UnitPrice  numeric.Decimal `json:"unit_price"`
	DozenPrice numeric.Decimal `json:"dozen_price"`

	Category *Category `json:"category,omitzero" model:"belongs_to"`
}

// DefaultPriceRules son los precios sugeridos con los que la tienda carga: la
// prenda infantil, de la 2 a la 8, y la juvenil, de la 10 a la 14. Valen para
// cualquier categoría; el panel puede agregar reglas más específicas.
func DefaultPriceRules() []PriceRule {
	infantFrom, infantTo := "2", "8"
	teenFrom, teenTo := "10", "14"

	return []PriceRule{
		{
			FromSize:   &infantFrom,
			ToSize:     &infantTo,
			UnitPrice:  numeric.MustParse("90.00"),
			DozenPrice: numeric.MustParse("730.00"),
		},
		{
			FromSize:   &teenFrom,
			ToSize:     &teenTo,
			UnitPrice:  numeric.MustParse("120.00"),
			DozenPrice: numeric.MustParse("830.00"),
		},
	}
}

// Un CustomerPrice es el precio de docena que un cliente concreto paga por un
// producto: unos pagan al contado y otros tardan, así que el mayoreo se
// acuerda cliente por cliente.
type CustomerPrice struct {
	ID         int64           `json:"id"`
	UserID     int64           `json:"user_id"`
	ProductID  int64           `json:"product_id"`
	DozenPrice numeric.Decimal `json:"dozen_price"`

	User    *User    `json:"user,omitzero" model:"belongs_to"`
	Product *Product `json:"product,omitzero" model:"belongs_to"`
}

// DozenPriceFor es el precio de docena que un cliente paga por product: el que
// se le acordó a él, o el del producto si no tiene uno propio. Cero significa
// que el producto no se vende por mayor.
func DozenPriceFor(ctx context.Context, product *Product, userID *int64) (numeric.Decimal, error) {
	if userID == nil || !product.SellsByDozen() {
		return product.DozenPrice, nil
	}

	own, err := model.Query[CustomerPrice]().
		WhereEq("user_id", *userID).
		WhereEq("product_id", product.ID).
		Limit(1).
		Get(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if len(own) > 0 {
		return own[0].DozenPrice, nil
	}

	return product.DozenPrice, nil
}
