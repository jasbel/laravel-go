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
4. Apuntar `api-tienda.asbel.dev`, `admin-tienda.asbel.dev` y `mariel.asbel.dev`
   a la IP estática.
   `tienda.asbel.dev` no apunta acá: lo sirve Cloudflare.

## Los nombres en Cloudflare

La zona `asbel.dev` tiene un comodín `*.asbel.dev` apuntando a Vercel, así que
cada nombre de la tienda necesita su propio registro: el que existe gana al
comodín, pero el que falta se va a Vercel y contesta un 404 ajeno.

| Nombre | Registro | Nube | Qué sirve |
| --- | --- | --- | --- |
| `api-tienda.asbel.dev` | `A` → `18.191.112.167` | gris primero, naranja después | La API que lee la vitrina |
| `admin-tienda.asbel.dev` | `A` → la misma IP | gris primero, naranja después | El backoffice (mismo proceso Go) |
| `mariel.asbel.dev` | `A` → la misma IP | gris primero, naranja después | El panel del salón (mismo proceso Go) |
| `tienda.asbel.dev` | lo crea Cloudflare al añadir el dominio al Worker | naranja | La vitrina de Astro |
| `nasdix.asbel.dev` | lo crea Cloudflare al añadir el dominio al Worker | naranja | La misma vitrina vestida de Nasdix |
| `perfumes.asbel.dev` | lo crea Cloudflare al añadir el dominio al Worker | naranja | La misma vitrina, solo perfumería |
| `marielbeautyhousemakeup.asbel.dev` | attach al Worker + ruta de zona manual, ver abajo | naranja | El sitio público del salón: catálogo y reservas por WhatsApp |

Los nombres del servidor arrancan en **gris (DNS-only)** a propósito: Caddy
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

**Los subdominios nuevos de la vitrina pueden quedarse en el portafolio sin
avisar.** La zona tiene una ruta de Worker comodín (`*.asbel.dev/*` → el
portafolio) que gana para cualquier subdominio sin registro DNS propio. Al
attachar `marielbeautyhousemakeup.asbel.dev` con wrangler, Cloudflare registró
el dominio en la cuenta (`workers/domains`) pero no le creó registro ni ruta en
la zona, y el sitio seguía mostrando el portafolio. El diagnóstico: `curl
https://marielbeautyhousemakeup.asbel.dev/` devolvía el HTML del portafolio
mientras `npx wrangler triggers deploy` decía «custom domain». La cura fue crear
la ruta específica a mano (la DNS proxieada del comodín ya trae el tráfico al
borde, y la ruta específica le gana al comodín):

```sh
curl -sS -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
	-d '{"pattern":"marielbeautyhousemakeup.asbel.dev/*","script":"hilo-vitrina"}' \
	"https://api.cloudflare.com/client/v4/zones/$ZONE/workers/routes"
```

Al añadir otro subdominio de la vitrina, comprobar la respuesta del edge y, si
sirve el portafolio, crearle su ruta igual.

`tienda.asbel.dev` no se crea a mano. Sale de `npm run deploy` en `vitrina/` y
del dominio que se le añade al Worker después; un registro escrito antes de que
el Worker exista deja el nombre resolviendo a nada.

