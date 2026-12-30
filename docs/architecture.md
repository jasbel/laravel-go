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
| `bootstrap/app.go` | Ensamblaje: rutas, middleware, `sqlite.Driver`, migraciones, seeders, comandos, schedule, listeners, jobs y `services.New`. Laravel solo ejecuta lo que aquí se registra. `share` comparte `name`, `status`, `auth.user` y `assets` (la base de las URLs de las fotos) con toda página Inertia. `r2` reemplaza los discos `public`, `local` y `backups` por buckets de R2 cuando hay `R2_ENDPOINT`. |
| `routes/` | Definición de rutas por grupo; sin lógica. |
| `handlers/<recurso>/` | Una función por acción (`Index`, `Store`…). Validan con `r.Validate`, cargan el modelo de la ruta con `model.FromRoute`, delegan a `actions` y responden (`inertia.Render` para el panel, `web.JSON` para la API). Los verbos que no son CRUD van en sub-recursos (`ordercancellations`, `orderpayments`, `paymentverifications`, `paymentrejections`, `sandboxpayments`, `productdrafts`, `productimages`, `productsuggestions`, `productpublications`). `debts` es el registro de deudas y `settings` los ajustes de cobranza. |
| `actions/` | Lógica de dominio reutilizable, en funciones: `PlaceOrder`, `CancelOrder`, `MarkDelivered` (pedidos); `CreateQR`, `Sync`, `Reconcile`, `AttachVoucher`, `RecordPayment`, `VerifyPayment`, `RejectPayment`, `OpenPayment`, `Sweep` (pagos); `Debts`, `OrdersWithDebt`, `RecordDebt` (cobranza); `PublishProduct`, `PruneDrafts` (inventario); `Register`, `StartSession`, `EndSession`, `EndSessions`, `VerifyEmail`, `PruneTokens` (cuentas). Transacciones con `db.Transaction`. |
| `models/` | Structs mapeados a tablas (`model:"has_many"`, `belongs_to`, `count`) + reglas de dominio: estados, token secreto del pedido, slugs auto-generados, `ManageStore()` (habilidad de administrador). |
| `storefront/` | Formas JSON de la API pública (`ProductCard`, `Product`, `Order`, `Payment`…). Oculta lo interno (p. ej. el hash del token) y decide qué ve la vitrina. |
| `acquirer/` | Abstracción del proveedor de cobros QR: interfaz `Provider{Create, Status, Cancel, PaidOn}` (y `Statement{Movements}` para el extracto, que solo ofrece el banco), error `ErrNotFound`, `Baneco` (API «QR Simple» del Banco Económico) y `Sandbox` en memoria. Otro adquirente se agrega implementando la interfaz. |
| `vision/` | Abstracción del modelo que lee las fotos: interfaz `Provider{Describe}` e implementación `ZAI` (API de chat compatible con OpenAI). Sin `AI_KEY` no se construye y la pantalla de carga oculta el botón de sugerencia. |
| `orderaccess/` | Middleware `Token`: para operar sobre un pedido hay que traer su token secreto (`X-Order-Token` o `?token=`), comparado en tiempo constante contra el hash guardado, o ser el cliente cuya cuenta lo hizo. |
| `customerauth/` | La sesión del cliente en la API: `Keep`/`Forget` ponen y quitan la cookie `HttpOnly`, y `Token(r)`/`User(r)` la resuelven contra `access_tokens` (hash SHA-256). `User` sirve de guard para `auth.Via` y de consulta directa donde la cuenta es opcional; refresca `last_used_at` como mucho una vez por hora. |
| `backoffice/` | Middleware `Admin`: `auth.Authorize(r, models.ManageStore())`; solo administradores. |
| `services/` | Cableado: `QR acquirer.Provider`, `Sandbox`, `QRExpiresIn`, `AbandonAfter`, `WebhookSecret`, `Vision`, `AssetBase` (con el ayudante `services.Asset`), construidos desde `.env` en `New` (una vez, compartidos por toda la app → deben ser goroutine-safe). |
| `rules/` | Reglas de validación con mensajes en español (`Required`, `Email`, `Image`, `Slug`, `Phone`, `CI`, `Password`, `Confirmed`, `Taken`…). |
| `commands/` | `products:prune-drafts` (borra borradores abandonados), `db:backup` (copia la base al disco `backups` con `VACUUM INTO` sobre una conexión propia, porque SQLite no vacía dentro de una transacción, y conserva los `--keep` más nuevos) y el schedule: `payments-sweep` cada minuto con `WithoutOverlappingFor(5 * time.Minute)`, `products:prune-drafts` y `accounts:prune-tokens` a diario, y `db:backup` a las 02:00. |
| `database/` | Migraciones forward-only, seeders (`admin`, `catalog` y `presets`), factories para tests. |
| `mails/` | Los correos de la tienda: los de un pedido y su pago, y los de la cuenta (`VerifyEmail`, `ResetPassword`). Se encolan con `mail.Queue`, así que **sin el worker no sale ninguno**. |
| `jobs/`, `listeners/`, `events/` | Vacíos: no hay jobs ni listeners propios; la verificación del pago es síncrona y el barrido la cubre. La cola sí se usa, para los correos. |

