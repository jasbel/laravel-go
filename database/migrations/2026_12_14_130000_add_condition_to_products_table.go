package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// condition distingue el estado de los productos variados de Bazar USA
// ("new", "open_box", "used"). En el resto de secciones queda vacío.
func addConditionToProductsTable(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("condition").Length(30).Nullable()
	})
}
