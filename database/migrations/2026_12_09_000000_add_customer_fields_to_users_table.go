package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las filas del staff que ya existen no tienen nada de esto, y el CI es
// opcional, así que todas las columnas aceptan nulos. Un índice único con
// varios nulos es válido, de modo que el CI sigue siendo irrepetible.
func addCustomerFieldsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("last_name").Nullable()
		table.String("phone").Length(30).Nullable()
		table.String("city").Nullable()
		table.String("ci").Length(20).Nullable().Unique()
	})
}
