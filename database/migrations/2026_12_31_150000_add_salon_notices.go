package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Las marcas de los avisos del salón: qué reserva ya se vio, a qué clienta se le
// recordó y a qué especialista se le avisó. Lo anterior nace ya atendido para que
// no aparezca como pendiente.
func addSalonNotices(ctx context.Context) error {
	err := schema.Alter(ctx, "salon_appointments", func(table *schema.Blueprint) {
		table.Timestamp("seen_at").Nullable()
		table.Timestamp("reminder_sent_at").Nullable()
		table.Timestamp("stylist_notified_at").Nullable()
		// Quien tenía la cita antes de moverla y todavía no se enteró.
		table.ForeignID("moved_from_stylist_id").Nullable().References("salon_stylists").NullOnDelete()
	})
	if err != nil {
		return err
	}

	now := time.Now()
	_, err = db.Table("salon_appointments").
		WhereNull("seen_at").
		Update(ctx, db.Values{"seen_at": now, "reminder_sent_at": now, "stylist_notified_at": now})

	return err
}
