package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La bitácora guarda cada corrección hecha sobre algo ya cobrado: quién, desde
// dónde, por qué, y cómo estaba antes y después. Copia el nombre y el correo de
// quien corrigió para que el rastro sobreviva aunque se borre la cuenta. El
// cierre de caja de un día corregido queda marcado hasta que se vuelva a cerrar.
func createAuditLogsTable(ctx context.Context) error {
	err := schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("user_name").Length(255)
		table.String("user_email").Length(255)
		table.String("user_scope").Length(30).Nullable()
		table.String("action").Length(40)
		table.String("subject_type").Length(40)
		table.BigInteger("subject_id")
		table.String("subject_label").Length(80)
		table.String("reason").Length(400)
		table.Text("before")
		table.Text("after")
		table.String("ip_address").Length(45).Nullable()
		table.String("user_agent").Length(255).Nullable()
		table.Timestamp("created_at").Nullable()

		table.Index("subject_type", "subject_id")
		table.Index("created_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "salon_cash_closures", func(table *schema.Blueprint) {
		table.Timestamp("stale_at").Nullable()
	})
}
