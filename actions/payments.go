package actions

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/acquirer"
	"app/models"
	"app/services"
)

// CreateQR asks the acquirer for a QR the customer can scan, or returns the one still valid.
func CreateQR(ctx context.Context, order *models.Order) (models.Payment, bool, error) {
	provider, err := acquirerOf(ctx)
	if err != nil {
		return models.Payment{}, false, err
	}

	if err := Sync(ctx, order); err != nil {
		return models.Payment{}, false, err
	}
	if !order.IsPending() {
		return models.Payment{}, false, web.Errorf(http.StatusConflict, "El pedido %s ya no espera un pago.", order.Code())
	}

	open, err := OpenPayment(ctx, order)
	if err != nil {
		return models.Payment{}, false, err
	}
	if open != nil {
		if open.Status == models.PaymentReview {
			return models.Payment{}, false, web.Errorf(http.StatusConflict, "El comprobante del pedido %s está en revisión.", order.Code())
		}

		return *open, false, nil
	}

	expiresAt := date.Now(ctx).Add(services.From(ctx).QRExpiresIn)
	charge, err := provider.Create(ctx, acquirer.Charge{
		Amount:    order.Total,
		Currency:  order.Currency,
		Order:     order.Code(),
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return models.Payment{}, false, fmt.Errorf("creating the QR charge of order %s: %w", order.Code(), err)
	}

	payment := models.Payment{
		OrderID:     order.ID,
		Amount:      order.Total,
		Status:      models.PaymentPending,
		QRReference: &charge.Reference,
		QRPayload:   &charge.Payload,
		ExpiresAt:   &expiresAt,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return models.Payment{}, false, err
	}

	return payment, true, nil
}

// Sync asks the acquirer about the order's payments that may still be waiting for
// the bank, then reloads the order, since a payment may have just completed it.
func Sync(ctx context.Context, order *models.Order) error {
	payments, err := model.Related[models.Payment](order, "payments").WhereEq("status", models.PaymentPending).Get(ctx)
	if err != nil {
		return err
	}

	for i := range payments {
		if err := Reconcile(ctx, &payments[i]); err != nil {
			return err
		}
	}

	return model.Refresh(ctx, order)
}

// Reconcile moves a payment to the state its acquirer reports. The acquirer's
// answer is the only proof of payment: a callback from the bank only triggers it.
func Reconcile(ctx context.Context, payment *models.Payment) error {
	if payment.QRReference == nil {
		return nil
	}
	if payment.Status != models.PaymentPending && payment.Status != models.PaymentExpired {
		return nil
	}

	provider, err := acquirerOf(ctx)
	if err != nil {
		return err
	}

	status, err := provider.Status(ctx, *payment.QRReference)
	if errors.Is(err, acquirer.ErrNotFound) {
		status, err = acquirer.ChargeStatus{State: acquirer.Pending}, nil
	}
	if err != nil {
		return fmt.Errorf("asking the acquirer about charge %s: %w", *payment.QRReference, err)
	}

	switch status.State {
	case acquirer.Paid:
		return settle(ctx, payment, status.AmountPaid)
	case acquirer.Rejected:
		if payment.Status == models.PaymentExpired {
			return nil
		}

		return decline(ctx, payment, nil, status.Reason)
	case acquirer.Pending:
		if payment.Status == models.PaymentPending && date.Now(ctx).After(*payment.ExpiresAt) {
			payment.Status = models.PaymentExpired

			return model.Save(ctx, payment)
		}
	}

	return nil
}

// AttachVoucher keeps the receipt the customer paid with and queues the payment
// for a person to confirm. method es la forma de pago a la que el cliente dice
// haber pagado, cuando eligió una de las que la tienda atiende a mano.
func AttachVoucher(ctx context.Context, order *models.Order, voucher *web.Upload, note *string, method *int64) (models.Payment, error) {
	if err := Sync(ctx, order); err != nil {
		return models.Payment{}, err
	}
	if !order.IsPending() {
		return models.Payment{}, web.Errorf(http.StatusConflict, "El pedido %s ya no espera un pago.", order.Code())
	}

	open, err := OpenPayment(ctx, order)
	if err != nil {
		return models.Payment{}, err
	}
	if open != nil && open.Status == models.PaymentReview {
		return models.Payment{}, web.Errorf(http.StatusConflict, "Ya recibimos el comprobante del pedido %s y está en revisión.", order.Code())
	}

	path, err := voucher.Store(ctx, storage.From(ctx), "vouchers")
	if err != nil {
		return models.Payment{}, fmt.Errorf("storing the voucher of order %s: %w", order.Code(), err)
	}

	reason := voucherReason(ctx, method)
	if open == nil {
		payment := models.Payment{
			OrderID:         order.ID,
			Amount:          order.Total,
			Status:          models.PaymentReview,
			VoucherPath:     &path,
			VoucherNote:     note,
			PaymentMethodID: method,
			ReviewReason:    &reason,
		}
		if err := model.Create(ctx, &payment); err != nil {
			storage.From(ctx).Delete(ctx, path)

			return models.Payment{}, err
		}
		notifyPaymentReview(ctx, &payment, reason)

		return payment, nil
	}

	open.Status = models.PaymentReview
	open.VoucherPath = &path
	open.VoucherNote = note
	open.PaymentMethodID = method
	open.ReviewReason = &reason
	if err := model.Save(ctx, open); err != nil {
		storage.From(ctx).Delete(ctx, path)

		return models.Payment{}, err
	}
	notifyPaymentReview(ctx, open, reason)

	return *open, nil
}

// voucherReason dice a quien revisa por dónde entró el dinero, que es lo
// primero que necesita para buscarlo.
func voucherReason(ctx context.Context, method *int64) string {
	if method == nil {
		return "El cliente envió su comprobante."
	}

	chosen, err := model.Find[models.PaymentMethod](ctx, *method)
	if err != nil {
		return "El cliente envió su comprobante."
	}

	return "El cliente envió su comprobante de un pago a " + chosen.Label() + "."
}

// VerifyPayment is the reviewer's word that the money arrived, when the acquirer can't confirm it.
func VerifyPayment(ctx context.Context, payment *models.Payment, reviewer *models.User) error {
	if !payment.IsOpen() {
		return web.Errorf(http.StatusConflict, "Este pago ya fue resuelto.")
	}

	return markPaid(ctx, payment, reviewer)
}

// RejectPayment is the reviewer's word that the money never arrived in full.
func RejectPayment(ctx context.Context, payment *models.Payment, reviewer *models.User, reason string) error {
	if !payment.IsOpen() {
		return web.Errorf(http.StatusConflict, "Este pago ya fue resuelto.")
	}

	return decline(ctx, payment, reviewer, reason)
}

// OpenPayment loads the payment of an order that still waits for the bank or for a review.
func OpenPayment(ctx context.Context, order *models.Order) (*models.Payment, error) {
	payment, err := model.Related[models.Payment](order, "payments").
		WhereIn("status", []models.PaymentStatus{models.PaymentPending, models.PaymentReview}).
		Latest("id").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

// Sweep asks the acquirer about the charges a customer may have paid after they
// stopped waiting, then cancels the orders nobody paid in time.
func Sweep(ctx context.Context) error {
	if services.From(ctx).QR != nil {
		payments, err := model.Query[models.Payment]().
			WhereIn("status", []models.PaymentStatus{models.PaymentPending, models.PaymentExpired}).
			Get(ctx)
		if err != nil {
			return err
		}

		for i := range payments {
			if err := Reconcile(ctx, &payments[i]); err != nil {
				slog.ErrorContext(ctx, "Sweep: reconciling a payment.", "payment_id", payments[i].ID, "error", err)
			}
		}
	}

	return cancelAbandoned(ctx)
}

func cancelAbandoned(ctx context.Context) error {
	underReview := model.Query[models.Payment]().WhereEq("status", models.PaymentReview).Select("order_id")
	deadline := date.Now(ctx).Add(-services.From(ctx).AbandonAfter)

	orders, err := model.Query[models.Order]().
		WhereEq("status", models.OrderPending).
		WhereLt("created_at", deadline).
		WhereNotIn("id", underReview).
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range orders {
		if err := CancelOrder(ctx, &orders[i]); err != nil && web.StatusOf(err) != http.StatusConflict {
			return err
		}
	}

	return nil
}

func acquirerOf(ctx context.Context) (acquirer.Provider, error) {
	provider := services.From(ctx).QR
	if provider == nil {
		return nil, web.Errorf(http.StatusServiceUnavailable, "No hay ningún adquirente QR configurado (QR_PROVIDER).")
	}

	return provider, nil
}

// settle records money the acquirer collected. A person decides when the amount
// disagrees with the charge, or when the order no longer waits for it.
func settle(ctx context.Context, payment *models.Payment, paid numeric.Decimal) error {
	if !paid.Equal(payment.Amount) {
		return sendToReview(ctx, payment, fmt.Sprintf("El banco cobró Bs %s pero el cobro era de Bs %s.", models.Bolivianos(paid), models.Bolivianos(payment.Amount)))
	}

	order, err := model.Find[models.Order](ctx, payment.OrderID)
	if err != nil {
		return err
	}
	if !order.IsPending() {
		return sendToReview(ctx, payment, fmt.Sprintf(
			"El banco cobró un QR del pedido %s, que ya estaba resuelto. Revisa si hay que devolver el dinero.",
			order.Code(),
		))
	}

	return markPaid(ctx, payment, nil)
}

func markPaid(ctx context.Context, payment *models.Payment, reviewer *models.User) error {
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Find[models.Order](ctx, payment.OrderID)
		if err != nil {
			return err
		}
		if !order.IsPending() {
			return web.Errorf(http.StatusConflict, "El pedido %s ya no espera un pago.", order.Code())
		}

		payment.Status = models.PaymentPaid
		payment.PaidAt = &now
		recordReview(payment, reviewer, &now)
		if err := model.Save(ctx, payment); err != nil {
			return err
		}

		order.Status = models.OrderPaid
		order.PaidAt = &now
		if err := model.Save(ctx, &order); err != nil {
			return err
		}

		// Queued inside the transaction, so a rollback discards the email.
		notifyOrderPaid(ctx, &order)

		return nil
	})
}

func decline(ctx context.Context, payment *models.Payment, reviewer *models.User, reason string) error {
	if reason == "" {
		reason = "El banco rechazó el cobro."
	}

	now := date.Now(ctx)
	payment.Status = models.PaymentRejected
	payment.RejectionReason = &reason
	recordReview(payment, reviewer, &now)

	if err := model.Save(ctx, payment); err != nil {
		return err
	}

	notifyPaymentRejected(ctx, payment, reason)

	return nil
}

func sendToReview(ctx context.Context, payment *models.Payment, reason string) error {
	payment.Status = models.PaymentReview
	payment.ReviewReason = &reason

	if err := model.Save(ctx, payment); err != nil {
		return err
	}

	notifyPaymentReview(ctx, payment, reason)

	return nil
}

func recordReview(payment *models.Payment, reviewer *models.User, at *time.Time) {
	if reviewer == nil {
		return
	}

	payment.ReviewedByID = &reviewer.ID
	payment.ReviewedAt = at
}
