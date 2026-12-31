package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los paquetes de boda del salón: el catálogo, las reservas con sus líneas por
// persona y los pagos libres. Cada sesión es una cita normal de la agenda.
func addSalonPackages(ctx context.Context) error {
	err := schema.Create(ctx, "salon_packages", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(160)
		table.String("description").Length(500).Nullable()
		table.String("image_path").Nullable()
		table.Decimal("base_price", 10, 2)
		table.Decimal("person_price", 10, 2).Default(0)
		table.Boolean("active").Default(true)
		table.Boolean("public").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_package_services", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("package_id").References("salon_packages").CascadeOnDelete()
		table.ForeignID("service_id").References("salon_services").CascadeOnDelete()
		table.Boolean("for_companion").Default(false)
		table.Timestamps()

		table.Index("package_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_package_commissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("package_id").References("salon_packages").CascadeOnDelete()
		table.ForeignID("service_id").References("salon_services").CascadeOnDelete()
		table.ForeignID("stylist_id").References("salon_stylists").CascadeOnDelete()
		table.Decimal("amount", 10, 2)
		table.Timestamps()

		table.Index("package_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_package_bookings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("package_id").Nullable().References("salon_packages").NullOnDelete()
		table.String("package_name").Length(160)
		table.ForeignID("client_id").Nullable().References("salon_clients").NullOnDelete()
		table.String("client_name").Length(150)
		table.String("client_phone").Length(8)
		table.String("event_date").Length(10)
		table.String("source").Length(20)
		table.Integer("companions").Default(0)
		table.Decimal("base_price", 10, 2)
		table.Decimal("person_price", 10, 2)
		table.Decimal("total", 10, 2)
		table.Decimal("paid_amount", 10, 2).Default(0)
		table.Decimal("refunded_amount", 10, 2).Default(0)
		table.String("status").Length(20)
		table.String("notes").Length(400).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status", "event_date")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "salon_appointments", func(table *schema.Blueprint) {
		table.ForeignID("package_booking_id").Nullable().References("salon_package_bookings").NullOnDelete()
		table.String("person_label").Length(80).Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_package_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("booking_id").References("salon_package_bookings").CascadeOnDelete()
		table.String("person").Length(80)
		table.ForeignID("service_id").Nullable().References("salon_services").NullOnDelete()
		table.String("service_name").Length(160)
		table.Decimal("price", 10, 2)
		table.Boolean("is_extra").Default(false)
		table.ForeignID("appointment_id").Nullable().References("salon_appointments").NullOnDelete()
		table.Timestamps()

		table.Index("booking_id")
		table.Index("appointment_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "salon_package_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("booking_id").References("salon_package_bookings").CascadeOnDelete()
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		// Una devolución se anota con el monto en positivo y sale de la caja.
		table.Boolean("is_refund").Default(false)
		table.String("note").Length(255).Nullable()
		table.String("paid_date").Length(10)
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("paid_date")
		table.Index("booking_id")
	})
}
