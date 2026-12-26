package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las ventas de productos del salón. Un tubo que la clienta se lleva después de
// su atención va en la misma cuenta; el que se vende sin servicio es una venta
// de mostrador, con sus propios pagos. En los dos casos el movimiento de stock
// guarda a cuánto se vendió.
func createSalonSalesTables(ctx context.Context) error {
	err := schema.Create(ctx, "salon_sales", func(table *schema.Blueprint) {
		table.ID()
		table.String("sale_date").Length(10)
		table.ForeignID("client_id").Nullable().References("salon_clients").NullOnDelete()
		table.String("client_name").Length(150).Nullable()
		table.Decimal("total", 10, 2)
		table.String("notes").Length(400).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("sale_date")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_sale_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_id").References("salon_sales").CascadeOnDelete()
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		table.String("paid_date").Length(10)
		table.Timestamps()

		table.Index("paid_date", "method")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "salon_stock_movements", func(table *schema.Blueprint) {
		table.Decimal("amount", 10, 2).Default(0)
		table.ForeignID("sale_id").Nullable().References("salon_sales").CascadeOnDelete()
	})
}
