package migrations

import (
	"context"

	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Las cajas son un módulo que el administrador prende o apaga por negocio: una
// por cada sección de la tienda y las que cree a mano para negocios que solo
// llevan caja. La del salón nace prendida porque el salón ya cerraba caja.
func createCashRegistersTables(ctx context.Context) error {
	err := schema.Create(ctx, "cash_registers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(60)
		table.String("section").Length(30).Nullable().Unique()
		table.Boolean("enabled").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "cash_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cash_register_id").Constrained().CascadeOnDelete()
		table.String("movement_date").Length(10)
		table.String("direction").Length(3)
		table.String("category").Length(40)
		table.String("description").Length(255)
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		table.String("receipt_path").Length(255).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("cash_register_id", "movement_date")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "cash_closures", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cash_register_id").Constrained().CascadeOnDelete()
		table.String("closure_date").Length(10)
		table.Decimal("opening_cash", 10, 2).Default(0)
		table.Decimal("expected_cash", 10, 2)
		table.Decimal("counted_cash", 10, 2)
		table.Decimal("cash_difference", 10, 2)
		table.Decimal("cash_in", 10, 2)
		table.Decimal("bank_in", 10, 2)
		table.Decimal("cash_out", 10, 2)
		table.Decimal("bank_out", 10, 2)
		table.String("notes").Length(400).Nullable()
		table.ForeignID("closed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()

		table.Unique("cash_register_id", "closure_date")
	})
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	sections := []struct {
		section, name string
		enabled       bool
	}{
		{"apparel", "Ropa", false},
		{"toys", "Juguetes", false},
		{"bazar", "Bazar USA", false},
		{"perfumes", "Perfumería", false},
		{"salon", "Salón de belleza", true},
	}
	rows := make([]db.Values, 0, len(sections))
	for _, s := range sections {
		rows = append(rows, db.Values{
			"name":       s.name,
			"section":    s.section,
			"enabled":    s.enabled,
			"created_at": now,
			"updated_at": now,
		})
	}

	return db.Table("cash_registers").Insert(ctx, rows...)
}
