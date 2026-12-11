# Despliegue

Hilo se despliega en dos lugares. La aplicación Go —el backoffice y la API—
corre en una instancia de AWS Lightsail en Ohio (`us-east-2`), con Caddy delante para el
TLS y una base SQLite que Litestream replica a Cloudflare R2 de forma continua.
La vitrina de Astro corre en **Cloudflare Workers** y solo consume la API.

Son dos despliegues independientes:

| Qué | Dónde | Cómo |
| --- | --- | --- |
| API y backoffice | Lightsail | `./deploy/deploy.sh ubuntu@TU_IP` |
| El entorno de la API | Lightsail | `./deploy/env.sh ubuntu@TU_IP` |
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

1. Región **Ohio** (`us-east-2`), imagen **Ubuntu 24.04 LTS**, bundle de **$5**
   con IPv4. Ohio está lejos de Bolivia —unos 120–160 ms contra los 40–60 ms de
   São Paulo— y eso lo paga cada llamada a la API y todo el backoffice; la
   vitrina no, porque la sirve Cloudflare desde el borde. Se eligió a sabiendas.
2. Asignarle una **IP estática** (gratis mientras esté adjunta a una instancia
   encendida). La IPv4 que trae la instancia al crearse es dinámica: cambia en
   cada reinicio y se lleva el DNS por delante.
3. En el cortafuegos de Lightsail dejar abiertos **solo 22, 80 y 443**.
4. Apuntar `api-tienda.asbel.dev` y `admin-tienda.asbel.dev` a la IP estática.
   `tienda.asbel.dev` no apunta acá: lo sirve Cloudflare.

## Los tres nombres en Cloudflare

La zona `asbel.dev` tiene un comodín `*.asbel.dev` apuntando a Vercel, así que
cada nombre de la tienda necesita su propio registro: el que existe gana al
comodín, pero el que falta se va a Vercel y contesta un 404 ajeno.

| Nombre | Registro | Nube | Qué sirve |
| --- | --- | --- | --- |
| `api-tienda.asbel.dev` | `A` → `18.191.112.167` | gris primero, naranja después | La API que lee la vitrina |
| `admin-tienda.asbel.dev` | `A` → la misma IP | gris primero, naranja después | El backoffice (mismo proceso Go) |
| `tienda.asbel.dev` | lo crea Cloudflare al añadir el dominio al Worker | naranja | La vitrina de Astro |

Los dos nombres del servidor arrancan en **gris (DNS-only)** a propósito: Caddy
pide el certificado por el desafío HTTP-01, y con el proxy de Cloudflare
encendido antes de tenerlo el origen todavía no habla TLS y la emisión se muerde
la cola. Una vez que `https://api-tienda.asbel.dev/up` contesta, se pasan a
**naranja** y el modo de SSL de la zona a **Full (strict)**.

**El modo SSL/TLS de la zona tiene que ser Full (strict), y no después: antes de
que la vitrina sirva.** En «Flexible», Cloudflare habla con el servidor por HTTP
aunque el visitante haya pedido HTTPS; Caddy redirige a HTTPS, la redirección
vuelve al borde, el borde vuelve a marcar en HTTP, y lo que el navegador ve es un
308 a sí mismo. Con `fetch` —que sigue las redirecciones— la vitrina se queda sin
catálogo y pinta su propia página de «Tienda no disponible».

Y el gris no protege de esto: **un Worker que pide un host de su propia zona pasa
por el borde igual** (la petición llega con `Cf-Worker`, `Cdn-Loop: subreqs=1` y
`Cf-Visitor: {"scheme":"https"}` sobre una conexión sin TLS), así que el modo SSL
le aplica aunque el registro esté en DNS-only. Se diagnostica en
`/var/log/caddy/api.log`: si las peticiones del Worker salen con 308 y la entrada
del log no trae campo `tls`, es esto.

La zona tiene un `CAA` que solo autoriza a `letsencrypt.org`. Caddy usa Let's
Encrypt por omisión, pero si alguna vez cae a su emisor de respaldo (ZeroSSL) el
certificado no se emite: el `CAA` lo rechaza antes. Si eso pasa, es el `CAA` lo
que hay que mirar, no Caddy.

`tienda.asbel.dev` no se crea a mano. Sale de `npm run deploy` en `vitrina/` y
del dominio que se le añade al Worker después; un registro escrito antes de que
el Worker exista deja el nombre resolviendo a nada.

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

# Los dos nombres del mismo proceso. Vacío solo confía en el host de APP_URL y
# sus subdominios, y admin-tienda no es subdominio de api-tienda: el backoffice
# entero contestaría 400 Bad Request.
TRUSTED_HOSTS=api-tienda.asbel.dev,admin-tienda.asbel.dev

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

El original de ese archivo es `.env.produccion`, acá en el repositorio: git lo
ignora y nunca se publica, pero tener la copia a mano es lo que permite ver qué
cambia antes de tocar el servidor. Se sube con su propio script, no a mano:

```sh
npm run deploy:env -- ubuntu@TU_IP      # o ./deploy/env.sh ubuntu@TU_IP
```

Lista por nombre las claves que aparecen, desaparecen o cambian de valor —los
valores no se imprimen, que son secretos—, pregunta, instala el archivo como
`hilo:hilo` con permisos `600` y reinicia `hilo-api`, `hilo-worker` y
`hilo-scheduler`. **El reinicio no es opcional**: el entorno se lee una vez, al
arrancar, así que un `.env` nuevo sin reinicio no cambia nada. Con `-y` no
pregunta. Se niega a subir un archivo sin `APP_KEY` o que no diga
`APP_ENV=production`.

Lo que el script no puede arreglar: las credenciales de R2 están repetidas en
`/etc/default/litestream`, que es de Litestream y no de la aplicación. Si
cambian, ese archivo va a mano y después `sudo systemctl restart litestream`.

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

### Quien administra la tienda

El seeder `admin` deja un usuario de desarrollo (`admin@hilo.test` / `password`) y
el backoffice no tiene pantalla para cambiar credenciales, así que en producción
el primer administrador se crea con su propio comando:

```sh
ssh -t ubuntu@TU_IP 'sudo -u hilo env -C /srv/hilo /srv/hilo/app user:create'
```

Pregunta el nombre, el correo y la contraseña dos veces, sin mostrar lo que
teclas. Desde un script no hay a quién preguntarle, y entonces van banderas:

```sh
app user:create -name=Asbel -email=tu@correo.com -password-file=/ruta/al/archivo
```

La contraseña va en un archivo y no en una bandera porque los argumentos de un
proceso los lee cualquiera con un `ps`. Bórralo después (`shred -u`).

Lo único que vale sembrar en producción son las fichas de la pantalla de captura;
el catálogo y el `admin` son datos de demo:

```sh
sudo -u hilo env -C /srv/hilo /srv/hilo/app db:seed presets --force
```

### La vitrina

Va aparte, a Cloudflare, y no toca el servidor:

```sh
cd vitrina
npx wrangler login          # una sola vez
npm run deploy
```

`PUBLIC_API_BASE_URL`, `PUBLIC_STORE_NAME` y `PUBLIC_STORE_WHATSAPP` se
**incrustan al compilar**, porque un Worker no tiene entorno que leer cuando
corre. Ponlas en `vitrina/.env` antes de `npm run deploy`, o en las variables de
compilación del proyecto si lo conectas a Git:

```sh
PUBLIC_API_BASE_URL=https://api-tienda.asbel.dev
PUBLIC_STORE_NAME=Hilo
PUBLIC_STORE_WHATSAPP=59170000000
```

Ese `vitrina/.env` no está en git, y `astro build` corre en tu máquina. Si algún
día despliegas desde otra máquina o desde CI sin esas variables, la vitrina
compila igual y sin ningún error: la API queda en el origen equivocado y los
botones de WhatsApp simplemente **no aparecen**, porque `whatsappLink()` devuelve
`null` cuando no hay número. Revísalo mirando la página, no el resultado del
despliegue.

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

**`litestream` a mano no lee `/etc/default/litestream`**: ese archivo es del unit de
systemd y de nadie más. Sin cargarlo, las `${R2_*}` de `/etc/litestream.yml` se
expanden a vacío y el comando muere con `bucket required for s3 replica` —
justo el día en que uno necesita restaurar. Hay que cargarlo a mano:

```sh
sudo bash -c 'set -a; . /etc/default/litestream; set +a
litestream restore -o /tmp/prueba.sqlite /var/lib/hilo/database.sqlite'
sqlite3 /tmp/prueba.sqlite 'pragma integrity_check; select count(*) from orders;'
```

La ruta que se le pasa es la de la base **local**, la misma que nombra
`/etc/litestream.yml`; de ahí saca a qué réplica ir. Si eso devuelve `ok` y una
cuenta de pedidos que tiene sentido, el respaldo sirve. Mide cuánto te tomó: ese
número es tu tiempo de recuperación real.

### Restaurar de verdad

```sh
sudo systemctl stop hilo-api hilo-worker hilo-scheduler litestream
sudo mv /var/lib/hilo/database.sqlite /var/lib/hilo/database.sqlite.roto
sudo bash -c 'set -a; . /etc/default/litestream; set +a
litestream restore -o /var/lib/hilo/database.sqlite /var/lib/hilo/database.sqlite.roto'
sudo chown hilo:hilo /var/lib/hilo/database.sqlite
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
`ADMIN_EMAIL`, y con ellas los tres avisos de la tienda: pedido nuevo, pedido
pagado y pago que espera revisión. Vacío los apaga todos, así que una venta
solo se vería entrando al backoffice.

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
