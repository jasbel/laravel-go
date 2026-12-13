package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/services"
)

// The email of each step of an order's life. A mail provider's hiccup must
// never fail the order or the payment it announces, so every failure is logged
// and the business flow carries on. An order without an address is ordinary,
// not a failure: its customer follows the order from their phone instead.

func notifyOrderPlaced(ctx context.Context, order *models.Order, token string) {
	if order.CustomerEmail == "" {
		return
	}

	if err := mail.Queue(ctx, mails.OrderPlaced{
		Order:    *order,
		Token:    token,
		Options:  paymentOptions(ctx),
		StoreURL: services.From(ctx).StorefrontURL,
	}); err != nil {
		slog.ErrorContext(ctx, "The order confirmation could not be queued.", "order_id", order.ID, "error", err)
	}
}

// paymentOptions son las formas de pago que la tienda ofrece hoy. Un correo sin
// ellas sigue sirviendo —el enlace del pedido las muestra—, así que un fallo al
// leerlas se registra y no detiene el aviso.
func paymentOptions(ctx context.Context) []mails.PaymentOption {
	methods, err := model.Query[models.PaymentMethod]().WhereEq("active", true).OrderBy("id").Get(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "The payment options of an email could not be read.", "error", err)

		return nil
	}

	options := make([]mails.PaymentOption, len(methods))
	for i, method := range methods {
		options[i] = mails.PaymentOption{PaymentMethod: method}
		if method.ImagePath != nil {
			options[i].ImageURL = services.Asset(ctx, *method.ImagePath)
		}
	}

	return options
}

// notifyOrderReceived avisa a la tienda del pedido recién hecho, que todavía
// espera su pago. Es el único aviso de un pedido que nadie paga: el de venta
// solo sale cuando el pago se confirma.
func notifyOrderReceived(ctx context.Context, order *models.Order) {
	admin := services.From(ctx).AdminEmail
	if admin == "" {
		return
	}

	if err := mail.Queue(ctx, mails.OrderReceived{Order: *order, AdminEmail: admin}); err != nil {
		slog.ErrorContext(ctx, "The new order notice could not be queued.", "order_id", order.ID, "error", err)
	}
}

func notifyOrderPaid(ctx context.Context, order *models.Order) {
	notifyOrderSold(ctx, order)

	if order.CustomerEmail == "" {
		return
	}

	if err := mail.Queue(ctx, mails.OrderPaid{Order: *order, StoreURL: services.From(ctx).StorefrontURL}); err != nil {
		slog.ErrorContext(ctx, "The payment confirmation could not be queued.", "order_id", order.ID, "error", err)
	}
}

// notifyPaymentReceived avisa de un abono que dejó saldo: a la tienda, porque
// la deuda que queda la cobra ella, y al cliente cuando tiene correo.
func notifyPaymentReceived(ctx context.Context, order *models.Order, payment *models.Payment) {
	if admin := services.From(ctx).AdminEmail; admin != "" {
		notice := mails.PaymentReceived{Order: *order, Payment: *payment, AdminEmail: admin}
		if err := mail.Queue(ctx, notice); err != nil {
			slog.ErrorContext(ctx, "The installment notice could not be queued.", "payment_id", payment.ID, "error", err)
		}
	}

	if order.CustomerEmail == "" {
		return
	}

	receipt := mails.InstallmentPaid{Order: *order, Payment: *payment, StoreURL: services.From(ctx).StorefrontURL}
	if err := mail.Queue(ctx, receipt); err != nil {
		slog.ErrorContext(ctx, "The installment receipt could not be queued.", "payment_id", payment.ID, "error", err)
	}
}

// notifyOrderSold avisa a la tienda de la venta. Sin esto, un pedido pagado por
// un cliente sin correo no le avisa a nadie, y la venta espera a que alguien la
// vea en el backoffice.
func notifyOrderSold(ctx context.Context, order *models.Order) {
	admin := services.From(ctx).AdminEmail
	if admin == "" {
		return
	}

	if err := mail.Queue(ctx, mails.OrderSold{Order: *order, AdminEmail: admin}); err != nil {
		slog.ErrorContext(ctx, "The sale notice could not be queued.", "order_id", order.ID, "error", err)
	}
}

func notifyPaymentReview(ctx context.Context, payment *models.Payment, reason string) {
	admin := services.From(ctx).AdminEmail
	if admin == "" {
		return
	}

	order, err := model.Find[models.Order](ctx, payment.OrderID)
	if err != nil {
		slog.ErrorContext(ctx, "The review warning could not read its order.", "payment_id", payment.ID, "error", err)
		return
	}

	if err := mail.Queue(ctx, mails.PaymentNeedsReview{Order: order, Reason: reason, AdminEmail: admin}); err != nil {
		slog.ErrorContext(ctx, "The review warning could not be queued.", "payment_id", payment.ID, "error", err)
	}
}

// SendVerification mails the customer the link that confirms their address. A
// customer who never receives it can still buy, and ask for another link from
// their account, so a mail failure never fails the registration.
func SendVerification(ctx context.Context, user *models.User) {
	link, err := VerificationLink(ctx, user)
	if err != nil {
		slog.ErrorContext(ctx, "The verification link could not be built.", "user_id", user.ID, "error", err)
		return
	}

	if err := mail.Queue(ctx, mails.VerifyEmail{User: *user, Link: link}); err != nil {
		slog.ErrorContext(ctx, "The verification email could not be queued.", "user_id", user.ID, "error", err)
	}
}

func notifyPaymentRejected(ctx context.Context, payment *models.Payment, reason string) {
	order, err := model.Find[models.Order](ctx, payment.OrderID)
	if err != nil {
		slog.ErrorContext(ctx, "The rejection email could not read its order.", "payment_id", payment.ID, "error", err)
		return
	}
	if order.CustomerEmail == "" {
		return
	}

	if err := mail.Queue(ctx, mails.PaymentRejected{Order: order, Reason: reason, StoreURL: services.From(ctx).StorefrontURL}); err != nil {
		slog.ErrorContext(ctx, "The rejection email could not be queued.", "payment_id", payment.ID, "error", err)
	}
}
