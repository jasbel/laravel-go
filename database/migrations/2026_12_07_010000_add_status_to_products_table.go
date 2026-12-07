package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStatusToProductsTable(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("status").Default("published")

		table.Index("status")
	})
}
