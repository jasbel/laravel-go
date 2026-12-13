package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Extiende orders y order_items para separar pedidos de perfumería, soportar
// pago contra entrega en Cochabamba y guardar el acuerdo de rebaja y el costo
// real de cada producto al momento de la venta.
func addPerfumesToOrdersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.String("section").Length(30).Default("apparel")
		table.String("payment_mode").Length(24).Default("prepaid")
		table.ForeignID("price_agreement_id").Nullable().References("price_agreements").NullOnDelete()
		table.Decimal("original_total", 10, 2).Nullable()
		table.Decimal("discount_amount", 10, 2).Default(0)
		table.String("agreement_note").Length(300).Nullable()

		table.Index("section", "status", "created_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "order_items", func(table *schema.Blueprint) {
		table.Decimal("original_unit_price", 10, 2).Nullable()
		table.Decimal("cost_unit_price", 10, 2).Nullable()
	})
}