## Datos

| Tabla | Columnas clave |
| --- | --- |
| `users` | la del scaffold + `is_admin` + los datos del cliente: `last_name`, `phone`, `city`, `ci` (único, nullable) — nullables porque el staff no los tiene |
| `access_tokens` | `user_id` (cascade), `name` (el navegador), `token_hash` (único), `last_used_at`, `expires_at` — la sesión de un navegador en la vitrina, 90 días; el token vive en una cookie `HttpOnly` y de él solo se guarda el hash |
| `categories` | `name`, `slug` (único) |
| `products` | `category_id` (FK, restrict), `name`, `slug` (único), `description`, `price` `decimal(10,2)`, `is_active`, `status` `draft/published` (por defecto `published`) |
| `product_variants` | `product_id` (FK, cascade), `size`, `stock` (único `product_id`+`size`) |
| `product_images` | `product_id` (FK, cascade), `path`, `position` |
| `product_presets` | `category_id` (FK nullable, cascade), `kind` (`base/tela/manga/corte/color`), `value`, `position` — las palabras que la pantalla de carga ofrece como chips |
| `product_suggestions` | `product_id` (cascade), `image_path`, `name`, `description`, `color`, `category_id` (nullable), `created_at` — lo que el modelo de visión leyó en la portada; evita pagar dos veces por la misma foto |
| `orders` | `status` enum `pending/paid/cancelled`, `kind` `store/carryover` (una venta, o una deuda de antes del sistema cargada a mano), `user_id` (FK nullable, null on delete: el pedido de invitado no tiene cuenta), `customer_name/email/phone`, `customer_ci`, `customer_city`, `total` `decimal(10,2)`, `paid_amount` `decimal(10,2)` (la suma de los abonos confirmados), `currency` (3), `token_hash`, `paid_at`, `cancelled_at`, `delivered_at` — los datos del comprador son una fotografía del momento de comprar |
| `settings` | `key` (único), `value` — los ajustes que la tienda cambia desde `/settings`; hoy solo `min_deposit_percent` |
| `order_items` | `order_id` (cascade), `product_id`/`variant_id` (nullable, null on delete: el ítem sobrevive al producto), `product_name`, `size`, `unit_price`, `quantity`, `subtotal` — **precios congelados al comprar** |
| `payments` | `order_id` (cascade), `amount` (el abono, no el total), `status` enum `pending/review/paid/rejected/expired`, `kind` `qr/voucher/manual`, `qr_reference`, `qr_payload`, `expires_at`, `voucher_path`, `voucher_note`, `review_reason`, `rejection_reason`, `reviewed_by_id` (FK users), `reviewed_at`, `paid_at` |

Notas:

- Slugs auto-generados desde el nombre (quita acentos, añade `-2`, `-3`… si está tomado).
- Código de pedido legible: `PED-000001` (derivado del ID, no se guarda).
- En SQLite una columna `decimal` guarda las fracciones como float (~15 dígitos). Con
  `decimal(10,2)` se está dentro de la precisión segura; no ampliar la escala sin
  considerar columna de texto.
- Un pedido puede tener varios `payments` (QR re-expedido, comprobante tras rechazo, y
  sobre todo **abonos**: los clientes pagan por partes).
- **El saldo se deriva, no se guarda**: `balance = total - paid_amount`. No hay estado
  `partial`; un pedido con abonos sigue `pending` y pasa a `paid` cuando los abonos
  cubren el total. Lo que un cliente debe es la suma de los saldos de sus pedidos no
  cancelados, agrupados por `customer_phone`.

## Acceso e identidad

