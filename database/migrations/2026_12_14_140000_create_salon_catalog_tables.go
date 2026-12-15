package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El salón de belleza vende horas de trabajo, no productos: su catálogo son los
// servicios que ofrece, las estilistas que los hacen, el horario semanal de cada
// una y los días o ratos en que no atiende.
//
// Las horas se guardan como minutos desde la medianoche (09:30 = 570) y las
// fechas operativas como texto YYYY-MM-DD en hora de Bolivia, para que SQLite no
// las mueva de día al convertir zonas horarias.
func createSalonCatalogTables(ctx context.Context) error {
	err := schema.Create(ctx, "salon_services", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(160)
		table.String("category").Length(60)
		table.String("description").Length(500).Nullable()
		table.String("image_path").Length(255).Nullable()
		table.Integer("duration_minutes")
		table.Decimal("price", 10, 2)
		table.Decimal("deposit_amount", 10, 2).Default(0)
		table.Decimal("material_cost", 10, 2).Default(0)
		table.Decimal("default_commission_rate", 5, 2).Nullable()
		table.Boolean("active").Default(true)
		table.Boolean("public").Default(true)
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("active", "public", "sort_order")
		table.Index("category")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_stylists", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("phone").Length(30).Nullable()
		table.String("specialty").Length(120).Nullable()
		table.String("color").Length(16).Default("#0f766e")
		table.Decimal("commission_rate", 5, 2).Default(40)
		table.Boolean("active").Default(true)
		table.Boolean("accepts_online_booking").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_stylist_hours", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stylist_id").References("salon_stylists").CascadeOnDelete()
		table.Integer("weekday")
		table.Integer("start_min")
		table.Integer("end_min")
		table.Integer("break_start_min").Nullable()
		table.Integer("break_end_min").Nullable()
		table.Boolean("active").Default(true)

		table.Unique("stylist_id", "weekday")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "salon_blocks", func(table *schema.Blueprint) {
		table.ID()
		// Sin estilista es un cierre de todo el salón: feriado, viaje o fumigación.
		table.ForeignID("stylist_id").Nullable().References("salon_stylists").CascadeOnDelete()
		table.String("block_date").Length(10)
		table.Integer("start_min").Nullable()
		table.Integer("end_min").Nullable()
		table.String("reason").Length(200).Nullable()
		table.Timestamp("created_at").Nullable()

		table.Index("block_date", "stylist_id")
	})
}
