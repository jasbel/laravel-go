package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.Decimal("amount", 10, 2)
		table.Enum("status", "pending", "review", "paid", "rejected", "expired")
		table.String("qr_reference").Nullable()
		table.Text("qr_payload").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.String("voucher_path").Nullable()
		table.Text("voucher_note").Nullable()
		table.Text("review_reason").Nullable()
		table.Text("rejection_reason").Nullable()
		table.ForeignID("reviewed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()

		table.Index("order_id")
		table.Index("status", "expires_at")
	})
}
