package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Una marca es una tienda propia con su dominio (nasdix.asbel.dev) que solo
// muestra sus productos. La tienda general los muestra todos, así que el
// producto es uno solo y su stock se descuenta venda quien venda. Sin marca, el
// producto es de la tienda general y solo se ve allí.
func createShopsTable(ctx context.Context) error {
	err := schema.Create(ctx, "shops", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(60)
		table.String("slug").Length(60).Unique()
		table.String("domain").Length(120).Unique()
		table.String("tagline").Length(160).Nullable()
		table.String("logo_path").Length(255).Nullable()
		table.String("accent_color").Length(7).Nullable()
		table.String("dark_color").Length(7).Nullable()
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.ForeignID("shop_id").Nullable().References("shops").NullOnDelete()
		table.Index("shop_id")
	})
	if err != nil {
		return err
	}

	// El pedido recuerda en qué tienda se hizo, que es lo que el panel muestra y
	// por donde se lo filtra.
	return schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.ForeignID("shop_id").Nullable().References("shops").NullOnDelete()
	})
}
