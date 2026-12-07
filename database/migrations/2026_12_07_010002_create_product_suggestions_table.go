package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductSuggestionsTable(ctx context.Context) error {
	return schema.Create(ctx, "product_suggestions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("image_path")
		table.String("name")
		table.Text("description")
		table.String("color")
		table.ForeignID("category_id").Nullable().Constrained().NullOnDelete()
		table.Timestamp("created_at")

		table.Index("product_id", "image_path")
	})
}
