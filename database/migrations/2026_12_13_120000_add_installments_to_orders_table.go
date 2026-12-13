package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Los clientes de la tienda pagan por partes: se llevan la ropa y abonan de a
// poco. paid_amount es cuánto lleva cobrado un pedido, así que el saldo es lo
// que le falta y la deuda de un cliente es la suma de los saldos de sus pedidos.
//
// kind separa los pedidos de la tienda de las deudas que los clientes traían de
// antes del sistema, que se cargan a mano sin prendas.
func addInstallmentsToOrdersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "orders", func(table *schema.Blueprint) {
		table.Decimal("paid_amount", 10, 2).Default(0)
		table.String("kind").Default("store")

		table.Index("kind")
	})
	if err != nil {
		return err
	}

	// Los pedidos que ya estaban pagados se cobraron completos, o aparecerían
	// como deuda desde el día uno.
	_, err = db.Table("orders").
		WhereEq("status", "paid").
		Update(ctx, db.Values{"paid_amount": db.Raw("total")})

	return err
}
