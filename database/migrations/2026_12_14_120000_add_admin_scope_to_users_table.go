package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// admin_scope separa a quienes administran toda la tienda ("all") de quienes
// solo llevan una sección concreta, como perfumería ("perfumes").
func addAdminScopeToUsersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("admin_scope").Length(30).Nullable()
	})
	if err != nil {
		return err
	}

	_, err = db.Table("users").
		WhereEq("is_admin", true).
		WhereNull("admin_scope").
		Update(ctx, db.Values{"admin_scope": "all"})

	return err
}
