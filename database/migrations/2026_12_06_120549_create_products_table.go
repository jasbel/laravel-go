package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Constrained().RestrictOnDelete()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Decimal("price", 10, 2)
		table.Boolean("is_active")
		table.Timestamps()

		table.Index("category_id", "is_active")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "product_variants", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("size")
		table.Integer("stock").Default(0)
		table.Timestamps()

		table.Unique("product_id", "size")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "product_images", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("path")
		table.Integer("position")

		table.Index("product_id")
	})
}