Dos mecanismos independientes:

1. **Backoffice** — sesión de navegador (`auth.Session[models.User]`), login en
   `/login` con límite de 5 intentos/minuto por correo+IP. La sesión dura
   `SESSION_LIFETIME` (5 días) de inactividad y se renueva en cada petición, que es
   el «refresh» que necesitan los celulares que cargan inventario; **no** se usa la
   cookie «remember me» (dura 400 días). Todo el panel exige `auth.Authenticate` +
   `backoffice.Admin` (`users.is_admin`).
2. **Cliente de la tienda** — **la cuenta es opcional**. Al hacer checkout el pedido
   recibe un token secreto aleatorio (`models.NewToken()`); se guarda solo su hash
   SHA-256 y el token se devuelve **una única vez** en la respuesta. Quien tiene el
   token ve y paga el pedido (`orderaccess.Token`). Los carritos viven en el cliente:
   no hay carrito en el servidor.
3. **Cuenta del cliente** — filas de `users` con `is_admin` en falso, con los datos
   que la tienda necesita del comprador (apellidos, teléfono, ciudad y CI). El grupo
   `api` no tiene sesión del framework, así que cada navegador lleva un token de
   `access_tokens` (de nuevo, solo el hash SHA-256) en una **cookie `HttpOnly`**
   (`customerauth.CookieName`, 90 días, `SameSite=Lax`), que `customerauth.User`
   resuelve. Ese guard protege `/api/account*` vía `auth.Via`, y los handlers donde
   la cuenta es opcional (el checkout) lo llaman directamente y aceptan `nil`. Un
   cliente autenticado abre su propio pedido sin arrastrar el token secreto, porque
   `orderaccess.Token` también acepta al dueño.

   - La cookie no la escribe ni la lee JavaScript: un XSS en la vitrina no tiene de
     dónde copiar la sesión. La vitrina solo guarda, en `localStorage`, una copia
     **sin credencial** de la cuenta (`hilo.account`), para dibujar el nombre del
     cliente sin esperar una petición; la API es la autoridad y un 401 la borra.
   - Vitrina y API corren en hosts distintos (Cloudflare y AWS) pero **subdominios
     del mismo dominio**, así que para el navegador son el mismo sitio y la cookie
     viaja. Eso exige `CORS_ALLOWED_ORIGINS` con el origen de la vitrina, y entonces
     `HandleCORS` va con `AllowCredentials`. Con dominios sin relación sería una
     cookie de terceros, que los navegadores bloquean.
   - El nombre de la cookie **no puede ser `<APP_NAME>_session`**, que es como el
     framework llama a la suya: con `APP_NAME=Hilo`, `hilo_session` hacía que una
     visita al backoffice pisara la sesión del comprador y al revés.
   - Como la API acepta cuerpos de formulario, un sitio ajeno podría hacer que el
     navegador mande la cookie en un POST. `SameSite=Lax` ya lo impide; además
     `customerauth` descarta la cookie cuando el propio navegador declara la
     petición `cross-site` en `Sec-Fetch-Site` y el método cambia algo.
   - `auth.Attempt`/`Login` exigen sesión, así que el ingreso usa `auth.Validate` y
     emite un token en vez de abrir una sesión.
   - La **verificación del correo** está escrita a mano con `urls.TemporarySignedRoute`
     + `urls.Verify` (`auth.VerifyEmail` exige un usuario ya autenticado, y un clic
     desde el correo no lleva el bearer). Solo al verificarse, la cuenta **reclama**
     los pedidos de invitado hechos con esa dirección: si no, cualquiera se quedaría
     con los pedidos de otro registrándose con su correo.
   - El **reseteo de contraseña** sí usa el framework (`auth.SendResetLinkWith` y
     `auth.ResetPassword`), y después `actions.EndSessions` borra los `access_tokens`
     del cliente, porque `auth.ResetPassword` no los conoce.
   - Los enlaces de ambos correos caen en dos rutas web puente que solo redirigen a la
     vitrina: `password.reset` (`/recuperar/{token}`, el nombre que
     `SendResetLinkWith` necesita para construir el enlace) y `verification.customer`
     (`/cuenta/verificar/{user}/{hash}`).

## Flujos principales

### 1. Catálogo (vitrina, sin autenticación)

- `GET /api/catalog?category=<slug>&q=<texto>`: categorías (con conteo de productos
  activos) y productos activos con categoría, imágenes y variantes; filtro por
  categoría y búsqueda por nombre; más recientes primero. **Sin paginación.**
