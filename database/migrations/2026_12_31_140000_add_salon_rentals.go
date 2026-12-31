package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El alquiler del salón: el catálogo de prendas y accesorios, las reservas con
// sus líneas y la plata (alquiler y garantía). De paso, la foto de los productos.
func addSalonRentals(ctx context.Context) error {
	err := schema.Create(ctx, "salon_rental_items", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(160)
		table.String("category").Length(60)
		table.String("description").Length(500).Nullable()
		table.String("image_path").Nullable()
		table.Decimal("price", 10, 2)
		table.Decimal("deposit", 10, 2).Default(0)
		table.Integer("units").Default(1)
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_rentals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("client_id").Nullable().References("salon_clients").NullOnDelete()
		table.String("client_name").Length(150)
		table.String("client_phone").Length(8)
		table.String("pickup_date").Length(10)
		table.String("due_date").Length(10)
		table.String("delivered_date").Length(10).Nullable()
		table.String("returned_date").Length(10).Nullable()
		table.String("status").Length(16)
		table.Decimal("total", 10, 2)
		table.Decimal("paid_amount", 10, 2).Default(0)
		table.Decimal("refunded_amount", 10, 2).Default(0)
		table.Decimal("deposit_received", 10, 2).Default(0)
		table.Decimal("deposit_returned", 10, 2).Default(0)
		table.Decimal("retained_amount", 10, 2).Default(0)
		table.String("retained_reason").Length(255).Nullable()
		table.String("notes").Length(400).Nullable()
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("status")
		table.Index("pickup_date")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_rental_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("rental_id").References("salon_rentals").CascadeOnDelete()
		table.ForeignID("item_id").Nullable().References("salon_rental_items").NullOnDelete()
		table.String("item_name").Length(160)
		table.Integer("quantity").Default(1)
		table.Decimal("price", 10, 2)
		table.Timestamps()

		table.Index("rental_id")
		table.Index("item_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "salon_rental_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("rental_id").References("salon_rentals").CascadeOnDelete()
		table.String("kind").Length(16)
		table.Decimal("amount", 10, 2)
		table.String("method").Length(16)
		table.String("note").Length(255).Nullable()
		table.String("paid_date").Length(10)
		table.ForeignID("created_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Index("rental_id")
		table.Index("paid_date")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "salon_products", func(table *schema.Blueprint) {
		table.String("image_path").Nullable()
	})
}
