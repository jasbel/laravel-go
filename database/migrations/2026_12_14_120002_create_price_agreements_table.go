package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// price_agreements automatiza las rebajas acordadas con los clientes: tanto las
// propuestas enviadas desde la vitrina (auto-aprobadas sobre el piso o revisadas
// por la vendedora) como los enlaces de precio especial creados para WhatsApp.
func createPriceAgreementsTable(ctx context.Context) error {
	err := schema.Create(ctx, "price_agreements", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Length(16).Unique()
		table.String("token").Length(64).Nullable().Unique()
		table.String("section").Length(30).Default("perfumes")
		table.String("source").Length(24)
		table.String("status").Length(24)
		table.Boolean("auto_approved").Default(false)
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("customer_name").Length(150).Nullable()
		table.String("customer_phone").Length(30).Nullable()
		table.Decimal("original_total", 10, 2)
		table.Decimal("proposed_total", 10, 2).Nullable()
		table.Decimal("agreed_total", 10, 2).Nullable()
		table.Decimal("cost_total", 10, 2).Nullable()
		table.String("customer_note").Length(400).Nullable()
		table.String("seller_note").Length(400).Nullable()
		table.ForeignID("reviewed_by_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("reviewed_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.ForeignID("redeemed_order_id").Nullable().References("orders").NullOnDelete()
		table.Timestamp("redeemed_at").Nullable()
		table.Timestamps()

		table.Index("section", "status", "created_at")
		table.Index("customer_phone", "status")
		table.Index("expires_at")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "price_agreement_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("price_agreement_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("variant_id").Nullable().References("product_variants").NullOnDelete()
		table.String("product_name").Length(255)
		table.String("presentation").Length(60)
		table.Integer("quantity")
		table.Decimal("regular_unit_price", 10, 2)
		table.Decimal("agreed_unit_price", 10, 2)
		table.Decimal("cost_unit_price", 10, 2).Nullable()

		table.Index("price_agreement_id")
	})
}