- `GET /api/catalog/{product:slug}`: ficha con descripción, imágenes y variantes
  (talla y stock).

Las URLs de imágenes salen de `services.Asset`, que las arma sobre `AssetBase`:
`/storage/<path>` mientras el disco público es una carpeta del servidor —y entonces
la vitrina debe prefijar el origen de la API—, o el dominio de R2 (`R2_PUBLIC_URL`),
que ya es absoluto.

### 2. Checkout (sin carrito en servidor)

`POST /api/orders` con `{customer: {name, email, phone}, items: [{variant_id, quantity}]}` (1–50 ítems, cantidad 1–99) → `actions.PlaceOrder`:

- dentro de una transacción, reserva el stock con un update condicional
  (`where stock >= ?` → `stock - ?`), fusionando líneas de la misma talla;
- si algo no se puede servir, responde con error de validación por campo;
- registra el pedido `pending` con moneda `BOB` y los precios del momento;
- responde `201` con el pedido y su **token**.

### 3. Página del pedido (sondeo)

`GET /api/orders/{order}` (con token) → `actions.Sync`: reconcilia los pagos
pendientes con el adquirente, recarga y devuelve el pedido con su cuenta (`total`,
`paid`, `balance`, `min_payment`), el histórico de abonos y `can_request_qr` /
`can_upload_voucher` (los dos miran el saldo, no el estado). La página de pago
sondea mientras hay un pago esperando al banco o a una revisión.

### 4. Pago con QR

`POST /api/orders/{order}/qr` con `{amount}` opcional (vacío = todo el saldo) →
`actions.CreateQR`:

- pedido sin saldo o cancelado → `409`; pago abierto en revisión → `409`; pago
  pendiente vigente → lo devuelve (`200`), con el monto por el que se creó;
- el abono tiene que caber en el saldo, y el primero de un pedido de la tienda tiene
  que cubrir el anticipo mínimo (`settings.min_deposit_percent`) → si no, `422` en
  el campo `amount`;
- si no, pide el QR al adquirente **por el monto del abono** y crea un `payments`
  `pending` (`kind=qr`) con referencia, *payload* y vencimiento
  (`QR_EXPIRES_MINUTES`, 15 por defecto) → `201`;
- sin adquirente configurado (`QR_PROVIDER` fuera de `sandbox` y `baneco`) → `503`.

### 5. Verificación automática (la única prueba de pago es el adquirente)

`actions.Reconcile` pregunta al adquirente por la referencia y mueve el pago:

- **pagado por el monto del cobro** y pedido con saldo → `actions.applyPayment`:
  pago `paid` y el abono se suma a `orders.paid_amount`; el pedido pasa a `paid`
  solo si los abonos cubren el total (todo en una transacción);
- **pagado por otro monto** o pedido ya resuelto → `review` con el motivo;
- **rechazado** → `rejected` (salvo que ya estuviera `expired`);
- **pendiente** y vencido → `expired`.

La dispara: el sondeo de la página, `CreateQR`, la subida de comprobantes, la ficha
de pago del backoffice, el webhook y el barrido. Un `ErrNotFound` del adquirente se
interpreta como pendiente.

### 6. Respaldo manual (comprobante)

`POST /api/orders/{order}/voucher` (con token): imagen obligatoria ≤ 5 MB, nota
opcional ≤ 200 y `amount` opcional (vacío = todo el saldo) → `actions.AttachVoucher`
guarda el archivo en el disco privado (`vouchers/`) y deja el pago en `review`
(`kind=voucher`), con el monto que el cliente dice haber abonado. Un QR pendiente se
convierte en ese comprobante. `GET /api/orders/{order}/voucher` devuelve el último
comprobante, también con token.

### 7. Revisión en el backoffice

- `POST /payments/{payment}/verification` con `amount` opcional → `VerifyPayment`:
  confirma el abono (queda registrado quién verificó) y lo suma a la cuenta del
  pedido. El monto corrige lo que el cliente declaró cuando el comprobante muestra
  otro; nunca puede pasar del saldo.
- `POST /payments/{payment}/rejection` (motivo ≤ 500) → `RejectPayment`: rechaza; el
  cliente puede volver a pedir un QR.
- `POST /orders/{order}/payments` → `RecordPayment`: el abono que la tienda cobró en
  mano (`kind=manual`). No pasa por revisión: lo anota quien recibió la plata.

