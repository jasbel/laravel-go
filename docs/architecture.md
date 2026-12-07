# Arquitectura de Hilo

**Hilo** es una tienda de camisas y poleras (Bolivia, moneda BOB) construida sobre
**Laravel for Go** (`go.laravel.com` v0.2.0, beta) con un diseño **híbrido**:

- un único **backend en Go** (raíz del repo) que expone dos caras:
  - el **backoffice** para administradores, con **Inertia + React + Tailwind**, servido por la propia app;
  - una **API JSON** stateless para la **vitrina pública**;
- la **vitrina** es una aplicación aparte (planificada en **Astro**) que consume esa API.

Base de datos: **SQLite** (archivo `storage/database.sqlite`). Dinero siempre con
`numeric.Decimal`, nunca `float`.

> **Fotografía del código**: 2026-12-06 13:25. La implementación está en curso (cambios
> aún sin commitear). Las secciones marcadas ⏳ describen lo pactado pero todavía ausente
> del repositorio. Mantener este documento al día es parte del trabajo de quien cambia
> la arquitectura.

```
   Administrador                      Comprador (sin cuenta)
        │                                  │
        ▼                                  ▼
  Backoffice ⏳ React               Vitrina pública ⏳ (Astro)
  Auth/Login, Dashboard,            consume JSON de la API
  Products, Categories,                 │
  Orders, Payments                       │
        │                                  │
        ▼                                  ▼
  routes/web.go                     routes/api.go        routes/webhooks.go
  sesión + CSRF + Inertia           /api, sin sesión     sin sesión ni CSRF ni prefijo
  auth.Authenticate                 orderaccess.Token    (lo llama el adquirente)
  + backoffice.Admin                (token del pedido)
        │                                  │                  │
        └──────────────┬───────────────────┴──────────────────┘
                       ▼
             handlers/<recurso>   validan, cargan el modelo de la ruta, responden
                       ▼
                  actions/        PlaceOrder · CancelOrder · CreateQR · Sync ·
                                 Reconcile · AttachVoucher · VerifyPayment ·
                                 RejectPayment · Sweep
                       │
     ┌─────────────────┼─────────────────────┬─────────────────┐
     ▼                 ▼                     ▼                 ▨
  models/          acquirer/             storage/          schedule:
  SQLite           Provider (QR) +       imágenes públicas/   payments-sweep
                   Sandbox               comprobantes privados  (cada minuto)
```

Paquetes de soporte: `storefront/` (formas JSON de la API pública), `services/`
(cableado de dependencias), `rules/` (validación en español), `orderaccess/` y
`backoffice/` (middleware de acceso).

## Puntos de entrada

`bootstrap/app.go` registra cuatro grupos de rutas (más `/up` de salud):

| Grupo | Archivo | Middleware | Para quién |
| --- | --- | --- | --- |
| `Web` | `routes/web.go` | grupo `web` (sesión, cookies cifradas, CSRF) + `auth.Session[models.User]` + `inertia.Middleware` (+ `auth.Authenticate` y `backoffice.Admin` en el grupo `staff`) | Backoffice |
| `API` | `routes/api.go` | ninguno (stateless), prefijo `/api` | Vitrina |
| `Bare` | `routes/webhooks.go` | ninguno (el proveedor no trae sesión ni CSRF) | Adquirente QR |
| `Channels` | `routes/channels.go` | — | Broadcasting (hoy solo queda el ejemplo del scaffold) |

## Paquetes y capas

