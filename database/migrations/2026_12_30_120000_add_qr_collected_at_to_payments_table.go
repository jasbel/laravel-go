package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addQRCollectedAtToPaymentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.Timestamp("qr_collected_at").Nullable()
	})
}
