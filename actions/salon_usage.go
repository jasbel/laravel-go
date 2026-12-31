package actions

import (
	"cmp"
	"context"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// SalonUsageRow es lo que una especialista gastó de un producto en el período.
type SalonUsageRow struct {
	Stylist string          `json:"stylist"`
	Product string          `json:"product"`
	Unit    string          `json:"unit"`
	Used    numeric.Decimal `json:"used"`
	// Excess es lo gastado por encima de lo previsto, y ExcessCost lo que le
	// costó al salón.
	Excess     numeric.Decimal `json:"excess"`
	ExcessCost numeric.Decimal `json:"excess_cost"`
}

// SalonProductUsage suma el consumo por especialista y producto, con lo que más
// se pasó de lo previsto primero.
func SalonProductUsage(ctx context.Context, from, to string) ([]SalonUsageRow, error) {
	movements, err := model.Query[models.SalonStockMovement]().
		WhereEq("kind", models.SalonStockUse).
		WhereBetween("movement_date", from, to).
		With("product", "stylist").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	type key struct{ stylist, product int64 }
	rows := map[key]*SalonUsageRow{}
	for _, movement := range movements {
		if movement.Product == nil {
			continue
		}
		k := key{product: movement.ProductID}
		name := "Sin anotar"
		if movement.Stylist != nil {
			k.stylist, name = movement.Stylist.ID, movement.Stylist.Name
		}
		row, ok := rows[k]
		if !ok {
			row = &SalonUsageRow{Stylist: name, Product: movement.Product.Label(), Unit: movement.Product.Unit}
			rows[k] = row
		}
		excess := movement.Excess()
		row.Used = row.Used.Add(movement.Quantity.Abs())
		row.Excess = row.Excess.Add(excess)
		row.ExcessCost = row.ExcessCost.Add(excess.Mul(movement.UnitCost))
	}

	usage := make([]SalonUsageRow, 0, len(rows))
	for _, row := range rows {
		row.Used = models.Bolivianos(row.Used)
		row.Excess = models.Bolivianos(row.Excess)
		row.ExcessCost = models.Bolivianos(row.ExcessCost)
		usage = append(usage, *row)
	}
	slices.SortFunc(usage, func(a, b SalonUsageRow) int {
		return cmp.Or(b.ExcessCost.Cmp(a.ExcessCost), cmp.Compare(a.Stylist, b.Stylist), cmp.Compare(a.Product, b.Product))
	})

	return usage, nil
}
