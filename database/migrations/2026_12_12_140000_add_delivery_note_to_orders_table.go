package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La referencia de entrega es opcional: una zona, plaza o franja horaria que
// el cliente deja al comprar para coordinar el encuentro en La Paz o Potosí.
func addDeliveryNoteToOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Text("delivery_note").Nullable()
	})
}
