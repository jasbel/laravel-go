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
- **Pago por QR**: un adquirente *sandbox* hace de banco. El pago se confirma solo con la respuesta del banco; si el cliente envía su comprobante, un administrador lo verifica a mano.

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
              acquirer/ (banco QR: Provider + Sandbox)
```

| Carpeta | Qué contiene |
| --- | --- |
| `bootstrap/`, `routes/` | Configuración de la app y rutas: `web.go` (backoffice), `api.go` (vitrina), `webhooks.go` (aviso del banco). |
| `handlers/` | Un paquete por recurso; los handlers solo leen la petición, llaman a una acción y responden. |
| `actions/` | Las operaciones del negocio: reservar stock, crear el QR, conciliar el pago, adjuntar comprobante, verificar, rechazar y el barrido programado. |
| `models/` | Modelos con sus relaciones y la política `ManageStore`. |
| `acquirer/` | La interfaz `Provider` que ofrece un banco o agregador QR, y `Sandbox`, su implementación de prueba. |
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
| Backoffice | http://localhost:8000 · `admin@hilo.test` / `password` |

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

Para conectar un banco real (BNB, Libélula, PagosNet…) implementa `acquirer.Provider` en un paquete nuevo y asígnalo en `services.New` con `QR_PROVIDER`.

## API de la vitrina

| Método y ruta | Para qué |
| --- | --- |
| `GET /api/catalog?category=camisas&q=oxford` | Categorías y productos publicados. |
| `GET /api/catalog/{slug}` | El producto con sus tallas y stock. |
| `POST /api/orders` | Crea el pedido: valida stock, reserva y devuelve el pedido con su `token` secreto. |
| `GET /api/orders/{id}` | Estado del pedido y de su pago (cabecera `X-Order-Token` o `?token=`). |
| `POST /api/orders/{id}/qr` | Genera (o devuelve) el QR del pedido. |
| `POST /api/orders/{id}/voucher` | Sube el comprobante del cliente. |
| `POST /webhooks/qr` | Aviso del banco; opcionalmente protegido con `QR_WEBHOOK_SECRET`. |

Los importes viajan como texto con dos decimales (`"149.00"`).

## Variables de entorno

| Variable | Por defecto | Para qué |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | La base. |
| `QR_PROVIDER` | `sandbox` | El adquirente QR. |
| `QR_EXPIRES_MINUTES` | `15` | Vigencia de cada QR. |
| `QR_WEBHOOK_SECRET` | vacío | Si se define, el banco debe enviarlo en `X-QR-Webhook-Secret`. |
| `ORDER_ABANDON_MINUTES` | `1440` | Cuánto espera un pedido sin pago antes de cancelarse. |
| `SESSION_LIFETIME` | `7200` | Minutos de inactividad antes de cerrar sesión: 5 días, renovados en cada visita. |
| `AI_KEY` | vacío | Clave del modelo de visión. Sin ella, la pantalla de carga no ofrece sugerencias. |
| `AI_BASE_URL` | `https://api.z.ai/api/paas/v4` | API compatible con OpenAI del modelo. |
| `AI_MODEL` | `glm-5.4` | El modelo con visión que lee las fotos. |
| `AI_REASONING_EFFORT` | `low` | Cuánto razona el modelo: `low`, `high` o `max`. GLM siempre razona, y `low` no gasta tokens en ello. |
| `API_BASE_URL` (en `vitrina/`) | `http://127.0.0.1:8000` | A dónde llama la vitrina desde el servidor. |
| `PUBLIC_API_BASE_URL` (en `vitrina/`) | vacío | A dónde llama el navegador; vacío significa el mismo origen. |

## Producción

```bash
npm run build && go build -o app . && ./app migrate --force
npm --prefix vitrina run build && node vitrina/dist/server/entry.mjs
```

La vitrina (puerto 4321 por defecto) y la API (8000) comparten dominio con un reverse proxy que envíe `/api/*` y `/storage/*` a la API y el resto a la vitrina. Programa además `./app schedule:run` cada minuto: expira los QR, vuelve a preguntar al banco por los cobros sin resolver y cancela los pedidos abandonados.

## Pruebas y calidad

```bash
go test ./...                     # tests de característica del backend
go vet ./... && gofmt -l .
npm run check                     # lint, formato y tipos del backoffice
npm --prefix vitrina run check    # tipos de la vitrina
```