### 8. Cancelación y abandono

- Manual: `POST /orders/{order}/cancel` → `actions.CancelOrder`: solo pedidos
  `pending`; vence sus pagos pendientes, **devuelve el stock** y marca `cancelled`.
  Los abonos quedan como histórico y el saldo deja de contar como deuda.
- Automática: el barrido cancela los `pending` más viejos que
  `ORDER_ABANDON_HOURS` (24 h por defecto), excepto los que tienen un pago en
  revisión, los que ya tienen un abono encima (son deuda que la tienda va a cobrar)
  y las deudas cargadas a mano (`kind=carryover`, que no reservan stock).

### 9. Cobranza: pagos por partes y deudas

Los clientes de la tienda pagan por partes, así que un pedido entregado puede seguir
debiendo:

- `MarkDelivered` solo exige que el pedido no esté cancelado: se entrega con saldo y
  la deuda sigue viva después. La lista del viaje (`/orders?delivery=pending`) es lo
  que tiene algo abonado y falta llevar.
- `/debts` (`actions.Debts`) es el registro de lo que cada cliente debe, agrupado por
  `customer_phone`: pedidos con saldo, total, abonado, saldo y último abono, del que
  más debe al que menos. Enlaza a `/orders?balance=with&phone=…` y al chat de cobro.
- `POST /debts` (`actions.RecordDebt`) carga una deuda de antes del sistema: un pedido
  `kind=carryover`, sin ítems, con `delivered_at` puesto y su token, para que el
  cliente también la pueda abonar desde la vitrina. Si hay una cuenta con ese
  teléfono, la deuda queda a su nombre.
- `/settings` guarda el anticipo mínimo (`min_deposit_percent`): el porcentaje del
  total que tiene que cubrir el **primer** abono de un pedido de la tienda. Los
  siguientes son libres, y las deudas cargadas a mano no piden anticipo.
- La vitrina muestra la cuenta del pedido y el histórico de abonos, y el cliente
  elige cuánto abonar antes de pedir el QR o mandar su comprobante. «Mis pedidos»
  abre con lo que debe en total.

### 10. Simulador (solo desarrollo)

`POST /payments/{payment}/sandbox` (registrada solo con `APP_ENV=local`) con
`outcome` `paid` / `underpaid` (10 Bs menos) / `rejected`: hace que el banco
sandbox actúe y luego reconcilia. Los cobros del sandbox viven en memoria: se pierden
al reiniciar (y `Reconcile` los tratará como pendientes).

### 11. Carga de inventario desde el celular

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

### Marcas con tienda propia (`shops`)

Una marca (Nasdix, Ferox) tiene su dominio (`nasdix.asbel.dev`) donde solo se ven
sus productos. La tienda general (`tienda.asbel.dev`) muestra todo: lo suyo y lo
de cada marca. El producto es uno solo (`products.shop_id`), así que el stock se
descuenta venda quien venda. Sin `shop_id`, el producto es de la tienda general.

- Las crea el administrador general en `/shops`; el producto elige su marca en su
  formulario y en la captura desde el celular. Las categorías se comparten.
- **Una sola vitrina sirve a todas las marcas.** `vitrina/src/middleware.ts` pregunta
  `GET /api/shop?shop=<dominio>` y guarda la marca en `Astro.locals.shop` (cache de
  60 s por dominio). Un dominio sin marca, o una marca apagada, es la tienda general.
  En desarrollo, `PUBLIC_SHOP_DOMAIN` fija el dominio.
- El catálogo (`/api/catalog`, `/api/catalog/{slug}`) acepta `shop`; con marca solo
  lista y abre lo suyo, y solo las categorías con productos suyos. El checkout manda
  `shop`, rechaza lo ajeno y guarda `orders.shop_id`.
- La tienda de una marca no tiene juguetes, Bazar, perfumes ni salón: esas rutas
  redirigen a `/`. Se viste con su nombre, frase, logo y dos colores (acento y
  oscuro, que reemplazan `--color-thread` y `--color-denim`).
- Las cuentas de clientes, las formas de pago y las entregas son las mismas en
  todas las tiendas. El carrito vive en el navegador, así que es uno por dominio.
- Alta de una marca nueva: crearla en `/shops` y agregar su dominio como *custom
  domain* del Worker de la vitrina en Cloudflare. No hace falta volver a construir
  nada si `CORS_ALLOWED_ORIGINS` ya incluye `https://*.asbel.dev`.

