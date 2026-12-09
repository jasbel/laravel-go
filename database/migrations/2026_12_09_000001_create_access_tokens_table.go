package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La vitrina vive en otro origen y la API no tiene sesión, así que cada
// navegador que inicia sesión recibe un token que se guarda hasheado.
func createAccessTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "access_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token_hash").Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamp("expires_at")
		table.Timestamps()

		table.Index("user_id")
	})
}
