package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrdersTable(ctx context.Context) error {
	err := schema.Create(ctx, "orders", func(table *schema.Blueprint) {
		table.ID()
		table.Enum("status", "pending", "paid", "cancelled")
		table.String("customer_name")
		table.String("customer_email")
		table.String("customer_phone").Nullable()
		table.Decimal("total", 10, 2)
		table.String("currency").Length(3)
		table.String("token_hash")
		table.Timestamp("paid_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Nullable().References("products").NullOnDelete()
		table.ForeignID("variant_id").Nullable().References("product_variants").NullOnDelete()
		table.String("product_name")
		table.String("size")
		table.Decimal("unit_price", 10, 2)
		table.Integer("quantity")
		table.Decimal("subtotal", 10, 2)

		table.Index("order_id")
	})
}
