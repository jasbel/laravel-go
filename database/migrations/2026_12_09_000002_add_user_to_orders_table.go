package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El pedido guarda los datos del comprador como fotografía histórica, así que
// el CI y la ciudad se copian en él aunque la cuenta los cambie después. La
// cuenta es opcional: un pedido de invitado no tiene user_id.
func addUserToOrdersTable(ctx context.Context) error {
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("customer_ci").Length(20).Nullable()
		table.String("customer_city").Nullable()

		table.Index("user_id", "created_at")
	})
}
