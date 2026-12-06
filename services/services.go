package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/acquirer"
)

type Services struct {
	// QR is the acquirer that collects QR payments, or nil when none is configured.
	QR acquirer.Provider
	// Sandbox lets the backoffice simulate the bank, when the QR acquirer is the sandbox.
	Sandbox *acquirer.Sandbox
	// QRExpiresIn is how long a QR stays payable.
	QRExpiresIn time.Duration
	// AbandonAfter is how long an unpaid order keeps its stock reserved, in minutes.
	AbandonAfter time.Duration
	// WebhookSecret, when set, must arrive in X-QR-Webhook-Secret for the acquirer's callbacks.
	WebhookSecret string
}

func New(env *config.Env, app *laravel.App) Services {
	services := Services{
		QRExpiresIn:   time.Duration(env.Int("QR_EXPIRES_MINUTES", 15)) * time.Minute,
		AbandonAfter:  time.Duration(env.Int("ORDER_ABANDON_MINUTES", 1440)) * time.Minute,
		WebhookSecret: env.String("QR_WEBHOOK_SECRET", ""),
	}

	if env.String("QR_PROVIDER", "sandbox") == "sandbox" {
		sandbox := acquirer.NewSandbox()
		services.QR = sandbox
		services.Sandbox = sandbox
	}

	return services
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