| Paquete | Responsabilidad |
| --- | --- |
| `bootstrap/app.go` | Ensamblaje: rutas, middleware, `sqlite.Driver`, migraciones, seeders, comandos, schedule, listeners, jobs y `services.New`. Laravel solo ejecuta lo que aquí se registra. `share` comparte `name`, `status` y `auth.user` con toda página Inertia. |
| `routes/` | Definición de rutas por grupo; sin lógica. |
| `handlers/<recurso>/` | Una función por acción (`Index`, `Store`…). Validan con `r.Validate`, cargan el modelo de la ruta con `model.FromRoute`, delegan a `actions` y responden (`inertia.Render` para el panel, `web.JSON` para la API). Los verbos que no son CRUD van en sub-recursos (`ordercancellations`, `paymentverifications`, `paymentrejections`, `sandboxpayments`, `productdrafts`, `productimages`, `productsuggestions`, `productpublications`). |
| `actions/` | Lógica de dominio reutilizable, en funciones: `PlaceOrder`, `CancelOrder` (pedidos); `CreateQR`, `Sync`, `Reconcile`, `AttachVoucher`, `VerifyPayment`, `RejectPayment`, `OpenPayment`, `Sweep` (pagos); `PublishProduct`, `PruneDrafts` (inventario). Transacciones con `db.Transaction`. |
| `models/` | Structs mapeados a tablas (`model:"has_many"`, `belongs_to`, `count`) + reglas de dominio: estados, token secreto del pedido, slugs auto-generados, `ManageStore()` (habilidad de administrador). |
| `storefront/` | Formas JSON de la API pública (`ProductCard`, `Product`, `Order`, `Payment`…). Oculta lo interno (p. ej. el hash del token) y decide qué ve la vitrina. |
| `acquirer/` | Abstracción del proveedor de cobros QR: interfaz `Provider{Create, Status}`, error `ErrNotFound`, e implementación `Sandbox` en memoria. Un adquirente real se agrega implementando la interfaz. |
| `vision/` | Abstracción del modelo que lee las fotos: interfaz `Provider{Describe}` e implementación `ZAI` (API de chat compatible con OpenAI). Sin `AI_KEY` no se construye y la pantalla de carga oculta el botón de sugerencia. |
| `orderaccess/` | Middleware `Token`: para operar sobre un pedido hay que traer su token secreto (`X-Order-Token` o `?token=`), comparado en tiempo constante contra el hash guardado. |
| `backoffice/` | Middleware `Admin`: `auth.Authorize(r, models.ManageStore())`; solo administradores. |
| `services/` | Cableado: `QR acquirer.Provider`, `Sandbox`, `QRExpiresIn`, `AbandonAfter`, `WebhookSecret`, `Vision`, construidos desde `.env` en `New` (una vez, compartidos por toda la app → deben ser goroutine-safe). |
| `rules/` | Reglas de validación con mensajes en español (`Required`, `Email`, `Image`, `Slug`…). |
| `commands/` | `products:prune-drafts` (borra borradores abandonados) y el schedule: `payments-sweep` cada minuto con `WithoutOverlappingFor(5 * time.Minute)` y `products:prune-drafts` a diario. |
| `database/` | Migraciones forward-only, seeders (`admin`, `catalog` y `presets`), factories para tests. |
| `jobs/`, `listeners/`, `events/` | Vacíos: no hay colas, eventos ni listeners; la verificación es síncrona y el barrido la cubre. |

## Datos

| Tabla | Columnas clave |
| --- | --- |
| `users` | la del scaffold + `is_admin` |
| `categories` | `name`, `slug` (único) |
| `products` | `category_id` (FK, restrict), `name`, `slug` (único), `description`, `price` `decimal(10,2)`, `is_active`, `status` `draft/published` (por defecto `published`) |
| `product_variants` | `product_id` (FK, cascade), `size`, `stock` (único `product_id`+`size`) |
| `product_images` | `product_id` (FK, cascade), `path`, `position` |
| `product_presets` | `category_id` (FK nullable, cascade), `kind` (`base/tela/manga/corte/color`), `value`, `position` — las palabras que la pantalla de carga ofrece como chips |
| `product_suggestions` | `product_id` (cascade), `image_path`, `name`, `description`, `color`, `category_id` (nullable), `created_at` — lo que el modelo de visión leyó en la portada; evita pagar dos veces por la misma foto |
| `orders` | `status` enum `pending/paid/cancelled`, `customer_name/email/phone`, `total` `decimal(10,2)`, `currency` (3), `token_hash`, `paid_at`, `cancelled_at` |
| `order_items` | `order_id` (cascade), `product_id`/`variant_id` (nullable, null on delete: el ítem sobrevive al producto), `product_name`, `size`, `unit_price`, `quantity`, `subtotal` — **precios congelados al comprar** |
| `payments` | `order_id` (cascade), `amount`, `status` enum `pending/review/paid/rejected/expired`, `qr_reference`, `qr_payload`, `expires_at`, `voucher_path`, `voucher_note`, `review_reason`, `rejection_reason`, `reviewed_by_id` (FK users), `reviewed_at`, `paid_at` |

