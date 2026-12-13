package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// kind dice por dónde entró cada abono, que es lo primero que se pregunta quien
// revisa la cuenta de un cliente: el QR del banco, un comprobante que el cliente
// mandó, o plata que la tienda cobró en mano.
func addKindToPaymentsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "payments", func(table *schema.Blueprint) {
		table.String("kind").Default("manual")
	})
	if err != nil {
		return err
	}

	if _, err := db.Table("payments").WhereNotNull("qr_reference").Update(ctx, db.Values{"kind": "qr"}); err != nil {
		return err
	}

	// El comprobante gana: un QR al que el cliente le subió su captura entró
	// como comprobante, y es a mano como se resolvió.
	_, err = db.Table("payments").WhereNotNull("voucher_path").Update(ctx, db.Values{"kind": "voucher"})

	return err
}
