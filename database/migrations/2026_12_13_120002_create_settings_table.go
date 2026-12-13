package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// settings guarda los ajustes que la tienda cambia desde el panel y que no son
// una lista, como el anticipo mínimo que pide para reservar un pedido.
func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.String("value")
		table.Timestamps()
	})
}
