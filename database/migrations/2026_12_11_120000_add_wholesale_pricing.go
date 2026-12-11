package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El mayoreo: el producto gana un precio de docena (cero significa que no se
// vende por mayor), cada cliente puede tener el suyo, y las reglas guardan el
// precio que la pantalla de captura sugiere por categoría y rango de tallas.
// La línea del pedido recuerda de qué paquete salió, porque una docena surtida
// deja una línea por talla.
func addWholesalePricing(ctx context.Context) error {
	err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Decimal("dozen_price", 10, 2).Default(0)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "order_items", func(table *schema.Blueprint) {
		table.Integer("pack_units").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "price_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Nullable().References("categories").CascadeOnDelete()
		table.String("keyword").Length(100).Nullable()
		table.String("from_size").Length(20).Nullable()
		table.String("to_size").Length(20).Nullable()
		table.Decimal("unit_price", 10, 2)
		table.Decimal("dozen_price", 10, 2)

		table.Index("category_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "customer_prices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.Decimal("dozen_price", 10, 2)

		table.Unique("user_id", "product_id")
	})
}
