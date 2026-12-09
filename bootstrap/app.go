package bootstrap

import (
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	// CORS_ALLOWED_ORIGINS is empty in development, where the browser talks to
	// the API through the vitrina's own proxy; production lists the storefront's
	// origin so no other site may call the API from a visitor's browser.
	var corsOrigins []string

	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Bare:     routes.Webhooks,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			for _, origin := range strings.Split(env.String("CORS_ALLOWED_ORIGINS", ""), ",") {
				if origin = strings.TrimSpace(origin); origin != "" {
					corsOrigins = append(corsOrigins, origin)
				}
			}

			// Los respaldos tienen su propio disco para que db:backup no sepa si
			// escribe en una carpeta o en un bucket. Sin montura, nadie los
			// descarga por HTTP.
			cfg.Filesystems.Disks["backups"] = config.LocalDisk{Root: "storage/backups"}

			r2(cfg, env)
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})

			if len(corsOrigins) > 0 {
				m.Replace(middleware.HandleCORS{AllowedOrigins: corsOrigins})
			}
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// r2 manda los archivos a Cloudflare R2, que es donde viven en producción: el
// servidor estrena disco en cada despliegue, y los respaldos guardados junto a
// la base de datos no salvarían nada. Son tres buckets porque las fotos del
// catálogo se leen desde la vitrina, mientras los comprobantes y los respaldos
// no los ve nadie de fuera. Sin R2_ENDPOINT todo se queda en el disco local,
// que es lo que usan el desarrollo y las pruebas.
func r2(cfg *config.Config, env *config.Env) {
	endpoint := env.String("R2_ENDPOINT", "")
	if endpoint == "" {
		return
	}

	bucket := func(name, url string) config.S3Disk {
		return config.S3Disk{
			Bucket:   name,
			Region:   "auto",
			Endpoint: endpoint,
			URL:      url,
			Credentials: config.AWSCredentials{
				AccessKeyID:     env.String("R2_ACCESS_KEY_ID", ""),
				SecretAccessKey: env.String("R2_SECRET_ACCESS_KEY", ""),
			},
		}
	}

	// El bucket público necesita su dominio: sin R2_PUBLIC_URL las fotos saldrían
	// por el endpoint de la cuenta, que no está hecho para servirle a visitantes.
	cfg.Filesystems.Disks["public"] = bucket(env.String("R2_PUBLIC_BUCKET", ""), env.String("R2_PUBLIC_URL", ""))
	cfg.Filesystems.Disks["local"] = bucket(env.String("R2_PRIVATE_BUCKET", ""), "")
	cfg.Filesystems.Disks["backups"] = bucket(env.String("R2_BACKUPS_BUCKET", ""), "")
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
		// El backoffice arma las direcciones de las fotos con esta base, que pasa
		// de /storage al dominio de R2 según donde esté el disco público.
		"assets": services.From(r).AssetBase,
	}, nil
}
