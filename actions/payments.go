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
	"app/rules"
	"app/services"
)

// CreateQR asks the acquirer for a QR the customer can scan, or returns the one
// still valid. amount es cuánto quiere abonar el cliente, y nil es todo el saldo.
func CreateQR(ctx context.Context, order *models.Order, amount *numeric.Decimal) (models.Payment, bool, error) {
	provider, err := acquirerOf(ctx)
	if err != nil {
		return models.Payment{}, false, err
	}

	if err := Sync(ctx, order); err != nil {
		return models.Payment{}, false, err
	}

	open, err := payable(ctx, order)
	if err != nil {
		return models.Payment{}, false, err
	}
	if open != nil {
		return *open, false, nil
	}

	installment, err := installment(ctx, order, amount)
	if err != nil {
		return models.Payment{}, false, err
	}

	// Los QR anteriores del pedido dejan de servir antes de entregar uno nuevo.
	if err := annulQRs(ctx, order.ID); err != nil {
		return models.Payment{}, false, err
	}

	expiresAt := date.Now(ctx).Add(services.From(ctx).QRExpiresIn)
	charge, err := provider.Create(ctx, acquirer.Charge{
		Amount:    installment,
		Currency:  order.Currency,
		Order:     order.Code(),
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return models.Payment{}, false, fmt.Errorf("creating the QR charge of order %s: %w", order.Code(), err)
	}

	payment := models.Payment{
		OrderID:     order.ID,
		Amount:      installment,
		Status:      models.PaymentPending,
		Kind:        models.PaymentQR,
		QRReference: &charge.Reference,
		QRPayload:   &charge.Payload,
		ExpiresAt:   &expiresAt,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return models.Payment{}, false, err
	}

	return payment, true, nil
}

// payable reports whether an order can take another installment right now, and
// returns the payment the customer should finish instead of starting a new one.
func payable(ctx context.Context, order *models.Order) (*models.Payment, error) {
	if !order.HasDebt() {
		if order.Status == models.OrderCancelled {
			return nil, web.Errorf(http.StatusConflict, "El pedido %s está cancelado.", order.Code())
		}

		return nil, web.Errorf(http.StatusConflict, "El pedido %s ya está pagado.", order.Code())
	}

	open, err := OpenPayment(ctx, order)
	if err != nil {
		return nil, err
	}
	if open != nil && open.Status == models.PaymentReview {
		return nil, web.Errorf(http.StatusConflict, "El comprobante del pedido %s está en revisión.", order.Code())
	}

	return open, nil
}

// installment es el abono que se va a cobrar: el monto que pidió el cliente, o
// todo el saldo cuando no pidió ninguno. Un abono tiene que caber en el saldo, y
// el primero de un pedido de la tienda tiene que cubrir el anticipo que pide.
func installment(ctx context.Context, order *models.Order, amount *numeric.Decimal) (numeric.Decimal, error) {
	balance := models.Bolivianos(order.Balance())
	if amount == nil {
		return balance, nil
	}

	wanted := models.Bolivianos(*amount)
	if wanted.Sign() <= 0 {
		return numeric.Decimal{}, rules.Fail("amount", "Escribe cuánto vas a abonar.")
	}
	if wanted.Cmp(balance) > 0 {
		return numeric.Decimal{}, rules.Fail("amount", fmt.Sprintf("Del pedido %s solo falta Bs %s.", order.Code(), balance))
	}

	minimum, err := models.MinimumInstallment(ctx, order)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if wanted.Cmp(minimum) < 0 {
		return numeric.Decimal{}, rules.Fail("amount", fmt.Sprintf("El primer abono de este pedido es de Bs %s o más.", minimum))
	}

	return wanted, nil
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
// haber pagado, cuando eligió una de las que la tienda atiende a mano, y amount
// es cuánto abonó, o nil cuando pagó todo el saldo.
func AttachVoucher(ctx context.Context, order *models.Order, amount *numeric.Decimal, voucher *web.Upload, note *string, method *int64) (models.Payment, error) {
	if err := Sync(ctx, order); err != nil {
		return models.Payment{}, err
	}

	open, err := payable(ctx, order)
	if err != nil {
		return models.Payment{}, err
	}

	installment, err := installment(ctx, order, amount)
	if err != nil {
		return models.Payment{}, err
	}

	path, err := voucher.Store(ctx, storage.From(ctx), "vouchers")
	if err != nil {
		return models.Payment{}, fmt.Errorf("storing the voucher of order %s: %w", order.Code(), err)
	}

	reason := voucherReason(ctx, order, installment, method)
	if open == nil {
		payment := models.Payment{
			OrderID:         order.ID,
			Amount:          installment,
			Status:          models.PaymentReview,
			Kind:            models.PaymentVoucher,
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

	// El QR que el cliente dejó esperando se convierte en su comprobante, con
	// el monto que dice haber pagado.
	open.Status = models.PaymentReview
	open.Kind = models.PaymentVoucher
	open.Amount = installment
	open.VoucherPath = &path
	open.VoucherNote = note
	open.PaymentMethodID = method
	open.ReviewReason = &reason
	if err := model.Save(ctx, open); err != nil {
		storage.From(ctx).Delete(ctx, path)

		return models.Payment{}, err
	}
	// Quien ya mandó su comprobante no debe poder pagar otra vez con el mismo QR.
	if err := annulQRs(ctx, order.ID); err != nil {
		return models.Payment{}, err
	}
	notifyPaymentReview(ctx, open, reason)

	return *open, nil
}

// RecordPayment anota un abono que la tienda cobró ella misma, en efectivo o en
// mano. Nadie lo revisa: lo está registrando quien recibió la plata.
func RecordPayment(ctx context.Context, order *models.Order, amount numeric.Decimal, method *int64, note *string, by *models.User) (models.Payment, error) {
	if err := Sync(ctx, order); err != nil {
		return models.Payment{}, err
	}
	if order.Status == models.OrderCancelled {
		return models.Payment{}, web.Errorf(http.StatusConflict, "El pedido %s está cancelado.", order.Code())
	}
	if order.IsSettled() {
		return models.Payment{}, web.Errorf(http.StatusConflict, "El pedido %s ya está pagado.", order.Code())
	}

	recorded := models.Bolivianos(amount)
	if recorded.Sign() <= 0 {
		return models.Payment{}, rules.Fail("amount", "Escribe cuánto cobraste.")
	}
	if balance := models.Bolivianos(order.Balance()); recorded.Cmp(balance) > 0 {
		return models.Payment{}, rules.Fail("amount", fmt.Sprintf("Del pedido %s solo falta Bs %s.", order.Code(), balance))
	}

	payment := models.Payment{
		OrderID:         order.ID,
		Amount:          recorded,
		Status:          models.PaymentPending,
		Kind:            models.PaymentManual,
		VoucherNote:     note,
		PaymentMethodID: method,
	}
	if err := model.Create(ctx, &payment); err != nil {
		return models.Payment{}, err
	}
	if err := applyPayment(ctx, &payment, by); err != nil {
		return models.Payment{}, err
	}

	return payment, nil
}

// voucherReason dice a quien revisa cuánto dice haber abonado el cliente y por
// dónde entró el dinero, que es lo primero que necesita para buscarlo.
func voucherReason(ctx context.Context, order *models.Order, amount numeric.Decimal, method *int64) string {
	abono := "su comprobante"
	if amount.Cmp(models.Bolivianos(order.Balance())) < 0 {
		abono = fmt.Sprintf("su comprobante de un abono de Bs %s", amount)
	}
	if method == nil {
		return "El cliente envió " + abono + "."
	}

	chosen, err := model.Find[models.PaymentMethod](ctx, *method)
	if err != nil {
		return "El cliente envió " + abono + "."
	}

	return "El cliente envió " + abono + " de un pago a " + chosen.Label() + "."
}

// VerifyPayment is the reviewer's word that the money arrived, when the acquirer
// can't confirm it. amount corrige el monto cuando el comprobante muestra otro
// que el que el cliente declaró; nil deja el declarado.
func VerifyPayment(ctx context.Context, payment *models.Payment, reviewer *models.User, amount *numeric.Decimal) error {
	if !payment.IsOpen() {
		return web.Errorf(http.StatusConflict, "Este pago ya fue resuelto.")
	}

	if amount != nil {
		order, err := model.Find[models.Order](ctx, payment.OrderID)
		if err != nil {
			return err
		}

		corrected := models.Bolivianos(*amount)
		if corrected.Sign() <= 0 {
			return rules.Fail("amount", "Escribe el monto que llegó.")
		}
		if balance := models.Bolivianos(order.Balance()); corrected.Cmp(balance) > 0 {
			return rules.Fail("amount", fmt.Sprintf("Del pedido %s solo falta Bs %s.", order.Code(), balance))
		}

		payment.Amount = corrected
	}

	return applyPayment(ctx, payment, reviewer)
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

// El banco deja pagable un QR hasta que termina su día de vencimiento; pasado
// este margen ya no puede entrar dinero y no hace falta seguir preguntando.
const latePaymentWindow = 72 * time.Hour

// Sweep asks the acquirer about the charges a customer may have paid after they
// stopped waiting, then cancels the orders nobody paid in time.
func Sweep(ctx context.Context) error {
	if services.From(ctx).QR != nil {
		cutoff := date.Now(ctx).Add(-latePaymentWindow)
		payments, err := model.Query[models.Payment]().
			WhereGroup(func(q *model.Builder[models.Payment]) *model.Builder[models.Payment] {
				return q.WhereEq("status", models.PaymentPending).
					OrWhereGroup(func(q *model.Builder[models.Payment]) *model.Builder[models.Payment] {
						return q.WhereEq("status", models.PaymentExpired).Where("expires_at", ">=", cutoff)
					})
			}).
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

// cancelAbandoned libera el stock de los pedidos que nadie pagó. Un pedido con
// un abono encima no se abandona: es una deuda que la tienda va a cobrar, igual
// que las deudas cargadas a mano, que no reservan ningún stock.
func cancelAbandoned(ctx context.Context) error {
	underReview := model.Query[models.Payment]().WhereEq("status", models.PaymentReview).Select("order_id")
	deadline := date.Now(ctx).Add(-services.From(ctx).AbandonAfter)

	orders, err := model.Query[models.Order]().
		WhereEq("status", models.OrderPending).
		WhereEq("kind", models.OrderStore).
		WhereEq("payment_mode", models.PaymentModePrepaid).
		WhereEq("paid_amount", 0).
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
	if !order.HasDebt() {
		return sendToReview(ctx, payment, fmt.Sprintf(
			"El banco cobró un QR del pedido %s, que ya estaba resuelto. Revisa si hay que devolver el dinero.",
			order.Code(),
		))
	}

	return applyPayment(ctx, payment, nil)
}

// applyPayment suma el abono a la cuenta del pedido. El pedido pasa a pagado
// solo cuando los abonos cubren su total: hasta entonces sigue pendiente, con
// el saldo que el cliente debe.
func applyPayment(ctx context.Context, payment *models.Payment, reviewer *models.User) error {
	now := date.Now(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		order, err := model.Find[models.Order](ctx, payment.OrderID)
		if err != nil {
			return err
		}
		if order.Status == models.OrderCancelled {
			return web.Errorf(http.StatusConflict, "El pedido %s está cancelado.", order.Code())
		}
		if order.IsSettled() {
			return web.Errorf(http.StatusConflict, "El pedido %s ya está pagado.", order.Code())
		}

		payment.Status = models.PaymentPaid
		payment.PaidAt = &now
		recordReview(payment, reviewer, &now)
		if err := model.Save(ctx, payment); err != nil {
			return err
		}

		order.PaidAmount = models.Bolivianos(order.PaidAmount.Add(payment.Amount))
		settled := order.IsSettled()
		if settled {
			order.Status = models.OrderPaid
			order.PaidAt = &now
		}
		if err := model.Save(ctx, &order); err != nil {
			return err
		}

		// Queued inside the transaction, so a rollback discards the email.
		if settled {
			notifyOrderPaid(ctx, &order)
		} else {
			notifyPaymentReceived(ctx, &order, payment)
		}

		// Con el saldo cambiado, un QR abierto cobraría de más.
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			return annulQRs(ctx, order.ID)
		})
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
