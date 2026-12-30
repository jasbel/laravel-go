package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Cada aviso del banco busca su pago por esta referencia, y dos pagos con la
// misma acreditarían un solo cobro en el pedido equivocado.
func addUniqueQRReferenceToPaymentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.Unique("qr_reference")
	})
}
