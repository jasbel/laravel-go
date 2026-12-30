package services

import (
	"context"
	"log/slog"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"

	"app/acquirer"
	"app/vision"
)

type Services struct {
	// QR es el adquirente que cobra por QR, o nil cuando no hay ninguno configurado.
	QR acquirer.Provider
	// Sandbox deja que el backoffice simule al banco, cuando el adquirente QR es el sandbox.
	Sandbox *acquirer.Sandbox
	// QRExpiresIn es cuánto tiempo un QR sigue siendo pagable.
	QRExpiresIn time.Duration
	// AbandonAfter es cuánto tiempo un pedido sin pagar mantiene reservado su stock.
	AbandonAfter time.Duration
	// WebhookSecret, cuando está puesto, debe llegar en los avisos del adquirente, en la
	// cabecera X-QR-Webhook-Secret o en la URL misma.
	WebhookSecret string
	// Vision sugiere el nombre y la descripción de un producto a partir de su foto,
	// o es nil cuando no hay ningún modelo configurado.
	Vision vision.Provider
	// AdminEmail es donde la tienda lee sus avisos sobre pagos que esperan revisión;
	// vacío significa que no se le escribe a nadie.
	AdminEmail string
	// StorefrontURL es el origen público de la vitrina, para los enlaces de los
	// correos de los clientes.
	StorefrontURL string
	// AssetBase es el origen de las fotos del catálogo: /storage mientras el disco
	// público es una carpeta del servidor, o el dominio de R2 en producción.
	AssetBase string
	// SalonHost es el dominio propio del salón, como mariel.asbel.dev: la dueña,
	// la cajera y las especialistas entran solo por ahí. Vacío en desarrollo,
	// donde todos usan el mismo panel.
	SalonHost string
}

func New(env *config.Env, app *laravel.App) Services {
	services := Services{
		QRExpiresIn:   time.Duration(env.Int("QR_EXPIRES_MINUTES", 15)) * time.Minute,
		AbandonAfter:  time.Duration(env.Int("ORDER_ABANDON_MINUTES", 1440)) * time.Minute,
		WebhookSecret: env.String("QR_WEBHOOK_SECRET", ""),
		AdminEmail:    env.String("ADMIN_EMAIL", ""),
		StorefrontURL: env.String("STOREFRONT_URL", env.String("APP_URL", "http://localhost:8000")),
		AssetBase:     strings.TrimSuffix(env.String("R2_PUBLIC_URL", "/storage"), "/"),
		SalonHost:     strings.ToLower(strings.TrimSpace(env.String("SALON_HOST", ""))),
	}

	production := env.String("APP_ENV", string(config.Production)) == string(config.Production)

	switch provider := env.String("QR_PROVIDER", "sandbox"); {
	case provider == "sandbox" && !production:
		sandbox := acquirer.NewSandbox()
		services.QR = sandbox
		services.Sandbox = sandbox
	case provider == "baneco":
		services.QR = &acquirer.Baneco{
			Client: httpclient.BaseURL(env.String("QR_BANECO_BASE_URL", "")).
				AcceptJSON().
				Timeout(30 * time.Second).
				EnsureSuccessful(),
			Username:      env.String("QR_BANECO_USERNAME", ""),
			Password:      env.String("QR_BANECO_PASSWORD", ""),
			Account:       env.String("QR_BANECO_ACCOUNT", ""),
			AESKey:        env.String("QR_BANECO_AES_KEY", ""),
			Branch:        env.String("QR_BANECO_BRANCH", ""),
			TokenLifetime: time.Duration(env.Int("QR_BANECO_TOKEN_MINUTES", 30)) * time.Minute,
		}
	default:
		// En producción el sandbox entregaría QR que ningún banco puede cobrar. La
		// tienda arranca igual, sin QR, y sigue vendiendo con los otros pagos.
		slog.Error("La tienda no puede cobrar por QR: QR_PROVIDER no nombra un banco de verdad.", "provider", provider)
	}

	if key := env.String("AI_KEY", ""); key != "" {
		services.Vision = vision.ZAI{
			Client: httpclient.BaseURL(env.String("AI_BASE_URL", "https://api.z.ai/api/paas/v4")).
				Token(key).
				AcceptJSON().
				Timeout(time.Duration(env.Int("AI_TIMEOUT_SECONDS", 25)) * time.Second).
				EnsureSuccessful(),
			Model:  env.String("AI_MODEL", "glm-5.4"),
			Effort: env.String("AI_REASONING_EFFORT", "low"),
		}
	}

	return services
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// Asset es la dirección por la que se descarga un archivo del disco público,
// como la foto de un producto.
func Asset(ctx context.Context, path string) string {
	return From(ctx).AssetBase + "/" + path
}
