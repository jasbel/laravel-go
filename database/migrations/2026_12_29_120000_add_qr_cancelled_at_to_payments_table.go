package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addQRCancelledAtToPaymentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.Timestamp("qr_cancelled_at").Nullable()
	})
}
