package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductPresetsTable(ctx context.Context) error {
	return schema.Create(ctx, "product_presets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Nullable().Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("value")
		table.Integer("position").Default(0)

		table.Index("kind", "position")
	})
}
