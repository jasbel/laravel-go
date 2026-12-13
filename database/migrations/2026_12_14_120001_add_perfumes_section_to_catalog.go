package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Separa la sección textil ("apparel") de la sección de perfumería ("perfumes")
// en categorías, productos y opciones de entrega, agregando los atributos de
// perfumería y los precios privados (costo y precio mínimo) que solo ve el panel.
func addPerfumesSectionToCatalog(ctx context.Context) error {
	err := schema.Alter(ctx, "categories", func(table *schema.Blueprint) {
		table.String("section").Length(30).Default("apparel")
		table.Index("section")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("section").Length(30).Default("apparel")
		table.String("brand").Length(100).Nullable()
		table.String("gender").Length(30).Nullable()
		table.String("fragrance_type").Length(80).Nullable()
		table.String("volume").Length(40).Nullable()
		table.Decimal("catalog_price", 10, 2).Nullable()
		table.Decimal("cost_price", 10, 2).Nullable()
		table.Decimal("min_price", 10, 2).Nullable()
		table.Boolean("auto_approve_offers").Default(false)

		table.Index("section", "status", "is_active")
		table.Index("section", "brand")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "delivery_options", func(table *schema.Blueprint) {
		table.String("section").Length(30).Nullable()
		table.Boolean("is_personal").Default(true)
	})
	if err != nil {
		return err
	}

	// Las opciones generales sin ciudad (correo o encomienda) no son entrega personal.
	_, err = db.Table("delivery_options").
		WhereNull("city").
		Update(ctx, db.Values{"is_personal": false})

	return err
}
