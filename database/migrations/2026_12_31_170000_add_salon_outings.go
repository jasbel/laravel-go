package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Salidas a domicilio: el equipo que se va del salón y entre qué horas.
func addSalonOutings(ctx context.Context) error {
	if err := schema.Create(ctx, "salon_outings", func(table *schema.Blueprint) {
		table.ID()
		table.String("outing_date").Length(10)
		table.Integer("from_min")
		table.Integer("to_min")
		table.String("address")
		table.ForeignID("appointment_id").Nullable().References("salon_appointments").CascadeOnDelete()
		table.ForeignID("package_booking_id").Nullable().References("salon_package_bookings").CascadeOnDelete()
		table.Timestamps()

		table.Index("outing_date")
		table.Index("appointment_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "salon_outing_stylists", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("outing_id").References("salon_outings").CascadeOnDelete()
		table.ForeignID("stylist_id").References("salon_stylists").CascadeOnDelete()
		table.Timestamps()

		table.Unique("outing_id", "stylist_id")
	})
}
