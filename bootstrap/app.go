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

	"app/actions"
	"app/backoffice"
	"app/commands"
	"app/customerauth"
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
	// CORS_ALLOWED_ORIGINS se queda vacío en desarrollo, donde el navegador habla
	// con la API por el proxy de la vitrina y nunca cruza de origen. En producción
	// nombra a la vitrina (tienda.asbel.dev, en Cloudflare), porque la API corre
	// aparte (api-tienda.asbel.dev, en AWS). Los dos son subdominios del mismo
	// dominio, así que son el mismo «sitio» para el navegador: por eso la cookie
	// de la sesión viaja entre ellos sin ser una cookie de terceros.
	var corsOrigins []string

	// TRUSTED_PROXIES está vacío en desarrollo, donde nadie se interpone entre el
	// visitante y el servidor. En producción lleva la dirección de Caddy: sin
	// ella todas las peticiones llegan desde 127.0.0.1 y los límites por cliente
	// de los pedidos y de las puertas de la cuenta contarían a toda la tienda
	// como un solo visitante.
	var trustedProxies []string

	// TRUSTED_HOSTS nombra los hosts del mismo proceso: el de la API, el del
	// backoffice y el del salón. Sin la lista, TrustHosts solo confía en el host
	// de APP_URL y en sus subdominios, y admin-tienda.asbel.dev no es subdominio
	// de api-tienda.asbel.dev: el backoffice entero contestaría 400.
	var trustedHosts []string

	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Bare:     routes.Webhooks,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			corsOrigins = list(env, "CORS_ALLOWED_ORIGINS")
			trustedProxies = list(env, "TRUSTED_PROXIES")
			trustedHosts = list(env, "TRUSTED_HOSTS")

			// Los respaldos tienen su propio disco para que db:backup no sepa si
			// escribe en una carpeta o en un bucket. Sin montura, nadie los
			// descarga por HTTP.
			cfg.Filesystems.Disks["backups"] = config.LocalDisk{Root: "storage/backups"}

			r2(cfg, env)
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = trustedProxies

			// Vacío se queda con la regla por omisión, que es la que sirve en
			// desarrollo y en las pruebas.
			if len(trustedHosts) > 0 {
				m.Replace(middleware.TrustHosts{Hosts: trustedHosts})
			}

			// La sesión de la vitrina la escriben rutas de la API, fuera del grupo
			// web que cifra las cookies, así que el grupo web tampoco debe
			// esperarla cifrada.
			m.Replace(middleware.EncryptCookies{Except: []string{customerauth.CookieName}})

			m.Web.Append(auth.Session[models.User]{}, backoffice.SalonHost{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})

			// Con credenciales el navegador exige que la respuesta nombre el
			// origen, nunca «*», así que esto solo se enciende con la lista puesta.
			// Es lo que permite que la sesión del cliente viaje en una cookie que
			// la página no puede leer, aunque la vitrina esté en otro subdominio.
			if len(corsOrigins) > 0 {
				m.Replace(middleware.HandleCORS{AllowedOrigins: corsOrigins, AllowCredentials: true})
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

// list parte una variable separada por comas y descarta lo vacío, que es como
// llegan los orígenes del CORS y las direcciones de los proxies de confianza.
func list(env *config.Env, key string) []string {
	var values []string
	for _, value := range strings.Split(env.String(key, ""), ",") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}

	return values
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
	// Las cajas prendidas que quien entra puede abrir: el menú solo muestra
	// el módulo donde está encendido.
	registers, err := models.CashRegistersFor(r, models.CurrentUser(r))
	if err != nil {
		return nil, err
	}
	cash := make([]models.CashLink, 0, len(registers))
	for _, register := range registers {
		cash = append(cash, register.Link())
	}

	// Los avisos pendientes del salón, para el contador del menú.
	notices := 0
	user := models.CurrentUser(r)
	if user != nil && user.CanAccessSection(models.SectionSalon) && r.Is("salon", "salon/*") {
		pending, err := actions.PendingSalonNotices(r)
		if err != nil {
			return nil, err
		}
		notices = pending.Count()
	}

	return inertia.Props{
		"salonNotices": notices,
		"cash":         cash,
		"name":         config.From(r).App.Name,
		"status":       r.Session().Get("status"),
		"auth.user":    models.CurrentUser(r),
		// El backoffice arma las direcciones de las fotos con esta base, que pasa
		// de /storage al dominio de R2 según donde esté el disco público.
		"assets": services.From(r).AssetBase,
		// El dominio de la vitrina, para los mensajes de WhatsApp que la tienda
		// le escribe al cliente: su pedido lo abre allá, no en el backoffice.
		"storefront": services.From(r).StorefrontURL,
		// Por el dominio del salón el menú no ofrece las otras secciones.
		"salonHost": backoffice.OnSalonHost(r),
	}, nil
}
