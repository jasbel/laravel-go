package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La caja del salón con equipo: asistentes y modelos en las líneas, comisión fija,
// comisión por venta, producto previsto y gastado por especialista, quién cobró y
// los reembolsos de anticipos.
func addSalonTeamFields(ctx context.Context) error {
	err := schema.Alter(ctx, "salon_appointment_items", func(table *schema.Blueprint) {
		table.Integer("line_group").Default(0)
		table.Boolean("is_assistant").Default(false)
		table.Boolean("is_model").Default(false)
		table.Decimal("commission_fixed", 10, 2).Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "salon_services", func(table *schema.Blueprint) {
		table.Decimal("default_commission_amount", 10, 2).Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "salon_products", func(table *schema.Blueprint) {
		table.String("commission_kind").Length(10).Nullable()
		table.Decimal("commission_value", 10, 2).Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "salon_stock_movements", func(table *schema.Blueprint) {
		table.ForeignID("stylist_id").Nullable().References("salon_stylists").NullOnDelete()
		table.Decimal("commission_amount", 10, 2).Default(0)
		table.ForeignID("payout_id").Nullable().References("salon_payouts").NullOnDelete()
		table.Decimal("expected_quantity", 12, 2).Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "salon_payments", func(table *schema.Blueprint) {
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "salon_appointments", func(table *schema.Blueprint) {
		table.Decimal("refunded_amount", 10, 2).Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_service_products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("service_id").References("salon_services").CascadeOnDelete()
		table.ForeignID("product_id").References("salon_products").CascadeOnDelete()
		table.Decimal("quantity", 12, 2)
		table.Timestamps()

		table.Index("service_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "salon_refunds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").References("salon_appointments").CascadeOnDelete()
		table.Decimal("amount", 10, 2)
		table.String("method").Length(20)
		table.String("reason").Length(255)
		table.String("refund_date").Length(10)
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("refund_date", "method")
		table.Index("appointment_id")
	})
}
