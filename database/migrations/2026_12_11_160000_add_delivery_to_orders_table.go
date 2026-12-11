package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La entrega es en persona, en los viajes a La Paz y Potosí, así que un pedido
// pagado todavía no está terminado. La fecha de entrega es lo que separa lo que
// falta llevar de lo que ya se entregó, y el índice es el de esa lista: los
// pagados sin entregar, por ciudad.
func addDeliveryToOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Timestamp("delivered_at").Nullable()

		table.Index("delivered_at", "customer_city")
	})
}