Notas:

- Slugs auto-generados desde el nombre (quita acentos, añade `-2`, `-3`… si está tomado).
- Código de pedido legible: `PED-000001` (derivado del ID, no se guarda).
- En SQLite una columna `decimal` guarda las fracciones como float (~15 dígitos). Con
  `decimal(10,2)` se está dentro de la precisión segura; no ampliar la escala sin
  considerar columna de texto.
- Un pedido puede tener varios `payments` (QR re-expedido, comprobante tras rechazo…).

## Acceso e identidad

Dos mecanismos independientes:

1. **Backoffice** — sesión de navegador (`auth.Session[models.User]`), login en
   `/login` con límite de 5 intentos/minuto por correo+IP. La sesión dura
   `SESSION_LIFETIME` (5 días) de inactividad y se renueva en cada petición, que es
   el «refresh» que necesitan los celulares que cargan inventario; **no** se usa la
   cookie «remember me» (dura 400 días). Todo el panel exige `auth.Authenticate` +
   `backoffice.Admin` (`users.is_admin`).
2. **Cliente de la tienda** — **sin cuentas**. Al hacer checkout el pedido recibe un
   token secreto aleatorio (`models.NewToken()`); se guarda solo su hash SHA-256 y el
   token se devuelve **una única vez** en la respuesta. Quien tiene el token ve y paga
   el pedido (`orderaccess.Token`). Los carritos viven en el cliente: no hay carrito
   en el servidor.

## Flujos principales

### 1. Catálogo (vitrina, sin autenticación)

- `GET /api/catalog?category=<slug>&q=<texto>`: categorías (con conteo de productos
  activos) y productos activos con categoría, imágenes y variantes; filtro por
  categoría y búsqueda por nombre; más recientes primero. **Sin paginación.**
- `GET /api/catalog/{product:slug}`: ficha con descripción, imágenes y variantes
  (talla y stock).

Las URLs de imágenes son **relativas** (`/storage/<path>`): la vitrina debe prefijar
el origen de la API.

### 2. Checkout (sin carrito en servidor)

`POST /api/orders` con `{customer: {name, email, phone}, items: [{variant_id, quantity}]}` (1–50 ítems, cantidad 1–99) → `actions.PlaceOrder`:

- dentro de una transacción, reserva el stock con un update condicional
  (`where stock >= ?` → `stock - ?`), fusionando líneas de la misma talla;
- si algo no se puede servir, responde con error de validación por campo;
- registra el pedido `pending` con moneda `BOB` y los precios del momento;
- responde `201` con el pedido y su **token**.

### 3. Página del pedido (sondeo)

`GET /api/orders/{order}` (con token) → `actions.Sync`: reconcilia los pagos
pendientes con el adquirente, recarga y devuelve el pedido con `can_request_qr` y
`can_upload_voucher`, pensado para que la página de pago haga *polling*.

### 4. Pago con QR

`POST /api/orders/{order}/qr` → `actions.CreateQR`:

- si hay un pago abierto en revisión → `409`; si hay uno pendiente vigente → lo
  devuelve (`200`); si no, pide el QR al adquirente y crea un `payments` `pending`
  con referencia, *payload* y vencimiento (`QR_EXPIRES_MINUTES`, 15 por defecto) → `201`;
- sin adquirente configurado (`QR_PROVIDER` ≠ `sandbox` y ninguno real) → `503`.

### 5. Verificación automática (la única prueba de pago es el adquirente)

`actions.Reconcile` pregunta al adquirente por la referencia y mueve el pago:

- **pagado por el monto justo** y pedido pendiente → pago `paid` + pedido `paid`
  (transacción);
- **pagado por otro monto** o pedido ya resuelto → `review` con el motivo;
- **rechazado** → `rejected` (salvo que ya estuviera `expired`);
- **pendiente** y vencido → `expired`.