### Cajas por negocio (módulo)

La caja es un módulo que el administrador general (`admin_scope=all`) prende o
apaga en `/cashregisters`. Hay una fila de `cash_registers` por sección (la crea
la migración; solo la del salón nace prendida) y las que el administrador crea a
mano para negocios que solo llevan caja (`section` nulo).

- Una caja apagada responde 404 (`backoffice.Till`) y desaparece del menú: el
  prop compartido `cash` lista solo las cajas prendidas que el usuario puede abrir.
- La caja de una sección la abre quien administra esa sección; la de un negocio
  creado a mano, solo el administrador general.
- El salón conserva su balance propio (`/salon/balance`, con ventas y comisiones),
  ahora protegido por su caja. Las demás usan `/cash/{register}`.
- `actions.CashRegisterReport` suma los abonos `paid` por `paid_at` (día de
  Bolivia) y los movimientos anotados a mano (`cash_movements`). Es efectivo
  solo el abono `manual` sin `payment_method_id`; lo demás va al banco.
- Un pedido de la tienda puede mezclar ropa, juguetes y Bazar USA: cada abono se
  reparte entre las cajas según el subtotal de cada sección en el pedido. Las
  deudas sin ítems van a la ropa; los pedidos de perfumes, solo a perfumería.
- `cash_closures` congela el arqueo por caja y día (único por par). Con el día
  cerrado, sus movimientos no se borran; una caja con historia no se borra, se apaga.

## Estados

**Pago**:

| Estado | Significado | Sale hacia |
| --- | --- | --- |
| `pending` | QR emitido, esperando al cliente | `paid`, `rejected`, `expired`, `review` (comprobante) |
| `expired` | QR vencido | `paid`, `review` (cobro tardío) |
| `review` | falta decisión de una persona | `paid` (verificación), `rejected` (rechazo) |
| `paid` | dinero confirmado | terminal |
| `rejected` | banco o revisor lo rechazó | `review` si la conciliación encuentra que el banco sí lo cobró (una sola vez); si no, terminal (se puede emitir otro QR) |

`IsOpen()` = `pending` o `review`: el pago que aún espera resolución.

Confirmar o rechazar a mano un pago `pending` anula antes su QR en el banco; si el
banco no lo anula (puede que ya esté cobrado), la decisión se rechaza con 409.

**Pedido**: `pending` → `paid` (un pago se confirma) o `cancelled` (manual o por
abandono). Ambos finales.

## Trabajo programado

`commands/schedule.go`: `payments-sweep` (`actions.Sweep`) cada minuto, sin
solaparse hasta 5 minutos. Reconcilia los pagos pendientes y los vencidos hace
menos de 72 h, y cancela pedidos abandonados. `bank-reconciliation`
(`actions.ReconcileBank`) cada hora: cruza la lista de QR pagados de ayer y hoy
con los pagos de la tienda. Y a diario: `products:prune-drafts`, que borra los borradores que nadie
terminó (por defecto, sin tocar desde hace 72 h) junto con sus fotos, y
`accounts:prune-tokens`, que saca de `access_tokens` las sesiones vencidas (que ya no
autenticaban a nadie) para que la tabla no crezca sin fin.

Operativa: el planificador no corre dentro de `serve`. En producción, una entrada de
cron ejecuta `./app schedule:run` cada minuto; en desarrollo, `laravel schedule:work`.
(`npm run dev` levanta servidor, worker de colas y Vite, **no** el planificador.)

## Archivos

| Contenido | Disco | Ruta | Acceso |
| --- | --- | --- | --- |
| Imágenes de productos | `public` | `products/` | público, servidas en `/storage/<path>` |
| Comprobantes | `local` (privado) | `vouchers/` | solo handlers con token del pedido o sesión de admin |
| Respaldos de la base | `backups` | raíz | nadie de fuera; sin montura HTTP |

Subida en rutas del panel limitada a 25 MB. Imágenes de producto: hasta 6, ≤ 4 MB,
JPG/PNG/GIF/WebP. Desde el celular cada foto se encoge en el navegador (1600 px,
WebP q0.8) antes de viajar, así que llegan en cientos de kB; el formulario clásico
del panel sube el archivo tal como lo eligió el navegador.

