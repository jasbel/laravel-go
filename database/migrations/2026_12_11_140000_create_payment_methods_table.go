package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las formas de pago que la tienda atiende a mano: el QR simple que sube al
// backoffice y las cuentas bancarias que el cliente copia en su banco. El pago
// recuerda a cuál dijo el cliente que transfirió, para que quien revise el
// comprobante sepa dónde buscar el dinero.
func createPaymentMethodsTable(ctx context.Context) error {
	err := schema.Create(ctx, "payment_methods", func(table *schema.Blueprint) {
		table.ID()
		table.Enum("kind", "qr", "bank")
		table.String("bank").Length(100)
		table.String("holder").Length(150)
		table.String("document").Length(30).Nullable()
		table.String("account").Length(40).Nullable()
		table.String("account_kind").Length(40).Nullable()
		table.String("image_path").Nullable()
		table.Text("note").Nullable()
		table.Boolean("active").Default(true)
		table.Timestamps()

		table.Index("active")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.ForeignID("payment_method_id").Nullable().References("payment_methods").NullOnDelete()
	})
}
