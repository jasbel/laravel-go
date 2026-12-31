package actions

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/rules"
)

// SalonRefundRequest es anticipo que se le devuelve a una clienta.
type SalonRefundRequest struct {
	Amount numeric.Decimal
	Method string
	Reason string
}

// RefundSalonAppointment devuelve parte o todo lo pagado por una cita que no se
// hizo. Sale de la caja de hoy.
func RefundSalonAppointment(ctx context.Context, appointment *models.SalonAppointment, request SalonRefundRequest) error {
	if appointment.Status != models.SalonCancelled && appointment.Status != models.SalonNoShow {
		return web.Errorf(http.StatusConflict, "Solo se devuelve plata de una cita cancelada o a la que no llegó.")
	}

	amount := models.Bolivianos(request.Amount)
	if amount.Sign() <= 0 {
		return rules.Fail("amount", "Escribe cuánto se le devuelve.")
	}
	if !isSalonOutflow(request.Method) {
		return rules.Fail("method", "Elige cómo se le devolvió.")
	}
	reason := strings.TrimSpace(request.Reason)
	if utf8.RuneCountInString(reason) < 5 {
		return rules.Fail("reason", "Escribe por qué se le devuelve.")
	}

	today := models.SalonToday(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		// Se relee dentro de la transacción para no devolver dos veces lo mismo.
		fresh, err := model.Query[models.SalonAppointment]().WhereEq("id", appointment.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if amount.Cmp(fresh.Refundable()) > 0 {
			return rules.Fail("amount", "Solo quedan "+models.Bolivianos(fresh.Refundable()).String()+" Bs por devolver.")
		}

		if err := model.Create(ctx, &models.SalonRefund{
			AppointmentID: appointment.ID,
			Amount:        amount,
			Method:        request.Method,
			Reason:        reason,
			RefundDate:    today,
			CreatedByID:   salonActor(ctx),
		}); err != nil {
			return err
		}
		if _, err := model.Query[models.SalonCashClosure]().
			WhereEq("closure_date", today).
			Update(ctx, db.Values{"stale_at": date.Now(ctx)}); err != nil {
			return err
		}

		return model.Update(ctx, appointment, db.Values{"refunded_amount": models.Bolivianos(fresh.RefundedAmount.Add(amount))})
	})
}
