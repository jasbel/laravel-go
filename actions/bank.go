package actions

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/acquirer"
	"app/models"
)

// BankReceipt es un cobro que el banco da por recibido junto al pago de la
// tienda al que corresponde, si lo hay.
type BankReceipt struct {
	acquirer.Receipt
	Payment *models.Payment `json:"payment"`
}

// BankReceipts cruza los QR que el banco cobró en un día con los pagos de la
// tienda, sin cambiar ninguno: es lo que se mira antes de conciliar.
func BankReceipts(ctx context.Context, day time.Time) ([]BankReceipt, error) {
	provider, err := acquirerOf(ctx)
	if err != nil {
		return nil, err
	}

	receipts, err := provider.PaidOn(ctx, day)
	if err != nil {
		return nil, err
	}

	matched := make([]BankReceipt, 0, len(receipts))
	for _, receipt := range receipts {
		row := BankReceipt{Receipt: receipt}

		payment, err := model.Query[models.Payment]().WhereEq("qr_reference", receipt.Reference).Latest("id").First(ctx)
		if db.IsNotFound(err) {
			slog.WarnContext(ctx, "El banco cobró un QR que la tienda no conoce.", "qr", receipt.Reference)
			matched = append(matched, row)
			continue
		}
		if err != nil {
			return nil, err
		}

		row.Payment = &payment
		matched = append(matched, row)
	}

	return matched, nil
}

// ReconcileDay acredita los QR que el banco cobró en un día y que ni el aviso
// ni el barrido alcanzaron a ver.
func ReconcileDay(ctx context.Context, day time.Time) ([]BankReceipt, error) {
	receipts, err := BankReceipts(ctx, day)
	if err != nil {
		return nil, err
	}

	for _, row := range receipts {
		if row.Payment == nil {
			continue
		}
		if err := credit(ctx, row.Payment, row.Receipt); err != nil && !errors.Is(err, errResolved) {
			slog.ErrorContext(ctx, "Conciliando un cobro del banco.", "payment_id", row.Payment.ID, "error", err)
		}
	}

	return receipts, nil
}

// BankTotal es lo que el banco cobró en una moneda.
type BankTotal struct {
	Currency string          `json:"currency"`
	Amount   numeric.Decimal `json:"amount"`
	Count    int             `json:"count"`
}

// BankTotals suma los cobros por moneda, en el orden en que aparece cada una:
// bolivianos y dólares no se suman entre sí.
func BankTotals(receipts []BankReceipt) []BankTotal {
	totals := []BankTotal{}
	at := map[string]int{}
	for _, row := range receipts {
		i, ok := at[row.Currency]
		if !ok {
			i = len(totals)
			at[row.Currency] = i
			totals = append(totals, BankTotal{Currency: row.Currency})
		}
		totals[i].Amount = totals[i].Amount.Add(row.Amount)
		totals[i].Count++
	}
	for i := range totals {
		totals[i].Amount = models.Bolivianos(totals[i].Amount)
	}

	return totals
}

// ReconcileBank repasa ayer y hoy, para que un cobro de medianoche no se pierda.
func ReconcileBank(ctx context.Context) error {
	if _, err := acquirerOf(ctx); err != nil {
		return nil
	}

	today := date.Now(ctx).In(models.SalonLocation())
	for _, day := range []time.Time{today.AddDate(0, 0, -1), today} {
		if _, err := ReconcileDay(ctx, day); err != nil {
			return err
		}
	}

	return nil
}

// credit acredita lo que Reconcile no mira: un comprobante subido sobre un QR
// que el banco sí cobró, y un pago rechazado cuyo dinero llegó igual.
func credit(ctx context.Context, payment *models.Payment, receipt acquirer.Receipt) error {
	switch {
	case payment.Status == models.PaymentPending || payment.Status == models.PaymentExpired:
		return Reconcile(ctx, payment)
	case payment.Status == models.PaymentRejected:
		// Quien lo rechazó ya sabía que el banco lo había cobrado.
		if payment.QRCollectedAt != nil {
			return nil
		}

		return sendToReview(ctx, payment, "El banco cobró el QR de un pago rechazado.")
	case payment.Status == models.PaymentReview && payment.Kind == models.PaymentVoucher && receipt.Amount.Equal(payment.Amount):
		order, err := model.Find[models.Order](ctx, payment.OrderID)
		if err != nil || !order.HasDebt() || receipt.Currency != order.Currency || payment.Amount.Cmp(models.Bolivianos(order.Balance())) > 0 {
			return err
		}

		return applyPayment(ctx, payment, nil)
	}

	return nil
}

