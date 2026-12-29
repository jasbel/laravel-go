# Hilo — tienda de camisas y poleras

Una tienda de prueba construida para conocer **Laravel Go** (beta, `go.laravel.com` v0.2.0) con una **vitrina en Astro**.

- **Backoffice** (Inertia + React + Tailwind): productos con fotos y tallas, categorías, pedidos y la **verificación de pagos**.
- **Carga desde el celular**: una pantalla pensada para el pulgar que abre la cámara, sube cada foto mientras escribes y publica el producto de una vez (`/products/capture`).
  - Abre la cámara **dentro de la app**, con una guía para encuadrar y disparo seguido (requiere **HTTPS**); si el navegador no la permite, usa la cámara del teléfono o la galería.
  - La **primera foto** se sube en segundo plano y, con `AI_KEY` configurado, el asistente lee la foto y llena nombre, descripción y categoría; luego puedes agregar más fotos.
  - Las fichas del nombre **aprenden**: cada grupo tiene un «+» para agregar una palabra, que queda guardada para los próximos productos.
  - Un producto dejado a medias queda como **borrador** y se ofrece para continuarlo; también se puede terminar desde el formulario de escritorio.
- **API JSON** para la vitrina: catálogo, pedidos y pagos.
- **Vitrina pública** (Astro 7, `vitrina/`): catálogo, carrito, checkout y la pantalla de pago por **QR**.
- **Pago por QR**: en producción cobra el **Banco Económico** («QR Simple», interbancario: el cliente paga desde la app del banco que tenga); en desarrollo un adquirente *sandbox* hace de banco. El pago se confirma solo con la respuesta del banco; si el cliente envía su comprobante, un administrador lo verifica a mano.

## Cómo se organiza

```
Administrador                         Comprador (sin cuenta)
     │                                       │
     ▼                                       ▼
Backoffice  http://localhost:8000      Vitrina  http://localhost:4321
Inertia + React                        Astro (SSR) + islas React
     │                                       │  /api y /storage se proxean a :8000
     └──────────────────┬────────────────────┘
                        ▼
              Laravel Go  (raíz de este repo)
              routes/ → handlers/ → actions/ → models/
              acquirer/ (banco QR: Provider + Baneco + Sandbox)
```

| Carpeta | Qué contiene |
| --- | --- |
| `bootstrap/`, `routes/` | Configuración de la app y rutas: `web.go` (backoffice), `api.go` (vitrina), `webhooks.go` (aviso del banco). |
| `handlers/` | Un paquete por recurso; los handlers solo leen la petición, llaman a una acción y responden. |
| `actions/` | Las operaciones del negocio: reservar stock, crear el QR, conciliar el pago, adjuntar comprobante, verificar, rechazar y el barrido programado. |
| `models/` | Modelos con sus relaciones y la política `ManageStore`. |
| `acquirer/` | La interfaz `Provider` que ofrece un banco o agregador QR, `Baneco` (el Banco Económico) y `Sandbox`, su implementación de prueba. |
| `vision/` | La interfaz `Provider` del modelo que lee las fotos, y `ZAI`, que habla con la API de Z.ai. |
| `storefront/` | Las formas JSON que la vitrina consume. |
| `backoffice/`, `orderaccess/`, `rules/` | Middleware de administradores, middleware del token secreto de un pedido y reglas de validación en español. |
| `resources/js/` | Las páginas Inertia del backoffice. |
| `vitrina/` | La aplicación Astro. |
| `tests/feature/` | Tests de característica HTTP. |

## Requisitos

