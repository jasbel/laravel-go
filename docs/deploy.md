# Despliegue

Hilo se despliega en dos lugares. La aplicación Go —el backoffice y la API—
corre en una instancia de AWS Lightsail en São Paulo, con Caddy delante para el
TLS y una base SQLite que Litestream replica a Cloudflare R2 de forma continua.
La vitrina de Astro corre en **Cloudflare Workers** y solo consume la API.

Son dos despliegues independientes:

| Qué | Dónde | Cómo |
| --- | --- | --- |
| API y backoffice | Lightsail | `./deploy/deploy.sh ubuntu@TU_IP` |
| Vitrina | Cloudflare | `npm --prefix vitrina run deploy` |

Los dos dominios tienen que ser subdominios de uno solo: la sesión del cliente
viaja en una cookie que el navegador manda de `tienda.asbel.dev` a
`api-tienda.asbel.dev` porque, para él, son el mismo sitio. Con dominios sin
relación sería una cookie de terceros y los navegadores la bloquean.

Todo lo que sigue asume Ubuntu 24.04 LTS.

## La instancia

El bundle de **$5/mes** (512 MB de RAM, 2 vCPU, 20 GB SSD) alcanza desde que la
vitrina se fue a Cloudflare: en la caja quedan cinco procesos y el que más comía
era Astro.

| Proceso | RAM aprox. |
| --- | --- |
| `hilo-api` — la aplicación Go | 80–150 MB |
| `hilo-worker` — la cola | ~60 MB |
| `hilo-scheduler` — el planificador | ~60 MB |
| `caddy` | ~30 MB |
| `litestream` | ~20 MB |
| **Total en reposo** | **~250–320 MB** |

Con 2 GB de swap queda margen. Si el `free -m` se acerca al techo de forma
sostenida, el camino es subir de bundle, no apagar procesos.

Al crearla:

1. Región **São Paulo**, imagen **Ubuntu 24.04 LTS**, bundle de **$7** con IPv4.
2. Asignarle una **IP estática** (gratis mientras esté adjunta a una instancia
   encendida).
3. En el cortafuegos de Lightsail dejar abiertos **solo 22, 80 y 443**.
4. Apuntar `api-tienda.asbel.dev` y `admin-tienda.asbel.dev` a la IP estática.
   `tienda.asbel.dev` no apunta acá: lo sirve Cloudflare.

## Preparar el servidor

Una sola vez:

```sh
scp -r deploy ubuntu@TU_IP:/tmp/
ssh ubuntu@TU_IP 'sudo bash /tmp/deploy/provision.sh'
```

Eso instala Caddy, Litestream y sqlite3, crea el swap y el usuario `hilo`,
y deja los servicios de systemd en su lugar. Después quedan tres archivos por
llenar a mano, porque son los que tienen secretos y nombres propios:

### 1. `/srv/hilo/.env`

Copia `.env.example` y cambia lo de producción. Lo que no se puede equivocar:

```sh
APP_ENV=production
APP_DEBUG=false
APP_KEY=                 # ./app key:generate, o genérala y pégala
APP_URL=https://api-tienda.asbel.dev
STOREFRONT_URL=https://tienda.asbel.dev

# Ruta absoluta y fuera de /srv/hilo: un despliegue reemplaza el código, no la base.
DATABASE_URL=sqlite:/var/lib/hilo/database.sqlite

SERVER_HOST=127.0.0.1
SERVER_PORT=8000

# Sin esto todas las peticiones parecen venir de Caddy y los límites por cliente
# de /api/orders y de las puertas de la cuenta se vuelven límites globales.
TRUSTED_PROXIES=127.0.0.1,::1

# La vitrina corre en Cloudflare, en otro host, así que su origen va nombrado.
# Con la lista puesta la API permite credenciales, que es lo que deja viajar la
# cookie de la sesión del cliente entre los dos subdominios.
CORS_ALLOWED_ORIGINS=https://tienda.asbel.dev

R2_ENDPOINT=...
R2_PUBLIC_BUCKET=...
R2_PUBLIC_URL=https://cdn.asbel.dev
R2_PRIVATE_BUCKET=...
R2_BACKUPS_BUCKET=...

QR_PROVIDER=baneco
QR_WEBHOOK_SECRET=...    # algo largo y aleatorio
MAIL_MAILER=resend
RESEND_API_KEY=...
ADMIN_EMAIL=...
```

`APP_URL` es el host de la aplicación Go, que es donde caen los enlaces que
manda por correo (el reseteo de contraseña y la confirmación del correo) antes de
redirigir. `STOREFRONT_URL` es a dónde redirigen, y lo que los correos muestran
como la tienda: son dos hosts distintos y no se pueden confundir.

### 2. `/etc/caddy/Caddyfile`

Toma `/etc/caddy/Caddyfile.hilo`, cambia los dos nombres de dominio por los
tuyos y muévelo:

```sh
sudo mv /etc/caddy/Caddyfile.hilo /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

### 3. `/etc/default/litestream`

Las credenciales de R2, las mismas del `.env`. Después:

```sh
sudo systemctl enable --now litestream
```

## Desplegar

Desde tu máquina, cada vez:

```sh
./deploy/deploy.sh ubuntu@TU_IP
```

El script compila el binario de Go para la arquitectura del servidor, compila los
assets del backoffice, sube solo los artefactos, corre las migraciones y
reinicia los tres servicios.

**Nada se compila en el servidor.** En una caja de este tamaño `vite build` se
queda sin memoria. Eso no es una preferencia de estilo.

La primera vez, antes del primer despliegue, arranca los servicios:

```sh
sudo systemctl enable --now hilo-api hilo-worker hilo-scheduler
```

### La vitrina

Va aparte, a Cloudflare, y no toca el servidor:

```sh
cd vitrina
npx wrangler login          # una sola vez
npm run deploy
```

`PUBLIC_API_BASE_URL` y `PUBLIC_STORE_NAME` se **incrustan al compilar**, porque
un Worker no tiene entorno que leer cuando corre. Ponlas en `vitrina/.env` antes
de `npm run deploy`, o en las variables de compilación del proyecto si lo
conectas a Git:

```sh
PUBLIC_API_BASE_URL=https://api-tienda.asbel.dev
PUBLIC_STORE_NAME=Hilo
```

El dominio `tienda.asbel.dev` se asigna al Worker desde el panel de Cloudflare
(Workers → el proyecto → Settings → Domains & Routes). Si lo dejas en el
`*.workers.dev` que Cloudflare da por omisión, la cookie de la sesión **no**
funciona: ese host no comparte dominio con la API.

## Los tres procesos

```sh
systemctl status hilo-api hilo-worker hilo-scheduler
journalctl -u hilo-api -f
```

- **`hilo-api`** — `./app serve`, el backoffice y la API en el puerto 8000.
- **`hilo-worker`** — `./app queue:work`. **Sin él no sale ningún correo**: la
  confirmación del pedido, el aviso de pago verificado, la verificación de la
  cuenta y el enlace para recuperar la clave se encolan con `mail.Queue` y se
  quedarían esperando en la tabla `jobs`. Si un cliente dice que no le llegó el
  correo, este es el primer lugar donde mirar.
- **`hilo-scheduler`** — `./app schedule:work`. Corre el barrido de pagos cada
  minuto, la limpieza de borradores y tokens, y `db:backup` a las 02:00.

## El webhook del banco

Banco Económico avisa de los pagos a:

```
https://api-tienda.asbel.dev/webhooks/qr/<QR_WEBHOOK_SECRET>
```

Esa URL va registrada con el banco. El barrido del planificador es la red de
seguridad si un aviso se pierde, no el camino principal: si el webhook no está
bien configurado los pagos igual se confirman, pero con minutos de retraso.

## Los respaldos

Son dos capas, y las dos hacen falta:

- **Litestream** replica el WAL a R2 cada 10 segundos. Protege contra el disco
  muerto y la instancia borrada. Pérdida máxima: segundos.
- **`db:backup`** escribe un snapshot completo al disco `backups` a las 02:00 y
  guarda los últimos 14. Protege contra lo que Litestream replica fielmente: una
  corrupción lógica o un borrado hecho a mano.

El SSD de Lightsail es persistente y sobrevive reinicios, pero va atado a la
instancia: si borras la instancia, el disco se va con ella. Por eso la copia en
R2 no es opcional.

### Ensayo de restauración

**Un respaldo sin probar no es un respaldo.** Corre esto antes de abrir la tienda,
y otra vez cada tanto:

```sh
sudo litestream restore -o /tmp/prueba.sqlite s3://$R2_BACKUPS_BUCKET/litestream/hilo
sqlite3 /tmp/prueba.sqlite 'pragma integrity_check; select count(*) from orders;'
```

Si eso devuelve `ok` y una cuenta de pedidos que tiene sentido, el respaldo sirve.
Mide cuánto te tomó: ese número es tu tiempo de recuperación real.

### Restaurar de verdad

```sh
sudo systemctl stop hilo-api hilo-worker hilo-scheduler litestream
sudo mv /var/lib/hilo/database.sqlite /var/lib/hilo/database.sqlite.roto
sudo -u hilo litestream restore -o /var/lib/hilo/database.sqlite \
	s3://$R2_BACKUPS_BUCKET/litestream/hilo
sudo systemctl start litestream hilo-api hilo-worker hilo-scheduler
```

## Vigilancia mínima

Sin esto, el modo de falla silencioso es que Litestream deje de replicar y nadie
se entere hasta que haga falta restaurar.

```sh
# Que esté replicando y sin errores
journalctl -u litestream --since '1 hour ago' | grep -i error

# Que el snapshot de anoche exista
sudo -u hilo env -C /srv/hilo /srv/hilo/app db:backup --keep 14
```

Las alertas de comandos fallidos del planificador llegan por correo a
`ADMIN_EMAIL`.

## Trampas que ya nos costaron un rato

- **`public/hot`** solo existe mientras corre el servidor de Vite. Si viaja al
  servidor, el backoffice le pide los assets a tu portátil y aparece sin estilos
  ni JavaScript. `deploy.sh` lo excluye; no lo subas a mano.
- **`PUBLIC_API_BASE_URL`** se resuelve **al compilar**, no al arrancar: un
  Worker no tiene entorno que leer. Si la API se muda de dominio hay que
  **recompilar** la vitrina, no cambiar una variable y reiniciar algo.
- **La cookie de la sesión del cliente se llama `customer_session`**, y no puede
  llamarse `hilo_session`: el framework nombra la suya con `APP_NAME` y
  `_session` detrás, así que ese nombre la haría pisar la sesión del backoffice y
  al revés. Lo vigila `TestTheCustomerSessionDoesNotCollideWithTheFrameworks`.
- **La vitrina y la API tienen que compartir dominio.** La sesión del cliente es
  una cookie de `api-tienda.asbel.dev`; el navegador la manda desde
  `tienda.asbel.dev` porque son el mismo sitio. En el `*.workers.dev` de
  Cloudflare, o en cualquier dominio sin relación, sería una cookie de terceros:
  Safari ya la bloquea y Chrome va en camino. El síntoma sería que el cliente
  entra, y en la siguiente página ya no está dentro.
- **Las vistas de los correos van embebidas** en el binario con `go:embed`, así
  que `resources/views` no se sube. `public/` sí, porque esa la sirve del disco.