La misma zona tiene cuatro registros más que no sirven ninguna página y que son
los que hacen que el correo llegue: están en [El correo](#el-correo).

## La llave

Todo lo que sigue entra por ssh, y los scripts llaman a `ssh` y a `rsync` sin
`-i`. La llave tiene que estar en `~/.ssh/config` —o cargada en el agente—, o el
despliegue se corta en el primer paso con un `Permission denied (publickey)` que
no dice cuál falta.

La llave de la instancia es **`~/.ssh/ssh-tienda.pem`**, la que Lightsail deja
descargar al crearla; `~/.ssh/id_rsa` no tiene nada que ver y es la que ssh
prueba sola si no hay config. En una máquina nueva:

```sh
chmod 400 ~/.ssh/ssh-tienda.pem
cat >> ~/.ssh/config <<'FIN'
Host 18.191.112.167 hilo
	HostName 18.191.112.167
	User ubuntu
	IdentityFile ~/.ssh/ssh-tienda.pem
	IdentitiesOnly yes
FIN
chmod 600 ~/.ssh/config
```

Con eso `ssh hilo` entra, y los `ubuntu@TU_IP` de abajo funcionan tal cual.
`IdentitiesOnly yes` evita que ssh ofrezca primero las demás llaves del agente y
el servidor corte la conexión por intentos de más.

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

# Los tres nombres del mismo proceso. Vacío solo confía en el host de APP_URL y
# sus subdominios, y admin-tienda no es subdominio de api-tienda: el backoffice
# entero contestaría 400 Bad Request.
TRUSTED_HOSTS=api-tienda.asbel.dev,admin-tienda.asbel.dev,mariel.asbel.dev

# El dominio propio del salón: la dueña, la cajera y las especialistas solo
# entran por ahí, y quien no es del salón no entra por ahí.
SALON_HOST=mariel.asbel.dev

# La vitrina corre en Cloudflare, en otro host, así que su origen va nombrado.
# Con la lista puesta la API permite credenciales, que es lo que deja viajar la
# cookie de la sesión del cliente entre los subdominios. Cada vitrina de marca
# suma su origen a la lista: la API no lo deduce del dominio.
CORS_ALLOWED_ORIGINS=https://tienda.asbel.dev,https://nasdix.asbel.dev,https://perfumes.asbel.dev,https://marielbeautyhousemakeup.asbel.dev

R2_ENDPOINT=...
R2_PUBLIC_BUCKET=...
R2_PUBLIC_URL=https://cdn.asbel.dev
R2_PRIVATE_BUCKET=...
R2_BACKUPS_BUCKET=...

QR_PROVIDER=baneco
QR_WEBHOOK_SECRET=...    # algo largo y aleatorio
# "log" acá apaga todo el correo en silencio. Ver «El correo».
MAIL_MAILER=resend
RESEND_API_KEY=...
MAIL_FROM_ADDRESS=send@asbel.dev   # tiene que ser del dominio verificado en Resend
MAIL_FROM_NAME=Hilo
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

Toma `/etc/caddy/Caddyfile.hilo`, cambia los nombres de dominio por los tuyos
y muévelo:

```sh
sudo mv /etc/caddy/Caddyfile.hilo /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

En un servidor ya armado `provision.sh` no vuelve a copiarlo, y `npm run deploy`
tampoco lo toca. Cualquier cambio a `deploy/Caddyfile` (un nombre nuevo como
`mariel.asbel.dev`, el filtro de un log) se sube con:

```sh
npm run deploy:caddy
```

Compara el archivo del repo con `/etc/caddy/Caddyfile` y muestra la diferencia
(las líneas con «-» están solo en el servidor y se pierden), pregunta, lo valida
con `caddy validate` en el servidor antes de instalarlo, guarda el anterior en
`/etc/caddy/Caddyfile.anterior` y recarga Caddy. Si no es válido, el servidor
sigue con el que tenía. Para volver atrás:
`sudo cp /etc/caddy/Caddyfile.anterior /etc/caddy/Caddyfile && sudo systemctl reload caddy`.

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

### Entrar al servidor

```sh
npm run server                          # una terminal en el servidor
npm run server -- migrate:status        # un comando de la aplicación, como hilo
npm run server -- user:create -scope=salon_cashier
npm run server -- user:password -email=cajera@ejemplo.com   # contraseña nueva
```

Es `./deploy/server.sh ubuntu@TU_IP`. Con argumentos los pasa a
`/srv/hilo/app` como el usuario `hilo` y desde `/srv/hilo`, que es como hay que
correrlos para que lean el `.env` y la base correctos. Abre con `-t`, así los
comandos que preguntan (la contraseña de `user:create`) leen del teclado.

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

Las cuentas de una sola sección se crean igual, añadiendo el alcance:
`-scope=perfumes` para perfumería, `-scope=bazar` para Bazar USA, `-scope=salon`
para la administradora del salón y `-scope=salon_cashier` para la cajera. Con `bazar` se
administran solo los productos, las categorías y el catálogo de esa sección;
pedidos, pagos, deudas y ajustes siguen siendo pantallas compartidas de toda la
tienda. Las contraseñas de producción se definen en el servidor y no se guardan en
el repositorio.

En producción valen sembrar las fichas de la pantalla de captura y las categorías
iniciales de Bazar USA; el catálogo y el `admin` son datos de demo:

```sh
sudo -u hilo env -C /srv/hilo /srv/hilo/app db:seed presets --force
sudo -u hilo env -C /srv/hilo /srv/hilo/app db:seed bazar --force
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
PUBLIC_STORE_WHATSAPP=59168499480
PUBLIC_PERFUMES_URL=https://perfumes.asbel.dev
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

Los dominios también se pueden attachar con wrangler, inyectando `routes` en el
`wrangler.json` que genera el build y deployando los triggers:

```sh
node -e 'const fs=require("fs"),p="dist/server/wrangler.json",c=JSON.parse(fs.readFileSync(p,"utf8"));
c.routes=[{pattern:"tienda.asbel.dev",custom_domain:true},{pattern:"nasdix.asbel.dev",custom_domain:true},{pattern:"perfumes.asbel.dev",custom_domain:true},{pattern:"marielbeautyhousemakeup.asbel.dev",custom_domain:true}];
fs.writeFileSync(p,JSON.stringify(c,null,2))'
npx wrangler triggers deploy -c dist/server/wrangler.json
```

**La lista es el estado completo, no un añadido.** Un triggers deploy con solo
un dominio desattacha los demás y la tienda queda fuera del aire en minutos
(526). Si la config no trae `routes`, wrangler no toca los dominios existentes:
por eso el `npm run deploy` de todos los días es seguro. Y si el nombre ya tiene
registros DNS ajenos (Vercel, otro host), Cloudflare se niega hasta borrarlos.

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

El secreto viaja en esa URL, así que `deploy/Caddyfile` lo tapa en
`/var/log/caddy/api.log`. En un servidor ya armado ese bloque llega con
`npm run deploy:caddy`, y los logs viejos todavía tienen el secreto escrito.

## El correo

Casi ningún cliente de La Paz o Potosí tiene correo, pero el que lo deja recibe
en ese correo **la única copia durable de su enlace al pedido**: el token va en
el enlace, no hay cuenta ni contraseña. Y `ADMIN_EMAIL` es el único canal que
avisa de una venta sin entrar al backoffice. Por eso el correo no es un adorno.

### La cadena, de punta a punta

```
handler/acción  →  mail.Queue  →  tabla jobs  →  hilo-worker  →  Resend  →  Gmail
```

Cuatro eslabones que se rompen por separado, y cada uno falla distinto:

| Eslabón | Qué lo controla | Síntoma si falla |
| --- | --- | --- |
| Se encola | `mail.Queue` en `actions/notify.go` | nada en la tabla `jobs` |
| Se procesa | `hilo-worker` | la fila se queda en `jobs`, creciendo |
| Se manda | `MAIL_MAILER` + `RESEND_API_KEY` | con `log`, se escribe al journal y **nadie lo recibe** |
| Se entrega | DNS de `asbel.dev` | Resend lo acepta pero Gmail lo manda a spam o lo rechaza |

El tercero fue el que nos tuvo apagados hasta el 2026-12-12: el código, la clave
y el DNS estaban listos, y `/srv/hilo/.env` decía `MAIL_MAILER=log`. El mailer
`log` no es un error, es un destino: escribe el correo entero en el journal y
contesta que todo salió bien. No hay fila fallida, no hay excepción, no hay nada
que mirar. **Un correo que no llega y una cola sin errores apunta siempre acá.**

### Lo que hay puesto

En `/srv/hilo/.env` (el original es `.env.produccion`):

```sh
MAIL_MAILER=resend              # "log" apaga todo el correo en silencio
RESEND_API_KEY=re_...
MAIL_FROM_ADDRESS=send@asbel.dev
MAIL_FROM_NAME=Hilo
ADMIN_EMAIL=asbel.elmec@gmail.com
```

En Resend: el dominio `asbel.dev` **verificado**, región `sa-east-1`. Un dominio
sin verificar hace que cada envío devuelva 403, así que eso se ve en la cola como
fila fallida, no en silencio.

En el DNS de Cloudflare, cuatro registros que sostienen la entrega. Los tres
primeros los pidió Resend al verificar el dominio; el cuarto lo pusimos nosotros:

| Registro | Valor | Para qué |
| --- | --- | --- |
| TXT `resend._domainkey` | la clave pública | **DKIM**: firma cada correo. Es lo que prueba que salió de nosotros. |
| CNAME `send` | `send.forge.rmta.net` | el camino de vuelta del sobre, y de ahí sale el **SPF** del remitente real |
| MX + TXT de la raíz | Cloudflare Email Routing | el correo **entrante** de `asbel.dev`. No tiene nada que ver con el saliente. |
| TXT `_dmarc` | `v=DMARC1; p=none; rua=mailto:asbel.elmec@gmail.com; fo=1; adkim=r; aspf=r` | **DMARC**: le dice a Gmail qué hacer con un correo que dice venir de nosotros y no está firmado |

Lo que hay que entender de esos cuatro, porque es la parte que confunde:

- El SPF de la **raíz** (`include:_spf.mx.cloudflare.net`) es del correo entrante
  y no nombra a Resend. **No hace falta que lo nombre.** DMARC no mira ese
  registro: mira el dominio del sobre, que es `send.asbel.dev`, y ese sí trae el
  SPF correcto siguiendo el CNAME.
- `adkim=r; aspf=r` dicen «alineación relajada», y son obligatorios acá: el
  sobre sale de `send.asbel.dev` y el `From:` dice `asbel.dev`. Con alineación
  estricta no coincidirían y DMARC fallaría aunque todo lo demás esté bien.
- `p=none` significa **solo observa**: Gmail reporta pero no bloquea nada. Es el
  modo seguro para empezar, y el que no puede romper una venta.

### Subir de `p=none` cuando los reportes lo confirmen

`rua=` manda un XML diario de Google y Microsoft con todo el que manda correo en
nombre de `asbel.dev`. Cuando un par de semanas de reportes muestren que solo
Resend aparece, conviene pasar a `p=quarantine` y después a `p=reject`. Eso es lo
que impide que alguien falsifique un correo de la tienda con un enlace de pago
suyo — el fraude obvio contra este negocio. Hasta entonces, `p=none` no protege
de nada: solo informa.

### Probar que el correo sale de verdad

Pedir un enlace de recuperación es el disparador más barato: no cambia nada en la
base (el token caduca) y recorre la cadena entera.

```sh
curl -sS -X POST https://api-tienda.asbel.dev/api/account/password/forgot \
  -H 'Content-Type: application/json' \
  -d '{"email":"asbel.elmec@gmail.com"}'
```

La respuesta es la misma exista o no la cuenta —a propósito, para que nadie
averigüe quién compra acá—, así que **la respuesta no prueba nada**. Lo que
prueba es lo de abajo:

```sh
# 1. ¿Lo procesó el worker? Se ve "laravel.mail.deliver" con su duración.
ssh ubuntu@TU_IP 'sudo journalctl -u hilo-worker --since "5 minutes ago" --no-pager | tail'

# 2. ¿Quedó algo trabado o fallido? (db:info cuenta jobs y failed_jobs)
ssh ubuntu@TU_IP 'sudo -u hilo env -C /srv/hilo /srv/hilo/app db:info'

# 3. ¿Lo entregó Resend? Mirar "last_event": "delivered".
curl -sS -H "Authorization: Bearer $RESEND_API_KEY" 'https://api.resend.com/emails?limit=5'
```

Si el paso 1 no dice nada, el worker está caído o `mail.Queue` nunca corrió. Si
dice `deliver` y el paso 3 no muestra el correo, el mailer es `log`. Si Resend
lo muestra con `last_event` distinto de `delivered`, el problema ya es del buzón
del destinatario (rebote, spam) y se lee en el panel de Resend.

### No preguntarle a la base adivinando su ruta

La base de producción **no está** en `/srv/hilo/storage/`, donde la pondría un
Laravel nuevo: vive en `/var/lib/hilo/database.sqlite`, fuera de `/srv/hilo`, para
que un despliegue que reemplaza el código no pueda tocarla. Lo nombra
`DATABASE_URL`.

Y acá está la trampa, que ya nos costó un susto de verdad:

```sh
sqlite3 /srv/hilo/storage/database.sqlite "select count(*) from orders;"
# Error: no such table: orders        ← y además acaba de CREAR ese archivo
```

**`sqlite3` crea el archivo que no encuentra.** No avisa, no falla: abre una base
nueva y vacía, de cero bytes, y a partir de ahí toda consulta contesta `no such
table`. La tienda está entera y uno está leyendo un archivo que él mismo fabricó
hace un segundo. Es el falso negativo más caro que tiene este montaje: parece
pérdida total de datos y es un error de tipeo.

Dos defensas, y la primera alcanza casi siempre:

```sh
# 1. Preguntarle a la aplicación, que no puede equivocarse de archivo.
sudo -u hilo env -C /srv/hilo /srv/hilo/app db:info

# 2. Si hay que usar sqlite3, SIEMPRE con -readonly: se niega a crear nada.
sudo sqlite3 -readonly /var/lib/hilo/database.sqlite "select count(*) from orders;"
```

`db:info` saca la ruta de `pragma database_list` sobre la conexión que la
aplicación tiene abierta —no del entorno, ni de lo que uno recuerde—, y con ella
el tamaño del archivo, el `journal_mode` y las filas de `users`, `products`,
`orders`, `jobs` y `failed_jobs`. Si eso dice `0.0 MiB` y «la tabla no existe»,
entonces sí hay un problema real. Lo vigilan dos pruebas en
`tests/feature/db_info_test.go`.

Lo que **no** puede pasar, por si tranquiliza: un `DATABASE_URL` vacío no hace que
la aplicación se caiga a una base vacía, la deja sin arrancar con `laravel: the
application has no database`. El riesgo es solo de quien consulta a mano.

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
sqlite3 -readonly /tmp/prueba.sqlite 'pragma integrity_check; select count(*) from orders;'
```

El `-readonly` no es adorno: sin él, un `restore` que no escribió nada deja que
`sqlite3` cree el archivo de cero bytes, y `integrity_check` contesta `ok` sobre
una base vacía. Un ensayo de restauración que miente es peor que no hacerlo.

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
- **`sqlite3` crea la base que no encuentra.** Una ruta mal escrita no da error:
  abre un archivo nuevo de cero bytes y después todo contesta `no such table`,
  que se lee igual que haber perdido la tienda entera. `db:info` o `-readonly`,
  nunca una ruta a pulso. Está contado en
  [No preguntarle a la base adivinando su ruta](#no-preguntarle-a-la-base-adivinando-su-ruta).
- **`MAIL_MAILER=log` apaga el correo sin que nada falle.** No es un error: es un
  destino que escribe el correo en el journal y contesta que salió bien. Cola sin
  fallas, cliente sin su enlace al pedido. Está contado en [El correo](#el-correo).
