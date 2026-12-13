package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/models"
)

// Las opciones fijas de entrega administradas desde el backoffice. Cada pedido
// guarda la referencia y una fotografía del nombre y detalle elegidos para que
// editar o borrar una opción no altere pedidos anteriores.
func createDeliveryOptionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "delivery_options", func(table *schema.Blueprint) {
		table.ID()
		table.String("city").Length(80).Nullable()
		table.String("name").Length(120)
		table.String("description").Length(300).Nullable()
		table.Integer("position").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Index("active", "city")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.ForeignID("delivery_option_id").Nullable().References("delivery_options").NullOnDelete()
		table.String("delivery_option_name").Length(150).Nullable()
		table.String("delivery_option_detail").Length(300).Nullable()
	})
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	for _, option := range models.DefaultDeliveryOptions() {
		if err := db.Table("delivery_options").Insert(ctx, db.Values{
			"city":        option.City,
			"name":        option.Name,
			"description": option.Description,
			"position":    option.Position,
			"active":      option.Active,
			"created_at":  now,
			"updated_at":  now,
		}); err != nil {
			return err
		}
	}

	return nil
}
