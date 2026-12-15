package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La agenda del salón: las clientas, sus citas y los servicios de cada cita. Una
// cita reserva un rato de una estilista, así que guarda la fecha aparte de la
// hora: el motor de disponibilidad compara minutos, no instantes.
func createSalonAppointmentsTables(ctx context.Context) error {
	err := schema.Create(ctx, "salon_clients", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(150)
		table.String("phone").Length(20).Unique()
		table.Text("notes").Nullable()
		table.String("first_source").Length(30).Default("whatsapp")
		table.Integer("visits_count").Default(0)
		table.Integer("no_shows_count").Default(0)
		table.Timestamp("last_visit_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_appointments", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(16).Unique()
		table.String("token_hash").Length(64)
		table.ForeignID("client_id").Nullable().References("salon_clients").NullOnDelete()
		table.String("client_name").Length(150)
		table.String("client_phone").Length(20)
		table.ForeignID("stylist_id").References("salon_stylists")
		table.String("appointment_date").Length(10)
		table.Integer("start_min")
		table.Integer("end_min")
		table.String("status").Length(24)
		table.String("source").Length(30)
		table.String("campaign").Length(100).Nullable()
		table.Decimal("deposit_required", 10, 2).Default(0)
		table.Timestamp("deposit_expires_at").Nullable()
		table.Decimal("subtotal", 10, 2)
		table.Decimal("discount_amount", 10, 2).Default(0)
		table.String("discount_reason").Length(100).Nullable()
		table.Decimal("total", 10, 2)
		table.Decimal("paid_amount", 10, 2).Default(0)
		table.String("notes").Length(400).Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamp("cancelled_at").Nullable()
		table.Timestamps()

		table.Index("appointment_date", "stylist_id", "status")
		table.Index("status", "deposit_expires_at")
		table.Index("client_phone")
		table.Index("source", "appointment_date")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_payouts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stylist_id").References("salon_stylists")
		table.String("payout_date").Length(10)
		table.String("period_from").Length(10).Nullable()
		table.String("period_to").Length(10).Nullable()
		table.String("kind").Length(20)
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		table.String("note").Length(255).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("stylist_id", "payout_date")
		table.Index("payout_date", "method")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_appointment_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").References("salon_appointments").CascadeOnDelete()
		table.ForeignID("service_id").Nullable().References("salon_services").NullOnDelete()
		// Un servicio extra de la misma atención puede hacerlo otra estilista, así
		// que la comisión se calcula por línea y no por cita.
		table.ForeignID("stylist_id").References("salon_stylists")
		table.String("service_name").Length(160)
		table.Integer("duration_minutes")
		table.Decimal("list_price", 10, 2)
		table.Decimal("discount_amount", 10, 2).Default(0)
		table.Decimal("net_price", 10, 2)
		table.Decimal("material_cost", 10, 2).Default(0)
		table.Decimal("commission_rate", 5, 2).Default(0)
		table.Decimal("commission_amount", 10, 2).Default(0)
		table.ForeignID("payout_id").Nullable().References("salon_payouts").NullOnDelete()
		table.Timestamp("created_at").Nullable()

		table.Index("appointment_id")
		table.Index("stylist_id", "payout_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "salon_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").References("salon_appointments").CascadeOnDelete()
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		table.Boolean("is_deposit").Default(false)
		table.String("status").Length(20)
		table.String("voucher_path").Length(255).Nullable()
		table.String("reference_note").Length(200).Nullable()
		table.String("rejection_reason").Length(255).Nullable()
		// paid_date es la fecha contable del ingreso: con qué día de caja entra.
		table.String("paid_date").Length(10)
		table.Timestamp("paid_at").Nullable()
		table.ForeignID("reviewed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("appointment_id", "status")
		table.Index("paid_date", "status", "method")
	})
}