En producción los tres discos son buckets de **Cloudflare R2**, porque el servidor
estrena disco en cada despliegue y un respaldo guardado junto a la base de datos no
salva de un disco roto. `bootstrap.r2` los reemplaza por nombre cuando hay
`R2_ENDPOINT`, así que el código de la aplicación no cambia y el desarrollo y las
pruebas siguen en `storage/app`. R2 no cobra egreso, que es el costo que importa
cuando la vitrina sirve el catálogo entero en fotos.

## Configuración (`.env`)

| Variable | Uso | Por defecto |
| --- | --- | --- |
| `APP_NAME` | nombre de la tienda | `Hilo` |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | — |
| `QR_PROVIDER` | adquirente QR: `sandbox` o `baneco` | `sandbox` |
| `QR_EXPIRES_MINUTES` | vida del QR | `15` |
| `QR_WEBHOOK_SECRET` | si se define, el webhook lo exige en `X-QR-Webhook-Secret` o en la URL | vacío |
| `QR_BANECO_*` | credenciales del Banco Económico: `BASE_URL`, `USERNAME`, `PASSWORD`, `ACCOUNT`, `AES_KEY` (32 caracteres), `BRANCH`, `TOKEN_MINUTES` | vacío |
| `ORDER_ABANDON_HOURS` | horas antes de cancelar un pedido sin pagar | `24` |
| `SESSION_LIFETIME` | minutos de inactividad antes de cerrar sesión (5 días) | `7200` |
| `AI_KEY` | clave del modelo de visión; vacío desactiva la sugerencia | vacío |
| `AI_BASE_URL` | API compatible con OpenAI | `https://api.z.ai/api/paas/v4` |
| `AI_MODEL` | modelo con visión | `glm-5.4` |
| `AI_REASONING_EFFORT` | cuánto razona antes de responder: `low`, `high` o `max` (`low` no gasta tokens de razonamiento) | `low` |
| `AI_TIMEOUT_SECONDS` | espera máxima por sugerencia | `25` |
| `R2_ENDPOINT` | endpoint de la cuenta de R2; vacío deja los archivos en `storage/app` | vacío |
| `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY` | credenciales de R2 | vacío |
| `R2_PUBLIC_BUCKET`, `R2_PUBLIC_URL` | bucket de las fotos y el dominio que las sirve, que además es la base de sus URLs | vacío |
| `R2_PRIVATE_BUCKET` | bucket de los comprobantes | vacío |
| `R2_BACKUPS_BUCKET` | bucket de los respaldos de `db:backup` | vacío |

Seeders: `admin` crea `admin@hilo.test` (contraseña `password`); `catalog` crea dos
categorías y seis productos con tallas S–XL; `presets` carga los chips de nombres.

## Contrato HTTP

**API pública** (sin sesión; `/api` prefijo; CORS por defecto permite cualquier
origen solo bajo `/api`):

| Método y ruta | Autenticación | Respuesta |
| --- | --- | --- |
| `GET /api/version` | — | versión del framework |
| `GET /api/cities` | — | las ciudades a las que la tienda entrega, que es lo que valida el registro |
| `GET /api/catalog` | — | categorías + productos activos |
| `GET /api/catalog/{slug}` | — | ficha del producto |
| `POST /api/orders` | — | `201 {order, token}` |
| `GET /api/orders/{order}` | token | pedido (tras reconciliar) |
| `POST /api/orders/{order}/qr` | token | `{amount}` opcional (vacío = el saldo) → `201` abono nuevo / `200` vigente / `409` / `422` / `503` |
| `POST /api/orders/{order}/voucher` | token | `{amount}` opcional → `201` abono en revisión |
| `GET /api/orders/{order}/voucher` | token | archivo del comprobante |

Donde dice «token» también entra el cliente cuya cuenta hizo el pedido. `POST
/api/orders` acepta la compra con o sin cuenta: si la petición trae la cookie de
una sesión, el pedido queda a nombre de esa cuenta.

**Cuentas de clientes** (`/api/account`; la sesión va en la cookie `HttpOnly`, no
en una cabecera que la página pueda poner):