La dispara: el sondeo de la página, `CreateQR`, la subida de comprobantes, la ficha
de pago del backoffice, el webhook y el barrido. Un `ErrNotFound` del adquirente se
interpreta como pendiente.

### 6. Respaldo manual (comprobante)

`POST /api/orders/{order}/voucher` (con token): imagen obligatoria ≤ 5 MB y nota
opcional ≤ 200 → `actions.AttachVoucher` guarda el archivo en el disco privado
(`vouchers/`) y deja el pago en `review`. `GET /api/orders/{order}/voucher`
(devuelve el último comprobante, también con token).

### 7. Revisión en el backoffice

- `POST /payments/{payment}/verification` → `VerifyPayment`: marca pagado (queda
  registrado quién verificó).
- `POST /payments/{payment}/rejection` (motivo ≤ 500) → `RejectPayment`: rechaza; el
  cliente puede volver a pedir un QR.

### 8. Cancelación y abandono

- Manual: `POST /orders/{order}/cancel` → `actions.CancelOrder`: solo pedidos
  `pending`; vence sus pagos pendientes, **devuelve el stock** y marca `cancelled`.
- Automática: el barrido cancela los `pending` más viejos que
  `ORDER_ABANDON_HOURS` (24 h por defecto), excepto los que tienen un pago en revisión.

### 9. Simulador (solo desarrollo)

`POST /payments/{payment}/sandbox` (registrada solo con `APP_ENV=local`) con
`outcome` `paid` / `underpaid` (10 Bs menos) / `rejected`: hace que el banco
sandbox actúe y luego reconcilia. Los cobros del sandbox viven en memoria: se pierden
al reiniciar (y `Reconcile` los tratará como pendientes).

### 10. Carga de inventario desde el celular

1. El panel muestra «Agregar producto» en primera plana (`/products/capture`).
2. Al sacar la primera foto, la pantalla crea el borrador (`POST /products/drafts`):
   un producto con `status=draft`, `is_active=false`, nombre «Borrador» y la
   categoría del último producto cargado.
3. Cada foto se encoge en el navegador y sube sola
   (`POST /products/{product}/images`), mientras el administrador escribe. La
   primera es la portada; `PATCH .../images/{image}` con `position: 0` cambia cuál.
4. Lo que se escribe se guarda con `PATCH /products/drafts/{product}` (campos
   opcionales con `validation.Sometimes`), por si se corta la señal.
5. `POST /products/{product}/suggestion` manda la portada al modelo de visión y
   devuelve nombre, descripción, color y categoría sugeridos; la respuesta queda
   guardada contra esa foto, así que pedirla de nuevo no cuesta otra llamada.
6. `POST /products/{product}/publication` valida todo junto (nombre, categoría,
   precio, tallas y al menos una foto), regenera el slug desde el nombre, crea las
   variantes y pasa el producto a `published`. Recién ahí aparece en la vitrina.
7. Los borradores que nadie termina los borra `products:prune-drafts` a las 72 h.

Un borrador nunca se ve en la vitrina: `models.OnSale` exige `status=published` y
`is_active`.

## Estados

**Pago**:

| Estado | Significado | Sale hacia |
| --- | --- | --- |
| `pending` | QR emitido, esperando al cliente | `paid`, `rejected`, `expired`, `review` (comprobante) |
| `expired` | QR vencido | `paid`, `review` (cobro tardío) |
| `review` | falta decisión de una persona | `paid` (verificación), `rejected` (rechazo) |
| `paid` | dinero confirmado | terminal |
| `rejected` | banco o revisor lo rechazó | terminal (se puede emitir otro QR) |

`IsOpen()` = `pending` o `review`: el pago que aún espera resolución.

**Pedido**: `pending` → `paid` (un pago se confirma) o `cancelled` (manual o por
abandono). Ambos finales.

## Trabajo programado

`commands/schedule.go`: `payments-sweep` (`actions.Sweep`) cada minuto, sin
solaparse hasta 5 minutos. Reconcilia pagos pendientes/vencidos y cancela pedidos
abandonados. Y `products:prune-drafts` a diario, que borra los borradores que nadie
terminó (por defecto, sin tocar desde hace 72 h) junto con sus fotos.

