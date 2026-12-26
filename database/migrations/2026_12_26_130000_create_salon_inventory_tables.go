package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El inventario del salón: los productos con su stock y cada movimiento que lo
// cambia. El stock se cuenta en la unidad en que se gasta (gramos para el tinte),
// y el envase dice cuánto trae un tubo, que es como se compra y se vende.
func createSalonInventoryTables(ctx context.Context) error {
	err := schema.Create(ctx, "salon_products", func(table *schema.Blueprint) {
		table.ID()
		table.String("category").Length(30)
		table.String("brand").Length(60)
		table.String("line").Length(60).Nullable()
		table.String("shade").Length(20).Nullable()
		table.String("name").Length(120)
		table.String("unit").Length(10)
		table.Decimal("package_size", 10, 2)
		table.Decimal("package_cost", 10, 2).Default(0)
		table.Decimal("package_price", 10, 2).Default(0)
		table.Boolean("sellable").Default(false)
		table.Decimal("stock", 12, 2).Default(0)
		table.Decimal("min_stock", 12, 2).Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Index("category", "active")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "salon_stock_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").References("salon_products").CascadeOnDelete()
		table.String("movement_date").Length(10)
		table.String("kind").Length(20)
		// quantity lleva signo: lo que entra suma y lo que se gasta o se vende resta.
		table.Decimal("quantity", 12, 2)
		table.Decimal("unit_cost", 12, 4).Default(0)
		table.ForeignID("appointment_id").Nullable().References("salon_appointments").CascadeOnDelete()
		table.ForeignID("expense_id").Nullable().References("salon_expenses").NullOnDelete()
		table.String("note").Length(255).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("product_id", "movement_date")
		table.Index("appointment_id")
	})
}