| Método y ruta | Autenticación | Respuesta |
| --- | --- | --- |
| `POST /api/account` | — | `201` la cuenta, y la cookie de la sesión; manda la verificación |
| `POST /api/account/session` | — | `200` la cuenta, y la cookie de la sesión |
| `POST /api/account/password/forgot` | — | `200 {message}`, igual exista o no la cuenta |
| `POST /api/account/password/reset` | — | `200` la cuenta, y una sesión nueva; cierra las otras |
| `GET /api/account` | cookie | la cuenta |
| `PATCH /api/account` | cookie | la cuenta, editada |
| `DELETE /api/account/session` | cookie | `204` y la cookie vencida (solo ese navegador) |
| `GET /api/account/orders` | cookie | `{orders, debt}` — los 50 más nuevos y lo que debe en total |
| `POST /api/account/verification` | cookie | `200 {message}` / `204` si ya está verificada |

**Webhook** (Bare, sin prefijo): `POST /webhooks/qr` o `POST /webhooks/qr/{secret}`
con `{reference}` (sandbox) o `{payment: {qrId}}` (Banco Económico) → reconcilia y
responde `{status, responseCode: 0, message: ""}`. El secreto va en la
cabecera `X-QR-Webhook-Secret` o en la URL, porque el Banco Económico publica en la
dirección que la tienda registró y no manda cabeceras nuestras. El webhook solo
**nombra** el cobro; la app pregunta al adquirente antes de cambiar algo.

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
| `GET /orders` (filtros `status`, `delivery`, `balance`, `phone`) · `GET /orders/{order}` · `POST /orders/{order}/cancel` · `POST /orders/{order}/payments` · `POST/DELETE /orders/{order}/delivery` | `orders`, `ordercancellations`, `orderpayments`, `orderdeliveries` |
| `GET /debts` · `POST /debts` | `debts` (el registro de deudas y la carga de las de antes) |
| `GET /settings` · `PATCH /settings` | `settings` (anticipo mínimo) |
| `GET /payments` · `GET /payments/{payment}` · `GET /payments/{payment}/voucher` · `POST /payments/{payment}/verification` · `POST /payments/{payment}/rejection` | `payments`, `paymentverifications`, `paymentrejections` |
| `POST /payments/{payment}/sandbox` (solo `local`) | `sandboxpayments` |

**Puentes a la vitrina** (web, sin sesión): `GET /recuperar/{token}` (nombrada
`password.reset`) y `GET /cuenta/verificar/{user}/{hash}` (`verification.customer`,
firmada y válida 48 horas) redirigen a `STOREFRONT_URL`.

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
`acquirer.Sandbox` y `acquirer.Baneco`, carga de inventario desde el celular
(etapa 2) y cuentas de clientes (registro, ingreso, perfil, verificación del correo,
recuperación de contraseña y «Mis pedidos» atado a la cuenta).

⏳ Falta:

- **Adquirente QR real en vivo**: `acquirer.Baneco` está escrito y probado contra un
  `httpclienttest` fake, con el contrato reconstruido de fuentes públicas; falta
  confirmar los nombres y tipos de los campos contra el manual oficial del Banco
  Económico, y probar en su ambiente de pruebas con credenciales reales.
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

**Decidido en la implementación**: la cuenta del cliente es opcional (el pedido
siempre lleva su token secreto, y la cuenta se suma encima); los clientes viven en
`users` con `is_admin` en falso, no en una tabla aparte; la sesión del cliente es una cookie
`HttpOnly` del host de la API, no un token en `localStorage`, y eso obliga a que
la vitrina y la API sean subdominios de un mismo dominio; el CI y la ciudad se guardan
nullables, sin facturación todavía; sin carrito en servidor (checkout directo); el
adquirente es la única prueba de pago
(los webhooks solo nombran el cobro); verificación por sondeo + webhook + barrido;
moneda fija `BOB`.

**Abiertos**:

- Proveedor QR real (se asumió **QR Simple de Bolivia**; sin confirmar) y el formato
  real de su webhook: habrá que adaptarlo a `POST /webhooks/qr` con `{reference}`.
- Ubicación y forma de servir la vitrina Astro (estática con API pública, o SSR) y el
  origen que debe permitirse en CORS (hoy `/api` acepta cualquier origen).
- **Facturación electrónica (SIAT)**: el CI y la ciudad ya viajan con el pedido, pero
  no hay `invoices` ni integración con Impuestos. Falta decidir si la factura se emite
  por pedido pagado y con qué datos (NIT y razón social, que hoy no se piden).
- Catálogo y listas del panel sin paginar (pedidos y pagos limitados a 200).
- `QR_WEBHOOK_SECRET` vacío por defecto: definirlo antes de exponer el webhook.
