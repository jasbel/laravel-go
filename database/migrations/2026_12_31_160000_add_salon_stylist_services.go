package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Qué servicios hace cada especialista y cuánto gana por cada uno.
func addSalonStylistServices(ctx context.Context) error {
	return schema.Create(ctx, "salon_stylist_services", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stylist_id").References("salon_stylists").CascadeOnDelete()
		table.ForeignID("service_id").References("salon_services").CascadeOnDelete()
		table.Decimal("commission_rate", 5, 2).Nullable()
		table.Decimal("commission_amount", 10, 2).Nullable()
		table.Timestamps()

		table.Unique("stylist_id", "service_id")
	})
}
