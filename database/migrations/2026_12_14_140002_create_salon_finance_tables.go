package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que sale de la caja del salón y el arqueo del día. Los egresos y el cierre
// llevan la fecha contable como texto, igual que los pagos, para que el balance
// de un día sume exactamente lo que pasó ese día en Bolivia.
func createSalonFinanceTables(ctx context.Context) error {
	err := schema.Create(ctx, "salon_expenses", func(table *schema.Blueprint) {
		table.ID()
		table.String("expense_date").Length(10)
		table.String("category").Length(40)
		table.String("description").Length(255)
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		table.String("receipt_path").Length(255).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("expense_date", "category")
		table.Index("expense_date", "method")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "salon_cash_closures", func(table *schema.Blueprint) {
		table.ID()
		table.String("closure_date").Length(10).Unique()
		table.Decimal("opening_cash", 10, 2).Default(0)
		table.Decimal("expected_cash", 10, 2)
		table.Decimal("counted_cash", 10, 2)
		table.Decimal("cash_difference", 10, 2)
		table.Decimal("gross_sales", 10, 2)
		table.Decimal("total_discounts", 10, 2)
		table.Decimal("net_sales", 10, 2)
		table.Decimal("cash_in", 10, 2)
		table.Decimal("bank_in", 10, 2)
		table.Decimal("cash_out", 10, 2)
		table.Decimal("bank_out", 10, 2)
		table.Decimal("commissions_generated", 10, 2)
		table.Decimal("net_profit", 10, 2)
		table.String("notes").Length(400).Nullable()
		table.ForeignID("closed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()
	})
}