- Go 1.27 o posterior y el CLI `laravel` ([instalación](https://laravel.com/go/docs/installation)).
- Node.js 22.18+ (o 24.11+).
- Nada más: la base de datos es SQLite.

## Puesta en marcha

```bash
laravel migrate:fresh --seed   # crea la base y el catálogo de demo
npm install                    # dependencias del backoffice
npm run build                  # o deja que `npm run dev` compile en vivo
npm --prefix vitrina install   # dependencias de la vitrina
```

Levanta todo junto (API, cola, Vite, scheduler y vitrina):

```bash
npm run dev
```

| Qué | Dónde |
| --- | --- |
| Vitrina | http://localhost:4321 |
| Backoffice | http://localhost:8000 |

Cuentas del backoffice en local, cada una con su alcance:

| Cuenta | Correo | Contraseña | Alcance |
| --- | --- | --- | --- |
| Admin | `admin@hilo.test` | `password` | Toda la tienda (la crea el seeder `admin`) |
| Perfumería | `perfumes@hilo.test` | `password` | Solo perfumes (la crea el seeder `perfumes`) |
| Bazar USA | `iiotatlas@gmail.com` | en `secret.md` | Solo Bazar USA (creada con `laravel user:create --scope bazar`) |

Solo valen en tu máquina: en producción cada cuenta se crea con su propia contraseña, que no se guarda en el repositorio (ver [docs/deploy.md](docs/deploy.md)).

Para correr por separado usa `laravel dev` (API + cola + Vite), `laravel schedule:work` y `npm --prefix vitrina run dev`.

> El scheduler expira los QR vencidos y cancela los pedidos que nadie pagó. Sin él, esas dos cosas no ocurren solas.

## Probar el pago

1. En la vitrina agrega una prenda al carrito y completa el checkout.
2. En la pantalla de pago elige **Generar mi QR**. La página se queda consultando el estado.
3. En el backoffice abre *Verificaciones* → el pago pendiente y usa el **Banco sandbox**:
   - *Cobro exitoso*: la vitrina pasa a «¡Pago verificado!» sola.
   - *Monto menor*: el pago queda **para revisar**, porque el dinero no coincide con el pedido.
   - *Rechazo*: el cliente puede volver a intentar.
4. El otro camino: en la vitrina elige **Enviar comprobante**, sube una foto y verifica o rechaza desde *Verificaciones*.

Las rutas del banco sandbox existen fuera de producción (`APP_ENV`).

## Cómo se verifica un pago

1. **El aviso del banco no es prueba.** `POST /webhooks/qr` solo recibe la referencia del cobro; la app pregunta al adquirente por su estado antes de cambiar nada.
2. **La palabra del banco manda.** Si cobró el monto exacto, el pedido pasa a pagado. Si cobró otro monto, el pago va a revisión y el cliente no puede volver a pagar hasta que alguien decida.
3. **Respaldo manual.** El cliente puede subir su comprobante; un administrador lo marca como verificado o lo rechaza con un motivo que el cliente verá.
4. **Nada queda colgado.** El scheduler vuelve a preguntar al banco por los cobros sin resolver (por si el cliente pagó y cerró la página), vence los QR y cancela pedidos abandonados devolviendo el stock.

### Conectar el Banco Económico

Pon `QR_PROVIDER=baneco` y las variables `QR_BANECO_*` que el banco entrega al
habilitar su API de Cobros QR Simple: la URL del gateway, el usuario y la
contraseña de la API, la cuenta en bolivianos que recibe el dinero, y la llave
AES de 32 caracteres con la que viajan cifradas la contraseña y la cuenta.

Registra también la URL del aviso de pago con el banco, con el secreto dentro:
`https://tu-dominio/webhooks/qr/<QR_WEBHOOK_SECRET>`. El banco no manda
cabeceras nuestras, así que el secreto en la URL es lo que lo identifica.

> El usuario de la API **se bloquea** tras unos pocos intentos de login
> fallidos: nunca arranques la app apuntando al banco con credenciales de
> relleno.

Para otro banco o agregador, implementa `acquirer.Provider` (`Create` y
`Status`) en `acquirer/` y agrégalo al `switch` de `QR_PROVIDER` en
`services.New`.

## API de la vitrina

| Método y ruta | Para qué |
| --- | --- |
| `GET /api/catalog?category=camisas&q=oxford` | Categorías y productos publicados. |
| `GET /api/catalog/{slug}` | El producto con sus tallas y stock. |
| `POST /api/orders` | Crea el pedido: valida stock, reserva y devuelve el pedido con su `token` secreto. |
| `GET /api/orders/{id}` | Estado del pedido y de su pago (cabecera `X-Order-Token` o `?token=`). |
| `POST /api/orders/{id}/qr` | Genera (o devuelve) el QR del pedido. |
| `POST /api/orders/{id}/voucher` | Sube el comprobante del cliente. |
| `GET /api/cities` | Las ciudades a las que la tienda entrega, que es lo que el registro valida. |
| `POST /api/account` · `POST /api/account/session` · `DELETE /api/account/session` | Cuenta del cliente: registro, ingreso y salida. La sesión viaja en una cookie `HttpOnly`. |
| `GET /api/account` · `PATCH /api/account` · `GET /api/account/orders` | El perfil del cliente y sus pedidos, desde cualquier dispositivo. |
| `POST /api/account/password/forgot` · `POST /api/account/password/reset` · `POST /api/account/verification` | Recuperar la contraseña y confirmar el correo. |
| `POST /webhooks/qr` · `POST /webhooks/qr/{secret}` | Aviso del banco; protegido con `QR_WEBHOOK_SECRET`, en la cabecera `X-QR-Webhook-Secret` o en la URL. |

Los importes viajan como texto con dos decimales (`"149.00"`).

## Variables de entorno

| Variable | Por defecto | Para qué |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | La base. |
| `QR_PROVIDER` | `sandbox` | El adquirente QR: `sandbox` o `baneco`. |
| `QR_EXPIRES_MINUTES` | `15` | Vigencia de cada QR. |
| `QR_WEBHOOK_SECRET` | vacío | Si se define, el banco debe enviarlo en `X-QR-Webhook-Secret` o como último segmento de la URL del aviso. En producción es obligatorio. |
| `QR_BANECO_BASE_URL`, `QR_BANECO_USERNAME`, `QR_BANECO_PASSWORD`, `QR_BANECO_ACCOUNT`, `QR_BANECO_AES_KEY`, `QR_BANECO_BRANCH`, `QR_BANECO_TOKEN_MINUTES` | vacío / `30` | Credenciales del Banco Económico, cuando `QR_PROVIDER=baneco`. |
| `ORDER_ABANDON_MINUTES` | `1440` | Cuánto espera un pedido sin pago antes de cancelarse. |
| `SESSION_LIFETIME` | `7200` | Minutos de inactividad antes de cerrar sesión: 5 días, renovados en cada visita. |
| `AI_KEY` | vacío | Clave del modelo de visión. Sin ella, la pantalla de carga no ofrece sugerencias. |
| `AI_BASE_URL` | `https://api.z.ai/api/paas/v4` | API compatible con OpenAI del modelo. |
| `AI_MODEL` | `glm-5.4` | El modelo con visión que lee las fotos. |
| `AI_REASONING_EFFORT` | `low` | Cuánto razona el modelo: `low`, `high` o `max`. GLM siempre razona, y `low` no gasta tokens en ello. |
| `R2_ENDPOINT`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY` | vacío | Cuenta de Cloudflare R2, donde viven los archivos en producción. Sin `R2_ENDPOINT` todo se queda en `storage/app`. |
| `R2_PUBLIC_BUCKET`, `R2_PUBLIC_URL` | vacío | El bucket de las fotos del catálogo y el dominio que las sirve, que además es la base de sus URLs. |
| `R2_PRIVATE_BUCKET` | vacío | El bucket de los comprobantes de pago; nadie lo lee de fuera. |
| `R2_BACKUPS_BUCKET` | vacío | El bucket donde `db:backup` deja las copias de la base. |
| `TRUSTED_HOSTS` | vacío | Los hosts con los que la aplicación contesta. Vacío significa el de `APP_URL` y sus subdominios; en producción hay que nombrarlos todos (API, backoffice y salón), porque ninguno es subdominio de otro y lo que no está en la lista recibe un 400. |
| `CORS_ALLOWED_ORIGINS` | vacío | Los orígenes que pueden llamar a la API desde el navegador. Vacío cuando comparte dominio con la vitrina; con la lista puesta la API permite credenciales, que es lo que deja viajar la cookie de la sesión. |
| `SALON_HOST` | vacío | El dominio propio del salón. Con él puesto las cuentas del salón solo entran por ahí y las demás no entran por ahí; va también en `TRUSTED_HOSTS`. |
| `STOREFRONT_URL` | `APP_URL` | El dominio de la vitrina, al que apuntan los correos y los dos puentes de los enlaces. |
| `PUBLIC_API_BASE_URL` (en `vitrina/`) | vacío | A dónde llama la vitrina, tanto desde el servidor como desde el navegador. Vacío significa el mismo origen, que es como corre en desarrollo. **Se incrusta al compilar.** |

## Producción

```bash
npm run build && go build -o app . && ./app migrate --force   # API y backoffice
npm --prefix vitrina run deploy                               # vitrina a Cloudflare
```

La aplicación Go y la vitrina se despliegan por separado: la primera a una máquina con disco persistente, la segunda a Cloudflare Workers. Los dos dominios tienen que ser **subdominios de uno solo** (`tienda.` y `api-tienda.` de un mismo dominio): la sesión del cliente es una cookie del host de la API, y el navegador solo la manda desde la vitrina si para él son el mismo sitio. El runbook completo está en [docs/deploy.md](docs/deploy.md).

Programa además `./app schedule:run` cada minuto: expira los QR, vuelve a preguntar al banco por los cobros sin resolver y cancela los pedidos abandonados.

La base es un archivo, así que el servidor necesita **disco persistente** y una **sola instancia**: `DATABASE_URL=sqlite:/var/lib/hilo/database.sqlite` sobre un volumen, no un disco que se estrene en cada despliegue. Los archivos sí van a **Cloudflare R2** (tres buckets: fotos, comprobantes y respaldos), que no cobra egreso y sobrevive a los despliegues; `db:backup` corre a las 02:00 y deja las copias fuera del servidor, que es el único respaldo que sirve cuando el disco es el que falla.

## Pruebas y calidad

```bash
go test ./...                     # tests de característica del backend
go vet ./... && gofmt -l .
npm run check                     # lint, formato y tipos del backoffice
npm --prefix vitrina run check    # tipos de la vitrina
```


agregar ansible si para futuro nos va bien

---

Qué mandar al banco:

Solicito activar la notificación de pago de QR (notifyPaymentQR).
Usuario API: <tu usuario del token>
URL (POST): https://api-tienda.asbel.dev/webhooks/qr/<QR_WEBHOOK_SECRET>
No requiere Bearer Token ni Basic Auth.