// CanCancelQR dice si el QR de un pago todavía se podría pagar.
func CanCancelQR(ctx context.Context, payment models.Payment) bool {
	return payment.QRReference != nil &&
		payment.QRCancelledAt == nil &&
		payment.QRCollectedAt == nil &&
		payment.Status != models.PaymentPaid &&
		payment.ExpiresAt != nil &&
		!payment.ExpiresAt.Before(date.Now(ctx).Add(-latePaymentWindow))
}

// CancelQR anula un QR a pedido de la tienda, sin cancelar el pedido.
func CancelQR(ctx context.Context, payment *models.Payment) error {
	provider, err := acquirerOf(ctx)
	if err != nil {
		return err
	}
	// Puede que lo hayan pagado desde que se abrió la pantalla.
	if err := Reconcile(ctx, payment); err != nil {
		return err
	}
	if !CanCancelQR(ctx, *payment) {
		return web.Errorf(http.StatusConflict, "Este QR ya no se puede anular.")
	}

	if err := cancelAt(ctx, provider, *payment.QRReference); err != nil {
		slog.WarnContext(ctx, "No se pudo anular un QR.", "payment_id", payment.ID, "error", err)

		return web.Errorf(http.StatusConflict, "El banco no anuló el QR. Puede que ya esté pagado.")
	}

	return markCancelled(ctx, payment)
}

// annulQRs anula en el banco los QR del pedido que todavía se podrían pagar.
// Si el banco se niega (porque ya lo cobró, por ejemplo) el pago queda como
// estaba, la conciliación se ocupa del dinero, y refused avisa que hay un QR
// que el cliente quizás ya pagó o todavía puede pagar.
func annulQRs(ctx context.Context, orderID int64) (refused bool, err error) {
	provider, err := acquirerOf(ctx)
	if err != nil {
		return false, nil
	}

	now := date.Now(ctx)
	payments, err := model.Query[models.Payment]().
		WhereEq("order_id", orderID).
		Where("status", "!=", models.PaymentPaid).
		WhereNotNull("qr_reference").
		WhereNull("qr_cancelled_at").
		WhereNull("qr_collected_at").
		Where("expires_at", ">=", now.Add(-latePaymentWindow)).
		Get(ctx)
	if err != nil {
		return false, err
	}

	for i := range payments {
		if err := cancelAt(ctx, provider, *payments[i].QRReference); err != nil {
			slog.WarnContext(ctx, "No se pudo anular un QR.", "payment_id", payments[i].ID, "error", err)
			// Pasado su día de vencimiento el banco ya no lo cobra.
			if models.SalonDate(*payments[i].ExpiresAt) >= models.SalonToday(ctx) {
				refused = true
			}
			continue
		}

		if err := markCancelled(ctx, &payments[i]); err != nil {
			return false, err
		}
	}

	return refused, nil
}

// closeQR anula en el banco el QR que un pago pendiente todavía espera. Deja la
// anulación en payment, sin guardarla, y dice si hubo algo que anular.
func closeQR(ctx context.Context, payment *models.Payment) (bool, error) {
	if payment.Status != models.PaymentPending || payment.QRReference == nil || payment.QRCancelledAt != nil {
		return false, nil
	}
	provider, err := acquirerOf(ctx)
	if err != nil {
		return false, nil
	}

	if err := cancelAt(ctx, provider, *payment.QRReference); err != nil {
		slog.WarnContext(ctx, "No se pudo anular un QR.", "payment_id", payment.ID, "error", err)
		// Pasado su día de vencimiento el banco ya no lo cobra.
		if payment.ExpiresAt != nil && models.SalonDate(*payment.ExpiresAt) < models.SalonToday(ctx) {
			return false, nil
		}

		return false, web.Errorf(http.StatusConflict, "El banco no anuló el QR de este pago: puede que el cliente ya lo haya pagado. Espera unos minutos y vuelve a abrir el pago.")
	}

	now := date.Now(ctx)
	payment.QRCancelledAt = &now

	return true, nil
}

// cancelAt anula un QR. Uno que el adquirente no conoce tampoco se puede pagar.
func cancelAt(ctx context.Context, provider acquirer.Provider, reference string) error {
	if err := provider.Cancel(ctx, reference); err != nil && !errors.Is(err, acquirer.ErrNotFound) {
		return err
	}

	return nil
}

func markCancelled(ctx context.Context, payment *models.Payment) error {
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		// El pago pudo cambiar mientras el banco contestaba.
		if err := model.Refresh(ctx, payment); err != nil {
			return err
		}

		payment.QRCancelledAt = &now
		// Pendiente y anulado, el barrido lo daría por rechazado y avisaría al cliente.
		if payment.Status == models.PaymentPending {
			payment.Status = models.PaymentExpired
		}

		return model.Save(ctx, payment)
	})
}