Operativa: el planificador no corre dentro de `serve`. En producción, una entrada de
cron ejecuta `./app schedule:run` cada minuto; en desarrollo, `laravel schedule:work`.
(`npm run dev` levanta servidor, worker de colas y Vite, **no** el planificador.)

## Archivos

| Contenido | Disco | Ruta | Acceso |
| --- | --- | --- | --- |
| Imágenes de productos | `public` | `products/` | público, servidas en `/storage/<path>` |
| Comprobantes | `local` (privado) | `vouchers/` | solo handlers con token del pedido o sesión de admin |

Subida en rutas del panel limitada a 25 MB. Imágenes de producto: hasta 6, ≤ 4 MB,
JPG/PNG/GIF/WebP. Desde el celular cada foto se encoge en el navegador (1600 px,
WebP q0.8) antes de viajar, así que llegan en cientos de kB. En producción conviene mover los archivos a almacenamiento de
objetos (S3 compatible o Laravel Cloud) para que sobrevivan a los despliegues.

## Configuración (`.env`)

| Variable | Uso | Por defecto |
| --- | --- | --- |
| `APP_NAME` | nombre de la tienda | `Hilo` |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | — |
| `QR_PROVIDER` | adquirente QR; hoy solo `sandbox` | `sandbox` |
| `QR_EXPIRES_MINUTES` | vida del QR | `15` |
| `QR_WEBHOOK_SECRET` | si se define, el webhook exige `X-QR-Webhook-Secret` | vacío |
| `ORDER_ABANDON_HOURS` | horas antes de cancelar un pedido sin pagar | `24` |
| `SESSION_LIFETIME` | minutos de inactividad antes de cerrar sesión (5 días) | `7200` |
| `AI_KEY` | clave del modelo de visión; vacío desactiva la sugerencia | vacío |
| `AI_BASE_URL` | API compatible con OpenAI | `https://api.z.ai/api/paas/v4` |
| `AI_MODEL` | modelo con visión | `glm-5.4` |
| `AI_REASONING_EFFORT` | cuánto razona antes de responder: `low`, `high` o `max` (`low` no gasta tokens de razonamiento) | `low` |
| `AI_TIMEOUT_SECONDS` | espera máxima por sugerencia | `25` |

Seeders: `admin` crea `admin@hilo.test` (contraseña `password`); `catalog` crea dos
categorías y seis productos con tallas S–XL; `presets` carga los chips de nombres.

## Contrato HTTP

**API pública** (sin sesión; `/api` prefijo; CORS por defecto permite cualquier
origen solo bajo `/api`):

| Método y ruta | Autenticación | Respuesta |
| --- | --- | --- |
| `GET /api/version` | — | versión del framework |
| `GET /api/catalog` | — | categorías + productos activos |
| `GET /api/catalog/{slug}` | — | ficha del producto |
| `POST /api/orders` | — | `201 {order, token}` |
| `GET /api/orders/{order}` | token | pedido (tras reconciliar) |
| `POST /api/orders/{order}/qr` | token | `201` pago nuevo / `200` vigente / `409` / `503` |
| `POST /api/orders/{order}/voucher` | token | `201` pago en revisión |
| `GET /api/orders/{order}/voucher` | token | archivo del comprobante |

**Webhook** (Bare, sin prefijo): `POST /webhooks/qr` con `{reference}` (y el secreto
si está definido) → reconcilia y responde `{status}`. El webhook solo **nombra** el
cobro; la app pregunta al adquirente antes de cambiar algo.

**Backoffice** (sesión de administrador):

