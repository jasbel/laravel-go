package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Una prenda por encargo se sigue mostrando como disponible a pedido cuando su
// stock llega a cero, para que el cliente la encargue por WhatsApp en lugar de
// verla solo agotada.
func addOnOrderToProductsTable(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Boolean("on_order").Default(false)
	})
}