| Método y ruta | Handler |
| --- | --- |
| `GET/POST /login` | `sessions` |
| `POST /logout` | `sessions` |
| `GET /` | `dashboard` (métricas y revisión pendiente) |
| `GET /products` · `GET /products/create` · `POST /products` · `GET /products/{product}/edit` · `POST/PUT /products/{product}` · `DELETE /products/{product}` | `products` (resource) |
| `GET /products/capture` · `POST /products/drafts` · `PATCH /products/drafts/{product}` · `DELETE /products/drafts/{product}` | `productdrafts` (carga desde el celular; responden JSON) |
| `POST /products/{product}/images` · `PATCH /products/{product}/images/{image}` · `DELETE /products/{product}/images/{image}` | `productimages` (una foto por petición) |
| `POST /products/{product}/suggestion` · `POST /products/{product}/publication` | `productsuggestions`, `productpublications` |
| `GET /categories` · `POST /categories` · `POST/PUT /categories/{category}` · `DELETE /categories/{category}` | `categories` (resource parcial) |
| `GET /orders` · `GET /orders/{order}` · `POST /orders/{order}/cancel` | `orders`, `ordercancellations` |
| `GET /payments` · `GET /payments/{payment}` · `GET /payments/{payment}/voucher` · `POST /payments/{payment}/verification` · `POST /payments/{payment}/rejection` | `payments`, `paymentverifications`, `paymentrejections` |
| `POST /payments/{payment}/sandbox` (solo `local`) | `sandboxpayments` |

## Convenciones a mantener

- **Todo lo ejecutable se registra**: `bootstrap.Options` es la única lista de lo que
  Laravel corre (migraciones, seeders, comandos, schedule, listeners, jobs,
  servicios). Un handler no necesita registro; un job o listener olvidado, sí.
- Dinero con `numeric.Decimal` (parsear de texto, redondear a 2); tiempo con
  `date.Now(ctx)`.
- Handlers livianos y por recurso; lógica de negocio en `actions/`; sub-recursos para
  verbos no CRUD; mensajes de validación en español vía `rules/`.
- `services.New` se construye una vez y se comparte entre goroutines: los servicios no
  guardan estado por petición.
- Migraciones forward-only (nunca editar una aplicada).
- Tests vía `tests.New(t)` (SQLite en memoria, `RefreshDatabase`, fakes de
  subsistemas); probar comportamientos HTTP, jobs y schedule directamente.

## Estado de la implementación

Implementado: backoffice Inertia completo, vitrina Astro en `vitrina/`, pagos QR con
`acquirer.Sandbox` y carga de inventario desde el celular (etapa 2).

⏳ Falta:

- **Adquirente QR real**: solo `acquirer.Sandbox`; con `QR_PROVIDER` distinto de
  `sandbox` no hay adquirente (503).
- **Modelo de visión real**: el cliente de Z.ai está escrito y probado contra un
  `httpclienttest` fake; falta confirmar el nombre exacto del modelo con visión de la
  suscripción y probar con una foto real.
- **Retomar un borrador**: la pantalla de carga siempre empieza uno nuevo; los
  borradores se ven en la lista de productos pero solo se pueden eliminar.
- **Cola sin conexión**: no hay service worker; si falla una foto se reintenta a
  mano desde la misma pantalla.
- `routes/channels.go` sigue siendo el ejemplo del scaffold (sin uso).

## Decisiones y puntos abiertos

**Decidido por el usuario**: diseño híbrido (backoffice Inertia + vitrina aparte);
SQLite; pago QR en sandbox + respaldo manual con comprobante.

**Decidido en la implementación**: clientes sin cuentas (token secreto por pedido);
sin carrito en servidor (checkout directo); el adquirente es la única prueba de pago
(los webhooks solo nombran el cobro); verificación por sondeo + webhook + barrido;
moneda fija `BOB`.

**Abiertos**:

- Proveedor QR real (se asumió **QR Simple de Bolivia**; sin confirmar) y el formato
  real de su webhook: habrá que adaptarlo a `POST /webhooks/qr` con `{reference}`.
- Ubicación y forma de servir la vitrina Astro (estática con API pública, o SSR) y el
  origen que debe permitirse en CORS (hoy `/api` acepta cualquier origen).
- El checkout público no tiene límite de frecuencia: cualquiera puede reservar stock
  hasta que el barrido cancele a las 24 h. Evaluar `rate.Check` como en el login.
- Catálogo y listas del panel sin paginar (pedidos y pagos limitados a 200).
- `QR_WEBHOOK_SECRET` vacío por defecto: definirlo antes de exponer el webhook.
- Archivos en discos locales: mover a objeto al desplegar.
