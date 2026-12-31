# Plan de Implementación — Módulo Salón de Belleza (`salon`)

> Documento de especificación técnica y handoff para implementar el módulo de **Salón de Belleza** dentro de este repositorio (`Laravel Go` + `Inertia React` + `Astro Vitrina`).

## 1. Contexto de negocio

El módulo digitaliza la operación completa de un salón de belleza en Bolivia (moneda `BOB`, Bs):

- **Equipo**: dueña/administradora + **estilistas que cobran un porcentaje de comisión por cada servicio realizado** (con posibilidad de liquidaciones periódicas y adelantos).
- **Canales de captación**: campañas pagas en **TikTok y Facebook**, consultas por **WhatsApp** y **clientas fijas** recurrentes.
- **Objetivos del MVP**:
  1. Digitalizar reservas online (link directo para bio/anuncios de TikTok y Facebook, sin pedir cuenta ni contraseña) con **horarios libres reales por estilista**, **seña/anticipo opcional por QR propio del salón** y **rastreo automático de campaña** (`utm_source` / `utm_campaign`).
  2. Agenda diaria/semanal ágil en móvil para citas online, citas por WhatsApp y *walk-ins*, con recordatorios en 1 toque por WhatsApp (`wa.me/591...`).
  3. Cobro en caja con **pagos mixtos** (seña QR + efectivo + QR/transferencia), **descuentos auditados con motivo** y **cálculo automático de comisiones por estilista**.
  4. Registro de **egresos diarios** (insumos, publicidad, alquiler, servicios, gastos chicos, liquidaciones a estilistas) diferenciando **caja en efectivo vs banco/QR**.
  5. **Balance contable y arqueo de caja diario** (y por rango de fechas): ventas brutas, descuentos, ingresos netos, egresos, comisiones devengadas, utilidad neta real y rendimiento por origen (TikTok / Facebook / Clientas fijas).
  6. Base automática de **clientas fijas** por celular normalizado (historial de visitas, *no-shows* y notas técnicas).

---

## 2. Principios de arquitectura y restricciones del proyecto

1. **Seguir las convenciones de `AGENTS.md` y del framework instalado (`go.laravel.com` v0.2.0)**:
   - Handlers livianos y orientados a recursos en `handlers/salon*/`.
   - Lógica de negocio cohesiva en `actions/salon_*.go`.
   - Montos en `numeric.Decimal` redondeados con `models.Bolivianos(...)`; teléfonos bolivianos normalizados con `models.NormalizePhone(...)` y enlaces con `models.WhatsAppLink(...)`.
   - Consultar los skills del proyecto (`writing-laravel-go-apps`, `database-and-models`, `validation-and-input`, `inertia-frontend`, `testing-laravel-go-apps`) antes de tocar cada capa.
2. **Aislamiento total de dominio**:
   - **No reutilizar `products` ni `orders`** de ropa/juguetes/perfumes para citas o caja. Crear tablas propias con prefijo `salon_`.
   - Aislamiento de acceso mediante `models.SectionSalon` / `models.AdminScopeSalon` + `backoffice.Scope{Section: models.SectionSalon}` (exactamente como `/perfumes`).
   - **Cuenta/QR del salón independiente**: el salón usa su propio QR estático y datos bancarios guardados en `SalonSettings` (no el QR/cuenta de Hilo ni el adquirente Baneco de Hilo).
   - **Vitrina pública con identidad propia**: crear `vitrina/src/layouts/Salon.astro` sin el menú de camisas/juguetes/perfumes, listo para publicarse en `/salon` o detrás de un subdominio propio.
3. **Fechas y horas sin bugs de zona horaria (SQLite)**:
   - Guardar fechas operativas/contables como `string` `YYYY-MM-DD` (hora local Bolivia `America/La_Paz`, UTC-4) y horarios de agenda como enteros de minutos desde medianoche (`start_min`, `end_min`; ej. `09:30` = `570`, `19:00` = `1140`).
4. **Eficiencia de recursos**:
   - Producción corre en Lightsail con ~412 MB de RAM. Mantener consultas simples en SQLite, sin procesos externos ni dependencias pesadas.
   - Imágenes públicas de servicios y QR del salón en disco `public` (R2 público en producción). Comprobantes de señas y fotos de recibos de egresos en disco `local` (R2 privado, servidos solo por rutas autenticadas).

---

## 3. Puntos de integración en el código existente

| Archivo existente | Cambio necesario |
| --- | --- |
| `models/section.go` | Agregar `SectionSalon StoreSection = "salon"` y `AdminScopeSalon = "salon"` a `ValidAdminScopes`. |
| `models/user.go` | En `CanAccessSection`, habilitar `AdminScopeSalon -> section == SectionSalon`. Agregar `IsSalonOnly() bool`. |
| `models/setting.go` | Agregar `SalonSettings`, `DefaultSalonSettings`, `LoadSalonSettings`, `SaveSalonSettings` usando la tabla `settings` con claves prefijadas `salon_*`. |
| `handlers/dashboard/dashboard.go` | Redirigir a `salon.dashboard` cuando `user.IsSalonOnly()`. |
| `routes/web.go` | Registrar grupo `staff.Prefix("/salon").Name("salon.").Middleware(backoffice.Scope{Section: models.SectionSalon})`. |
| `routes/api.go` | Registrar endpoints públicos `/salon/*` con rate limiting. |
| `commands/schedule.go` | Agregar tarea `salon-appointments-expire` cada 5 minutos (`actions.ExpireSalonDeposits`). |
| `database/migrations/migrations.go` | Registrar las nuevas migraciones (verificar último timestamp existente — actualmente `2026_12_14_130000_*` — y usar timestamps posteriores). |
| `database/seeders/seeders.go` | Agregar seeder opcional/demo del salón (3 estilistas, horarios, 8 servicios típicos, clientas, citas y gastos de ejemplo) para demostraciones. |
| `resources/js/layouts/AppLayout.tsx` | Agregar `salonDaily`, `salonSetup`, detección `inSalon` y acceso desde el selector cuando `scope === 'all'`. |
| `resources/js/types/index.ts` | Agregar tipos TypeScript de entidades `Salon*` y agregar `'salon'` a `admin_scope`. |

### Ajustes en `SalonSettings` (`models/setting.go`)
- `salon_name` (default `"Salón de Belleza"`)
- `salon_address` (dirección física / referencia)
- `salon_whatsapp` (8 dígitos normalizados)
- `salon_qr_image_path` (ruta en disco `public` del QR bancario del salón)
- `salon_qr_bank`, `salon_qr_holder`, `salon_qr_note`
- `salon_slot_step_minutes` (`int64`, default `30`; permitido `15` o `30`)
- `salon_deposit_hold_minutes` (`int64`, default `60`)
- `salon_commission_base` (`"net"` | `"gross"`, default `"net"` — define si la comisión se calcula sobre el monto neto tras descuento o sobre el precio de lista)

---

## 4. Esquema de base de datos (SQLite)

Crear migraciones limpias (ej. una para catálogo/estilistas/horarios, otra para clientas/citas/ítems y otra para pagos/egresos/liquidaciones/cierres).

### 4.1 `salon_services`
- `id` PK
- `name` `string(160)`
- `category` `string(60)` (`Cabello`, `Uñas`, `Cejas y Pestañas`, `Maquillaje`, `Tratamientos`, `Otro`)
- `description` `string(500)` nullable
- `image_path` `string(255)` nullable
- `duration_minutes` `integer` (> 0)
- `price` `decimal(10,2)` (precio lista)
- `deposit_amount` `decimal(10,2)` default `0` (seña requerida para reserva online; `0` = no pide seña)
- `material_cost` `decimal(10,2)` default `0` (privado)
- `default_commission_rate` `decimal(5,2)` nullable (si existe, sobreescribe el % base de la estilista para ese servicio)
- `active` `boolean` default `true`
- `public` `boolean` default `true`
- `sort_order` `integer` default `0`
- `timestamps`
- Índices: `(active, public, sort_order)`, `(category)`

### 4.2 `salon_stylists`
- `id` PK
- `name` `string(120)`
- `phone` `string(30)` nullable
- `specialty` `string(120)` nullable
- `color` `string(16)` default `"#0f766e"`
- `commission_rate` `decimal(5,2)` default `40.00` (porcentaje 0–100)
- `active` `boolean` default `true`
- `accepts_online_booking` `boolean` default `true`
- `timestamps`

### 4.3 `salon_stylist_hours`
- `id` PK
- `stylist_id` FK -> `salon_stylists` cascade delete
- `weekday` `integer` (`0` = domingo .. `6` = sábado)
- `start_min` `integer` (ej. `540` = 09:00)
- `end_min` `integer` (ej. `1140` = 19:00)
- `break_start_min` `integer` nullable
- `break_end_min` `integer` nullable
- `active` `boolean` default `true`
- Índice único: `(stylist_id, weekday)`

### 4.4 `salon_blocks`
- `id` PK
- `stylist_id` FK nullable -> `salon_stylists` cascade delete (`NULL` = cierre de todo el salón)
- `block_date` `string(10)` (`YYYY-MM-DD`)
- `start_min` `integer` nullable (`NULL` = día completo)
- `end_min` `integer` nullable
- `reason` `string(200)` nullable
- `created_at` `timestamp`
- Índice: `(block_date, stylist_id)`

### 4.5 `salon_clients`
- `id` PK
- `name` `string(150)`
- `phone` `string(20)` unique (normalizado con `models.NormalizePhone`)
- `notes` `text` nullable (ficha técnica: tintes, fórmulas, alergias, preferencias)
- `first_source` `string(30)` default `"whatsapp"`
- `visits_count` `integer` default `0`
- `no_shows_count` `integer` default `0`
- `last_visit_at` `timestamp` nullable
- `timestamps`

### 4.6 `salon_appointments`
- `id` PK
- `code` `string(16)` unique (ej. `CIT-000001`)
- `token_hash` `string(64)` (hash SHA-256 vía `models.NewToken`)
- `client_id` FK nullable -> `salon_clients` null on delete
- `client_name` `string(150)`
- `client_phone` `string(20)`
- `stylist_id` FK -> `salon_stylists`
- `appointment_date` `string(10)` (`YYYY-MM-DD`)
- `start_min` `integer`
- `end_min` `integer`
- `status` `string(24)` (`pending_deposit`, `pending`, `confirmed`, `in_progress`, `completed`, `no_show`, `cancelled`, `expired`)
- `source` `string(30)` (`tiktok`, `facebook`, `instagram`, `whatsapp`, `walkin`, `repeat`, `other`)
- `campaign` `string(100)` nullable
- `deposit_required` `decimal(10,2)` default `0`
- `deposit_expires_at` `timestamp` nullable
- `subtotal` `decimal(10,2)` (suma precio lista)
- `discount_amount` `decimal(10,2)` default `0`
- `discount_reason` `string(100)` nullable (`Promo TikTok`, `Clienta fija`, `Combo`, `Cortesía`, `Otro`)
- `total` `decimal(10,2)` (`subtotal - discount_amount`)
- `paid_amount` `decimal(10,2)` default `0`
- `notes` `string(400)` nullable
- `completed_at` `timestamp` nullable
- `cancelled_at` `timestamp` nullable
- `timestamps`
- Índices: `(appointment_date, stylist_id, status)`, `(status, deposit_expires_at)`, `(client_phone)`, `(source, appointment_date)`

### 4.7 `salon_appointment_items`
- `id` PK
- `appointment_id` FK -> `salon_appointments` cascade delete
- `service_id` FK nullable -> `salon_services` null on delete
- `stylist_id` FK -> `salon_stylists` (permite asignar otra estilista a un servicio adicional en la misma atención)
- `service_name` `string(160)` (snapshot)
- `duration_minutes` `integer`
- `list_price` `decimal(10,2)`
- `discount_amount` `decimal(10,2)` default `0`
- `net_price` `decimal(10,2)` (`list_price - discount_amount`)
- `material_cost` `decimal(10,2)` default `0` (snapshot)
- `commission_rate` `decimal(5,2)` default `0` (snapshot del % aplicado)
- `commission_amount` `decimal(10,2)` default `0` (snapshot en Bs; **inmutable tras cierre** para no alterar balances pasados)
- `payout_id` FK nullable -> `salon_payouts` null on delete
- `created_at` `timestamp`
- Índices: `(appointment_id)`, `(stylist_id, payout_id)`

### 4.8 `salon_payments`
- `id` PK
- `appointment_id` FK -> `salon_appointments` cascade delete
- `amount` `decimal(10,2)`
- `method` `string(20)` (`cash`, `qr`, `transfer`, `card`)
- `is_deposit` `boolean` default `false`
- `status` `string(20)` (`review`, `paid`, `rejected`)
- `voucher_path` `string(255)` nullable (disco privado `local`)
- `reference_note` `string(200)` nullable
- `rejection_reason` `string(255)` nullable
- `paid_date` `string(10)` (`YYYY-MM-DD`, fecha contable del ingreso)
- `paid_at` `timestamp` nullable
- `reviewed_by_id` FK nullable -> `users` null on delete
- `timestamps`
- Índices: `(appointment_id, status)`, `(paid_date, status, method)`

### 4.9 `salon_payouts` (liquidaciones y adelantos a estilistas)
- `id` PK
- `stylist_id` FK -> `salon_stylists`
- `payout_date` `string(10)` (`YYYY-MM-DD`)
- `period_from` `string(10)` nullable
- `period_to` `string(10)` nullable
- `kind` `string(20)` (`commission`, `advance`)
- `amount` `decimal(10,2)`
- `method` `string(20)` (`cash`, `qr`, `transfer`)
- `note` `string(255)` nullable
- `created_by_id` FK nullable -> `users` null on delete
- `timestamps`
- Índices: `(stylist_id, payout_date)`, `(payout_date, method)`

### 4.10 `salon_expenses`
- `id` PK
- `expense_date` `string(10)` (`YYYY-MM-DD`)
- `category` `string(40)` (`insumos`, `publicidad`, `alquiler`, `servicios_basicos`, `sueldos`, `otros`)
- `description` `string(255)`
- `amount` `decimal(10,2)`
- `method` `string(20)` (`cash`, `qr`, `transfer`)
- `receipt_path` `string(255)` nullable (disco privado `local`)
- `created_by_id` FK nullable -> `users` null on delete
- `timestamps`
- Índices: `(expense_date, category)`, `(expense_date, method)`

### 4.11 `salon_cash_closures`
- `id` PK
- `closure_date` `string(10)` unique (`YYYY-MM-DD`)
- `opening_cash` `decimal(10,2)` default `0`
- `expected_cash` `decimal(10,2)`
- `counted_cash` `decimal(10,2)`
- `cash_difference` `decimal(10,2)` (`counted_cash - expected_cash`)
- `gross_sales` `decimal(10,2)`
- `total_discounts` `decimal(10,2)`
- `net_sales` `decimal(10,2)`
- `cash_in` `decimal(10,2)`
- `bank_in` `decimal(10,2)`
- `cash_out` `decimal(10,2)`
- `bank_out` `decimal(10,2)`
- `commissions_generated` `decimal(10,2)`
- `net_profit` `decimal(10,2)`
- `notes` `string(400)` nullable
- `closed_by_id` FK nullable -> `users` null on delete
- `closed_at` `timestamp`
- `timestamps`

---

## 5. Reglas de negocio clave (`actions/`)

### 5.1 Motor de disponibilidad (`actions/salon_availability.go`)
- Estados que **ocupan agenda**: `pending_deposit`, `pending`, `confirmed`, `in_progress`, `completed`.
- Estados que **liberan agenda**: `cancelled`, `no_show`, `expired`.
- Dado `(date, serviceIDs, stylistID)`:
  1. Sumar `duration_minutes` de los servicios seleccionados (`totalDuration`).
  2. Obtener estilistas candidatas: la seleccionada si `stylistID > 0`, o todas las activas con `accepts_online_booking = true` si `stylistID == 0`.
  3. Para cada candidata: tomar su `salon_stylist_hours` del `weekday` de `date`. Si no está activo, 0 slots.
  4. Restar intervalo de almuerzo (`break_start_min..break_end_min`), bloqueos (`salon_blocks` de la estilista o globales `stylist_id IS NULL`) y citas activas de ese día.
  5. Avanzar en pasos de `salon_slot_step_minutes` (ej. cada 30 min) desde `start_min` hasta `end_min - totalDuration`. Si `[slot, slot + totalDuration)` no solapa con ningún intervalo bloqueado (y si `date == hoy`, `slot > horaActualBolivia + 15 min`), incluir el slot.
  6. Al reservar con `stylistID == 0`, asignar la estilista libre en ese slot con **menos citas activas ese día** (balanceo justo de carga).
  7. **Concurrencia**: al crear cita, ejecutar verificación de solapamiento + `INSERT` dentro de una **transacción SQLite** (`db.Transaction`). Si se ocupó justo antes, devolver error de conflicto `409` amigable.

### 5.2 Reservas, señas y vencimiento (`actions/salon_appointments.go`)
- Al crear reserva pública:
  - Normalizar teléfono (`models.NormalizePhone`). Buscar/crear `salon_clients`. Si la clienta ya tiene `visits_count > 0` y no vino de campaña explícita (`utm_source`), etiquetar `source = "repeat"`.
  - Calcular `deposit_required = sum(service.DepositAmount)`.
  - Si `deposit_required > 0`: `status = pending_deposit` y `deposit_expires_at = now + salon_deposit_hold_minutes`. Si es `0`: `status = pending`.
  - Generar `code` (`CIT-000001`) y `token, tokenHash := models.NewToken()`. Devolver `token` una sola vez para el link `/salon/cita/{code}?token=...`.
- Subida de comprobante de seña:
  - Valida token + estado `pending_deposit`, guarda imagen en disco privado `local`, crea `salon_payments` con `is_deposit = true`, `status = review`, `method = qr`.
  - Una cita con comprobante en `review` **no expira** en el barrido automático.
- `ExpireSalonDeposits`: ejecutado cada 5 minutos por `commands/schedule.go`. Pasa a `expired` citas en `pending_deposit` con `deposit_expires_at < now` que no tengan ningún pago en `review` o `paid`.
- Al verificar pago (`VerifySalonPayment`): `payment.Status = paid`, `paid_at = now`, `paid_date = fechaLocalHoy`, recalcula `appointment.PaidAmount`, y si `status == pending_deposit` o `pending`, pasa a `confirmed`.

### 5.3 Cobro en caja, descuentos y comisiones (`actions/salon_checkout.go`)
Al finalizar una atención (`POST /salon/appointments/{appointment}/checkout`):
1. La administradora puede confirmar los servicios realizados, agregar extras (ej. tratamiento/ampolla) o reasignar `stylist_id` por ítem.
2. Puede aplicar un descuento global (Bs o %) o por línea. Si `discount_amount > 0`, **`discount_reason` es obligatorio**. Si hay descuento global, prorratear proporcionalmente sobre los ítems para tener `net_price` exacto por línea.
3. Para cada ítem:
   - `commission_rate`: usar el % override si fue editado en caja; si no, `service.DefaultCommissionRate` si no es `nil`; si no, `stylist.CommissionRate`.
   - Base de comisión según `SalonSettings.CommissionBase`:
     - `"net"` → `item.NetPrice`
     - `"gross"` → `item.ListPrice`
   - `commission_amount = models.Bolivianos(base * commission_rate / 100)`.
4. Registrar 1 o más pagos nuevos para cubrir `saldo = total - paid_amount_verificado` (pagos mixtos: ej. `cash` + `qr`). Cada pago nuevo queda `status = paid`, `paid_date = fechaLocalHoy`.
5. Marcar cita `status = completed`, `completed_at = now`, y actualizar `salon_clients.visits_count++` y `last_visit_at = now`.
6. Si una cita se marca `no_show`, incrementar `salon_clients.no_shows_count++`.

### 5.4 Liquidaciones a estilistas (`actions/salon_commissions.go`)
- Saldo pendiente de una estilista = `SUM(items.commission_amount de citas completed con payout_id IS NULL)` − `SUM(payouts kind='advance' no descontados)` (o un ledger simple: total comisiones ganadas históricas − total `salon_payouts` históricos, y mostrar desglose del período + ítems sin liquidar).
  - **Enfoque más limpio y auditable**:
    - Calcular **Comisiones generadas** en rango (y total histórico de citas `completed`).
    - Calcular **Pagos y adelantos realizados** (`salon_payouts`).
    - **Saldo pendiente por pagar** = `Total comisiones históricas − Total payouts históricos`.
    - Al liquidar un período, crear un `salon_payout` (`kind = commission` o `advance`, `method = cash|qr|transfer`) y opcionalmente marcar `payout_id` en los ítems cubiertos para trazabilidad.

### 5.5 Balance contable y arqueo diario (`actions/salon_finance.go`)
Para un día (`from == to`) o rango (`from..to`):
- **Ingresos comerciales (citas `completed` en el rango)**:
  - `gross_sales` = suma `subtotal`
  - `total_discounts` = suma `discount_amount` (con desglose por `discount_reason`)
  - `net_sales` = suma `total`
- **Flujo de caja real (pagos `paid` con `paid_date` en el rango — incluye señas cobradas ese día)**:
  - `cash_in` (`method = cash`)
  - `qr_in` (`method = qr`)
  - `transfer_in` (`method = transfer`)
  - `card_in` (`method = card`)
  - `bank_in = qr_in + transfer_in + card_in`
- **Egresos reales (`salon_expenses` + `salon_payouts` en el rango)**:
  - `operating_expenses` = suma `salon_expenses.amount` (desglosado por `category`)
  - `stylist_payouts` = suma `salon_payouts.amount`
  - `cash_out` = gastos en `cash` + payouts en `cash`
  - `bank_out` = gastos en `qr|transfer` + payouts en `qr|transfer`
- **Comisiones devengadas del período**:
  - `commissions_generated` = suma `salon_appointment_items.commission_amount` de citas `completed` del período, agrupado por estilista.
- **Indicadores clave**:
  - **Efectivo esperado en caja** (para cierre diario): `opening_cash + cash_in - cash_out`
  - **Diferencia de arqueo**: `counted_cash - expected_cash`
  - **Utilidad neta contable (devengada)**: `net_sales - operating_expenses - commissions_generated`
  - **Flujo neto de caja del día**: `(cash_in + bank_in) - (cash_out + bank_out)`
  - **Rendimiento por origen**: cantidad de citas completadas + total facturado por `tiktok`, `facebook`, `instagram`, `whatsapp`, `walkin`, `repeat`, y top campañas (`campaign`).

---

## 6. Rutas Backend

### 6.1 Backoffice (`routes/web.go`)
Grupo: `salon := staff.Prefix("/salon").Name("salon.").Middleware(backoffice.Scope{Section: models.SectionSalon})`

- `GET /salon` → `salondashboard.Show` (`salon.dashboard`)
- `GET /salon/agenda` → `salonappointments.Index` (`salon.agenda`)
- `POST /salon/appointments` → `salonappointments.Store` (`salon.appointments.store`)
- `GET /salon/appointments/{appointment}` → `salonappointments.Show` (`salon.appointments.show`)
- `PATCH /salon/appointments/{appointment}` → `salonappointments.Update` (`salon.appointments.update`)
- `POST /salon/appointments/{appointment}/checkout` → `saloncheckouts.Store` (`salon.appointments.checkout`)
- `GET /salon/payments/{payment}/voucher` → `salonpayments.Voucher` (`salon.payments.voucher`)
- `POST /salon/payments/{payment}/verify` → `salonpayments.Verify` (`salon.payments.verify`)
- `POST /salon/payments/{payment}/reject` → `salonpayments.Reject` (`salon.payments.reject`)
- `Resource("services", ...)` → `salonservices` (Index, Store, Update, Destroy)
- `Resource("stylists", ...)` → `salonstylists` (Index, Store, Update, Destroy)
- `PATCH /salon/stylists/{stylist}/hours` → `salonstylisthours.Update`
- `POST /salon/blocks` · `DELETE /salon/blocks/{block}` → `salonblocks.Store` / `Destroy`
- `GET /salon/commissions` · `POST /salon/commissions` → `saloncommissions.Index` / `Store`
- `GET /salon/expenses` · `POST /salon/expenses` · `DELETE /salon/expenses/{expense}` · `GET /salon/expenses/{expense}/receipt` → `salonexpenses.*`
- `GET /salon/balance` · `POST /salon/balance` → `salonbalance.Show` / `Store` (guardar cierre diario)
- `GET /salon/clients` · `GET /salon/clients/{client}` · `PATCH /salon/clients/{client}` → `salonclients.*`
- `GET /salon/settings` · `PATCH /salon/settings` → `salonsettings.Index` / `Update`

### 6.2 API Pública (`routes/api.go`)
- `GET /api/salon/config` → `salonpublic.Config` (datos del salón, QR público, servicios públicos, estilistas activas)
- `GET /api/salon/availability` → `salonpublic.Availability` (query: `date`, `services`, `stylist_id`)
- `POST /api/salon/appointments` (throttle: 5/min, 20/hora) → `salonbookings.Store`
- `GET /api/salon/appointments/{code}` (query `?token=` o header `X-Appointment-Token`) → `salonbookings.Show`
- `POST /api/salon/appointments/{code}/voucher` (throttle: 5/min) → `salonbookingvouchers.Store`

---

## 7. Pantallas Frontend

### 7.1 Backoffice (`resources/js/pages/Salon/`)
Reutilizar los componentes UI existentes (`@/components/ui`: `PageHeader`, `Card`, `Stat`, `List`, `Badge`, `Button`, `EmptyState`).

- `Dashboard.tsx`: 4 KPIs del día (Citas hoy, Cobrado hoy, Comisiones hoy, Utilidad neta hoy), señas QR pendientes de verificar, próximas citas con botón directo a WhatsApp y accesos rápidos (`+ Cita`, `+ Egreso`, `Cerrar caja`).
- `Agenda/Index.tsx`: selector de fecha + filtro por estilista + tarjetas de citas ordenadas por hora + modal/drawer rápido "Nueva cita manual" + acciones de 1 toque (WhatsApp recordatorio, Confirmar, Cobrar, No asistió, Cancelar).
- `Appointments/Show.tsx`: cabecera de la cita, revisión de comprobante de seña (si hay), notas técnicas de la clienta, y formulario completo de **Cobro / Checkout** (editar ítems/estilistas, agregar servicio extra, descuento con motivo, pagos mixtos, vista previa de comisión por estilista).
- `Balance/Index.tsx`: filtro por fecha o rango (Hoy / 7 días / Mes / Personalizado), resumen contable, tabla de descuentos por motivo, rendimiento por origen (TikTok / Facebook / Clientas fijas), formulario de **Arqueo y Cierre del día** (fondo inicial + efectivo contado → diferencia) y botón **Copiar resumen para WhatsApp**.
- `Commissions/Index.tsx`: resumen por estilista (servicios realizados, vendido, comisión generada en el período, saldo pendiente total) + formulario para registrar liquidación o adelanto (efectivo/QR) + historial de pagos.
- `Expenses/Index.tsx`: alta rápida de egreso desde celular (monto, categoría, efectivo/banco, descripción, foto de recibo) + listado filtrable por fecha.
- `Services/Index.tsx`: gestión de servicios (precio, duración, seña, costo insumo, % comisión opcional, público/activo).
- `Stylists/Index.tsx`: gestión de estilistas (% comisión, color, horario semanal de lunes a domingo y bloqueos puntuales).
- `Clients/Index.tsx` y `Clients/Show.tsx`: buscador por nombre/celular, historial de citas, contador de *no-shows*, edición de ficha técnica y botón WhatsApp.
- `Settings/Index.tsx`: datos del salón, subida de imagen QR propio, regla de comisión (`net`/`gross`), paso de agenda y minutos de espera de seña.

### 7.2 Vitrina Pública (`vitrina/src/`)
- `layouts/Salon.astro`: layout minimalista y elegante exclusivo del salón (sin navegación de Hilo/ropa/juguetes/perfumes).
- `pages/salon/index.astro` + isla `components/react/SalonBooking.tsx`:
  - Lee y persiste en `sessionStorage` parámetros `?utm_source=`, `?utm_campaign=`, `?origen=`, `?campana=`.
  - Flujo móvil en 4 pasos rápidos: (1) Elegir servicios → (2) Elegir estilista o "Cualquiera disponible" → (3) Fecha y horario libre → (4) Nombre y WhatsApp → Confirmar.
- `pages/salon/cita/[code].astro` + isla `components/react/SalonAppointment.tsx`:
  - Muestra código, fecha/hora, estilista, servicios, estado.
  - Si requiere seña: muestra el QR del salón, monto exacto, tiempo límite y formulario para subir captura del comprobante (sin `capture="environment"` para permitir galería en móvil).
  - Botón directo para enviar confirmación por WhatsApp al salón.

---

## 8. Plan de ejecución incremental (4 bloques)

Cada bloque debe quedar compilando, con pruebas automatizadas en `tests/feature/` y sin romper nada existente.

### Bloque 1 — Base de datos, acceso por alcance, servicios, estilistas y disponibilidad
- [x] Agregar `SectionSalon` / `AdminScopeSalon` en `models/section.go`, `models/user.go`, `handlers/dashboard/dashboard.go`, `AppLayout.tsx`.
- [x] Agregar `SalonSettings` en `models/setting.go`.
- [x] Crear migraciones de todas las tablas `salon_*` y registrarlas en `database/migrations/migrations.go`.
- [x] Crear modelos en `models/salon*.go`.
- [x] Implementar `actions/salon_availability.go` (horarios, descansos, bloqueos, citas, balanceo de estilista).
- [x] Handlers + páginas Inertia para `Settings`, `Services` y `Stylists` (con horarios semanales y bloqueos).
- [x] Tests: `tests/feature/salon_availability_test.go` y pruebas de permisos por `admin_scope`.

### Bloque 2 — Reservas públicas (TikTok/FB) y Agenda diaria
- [x] Implementar `actions/salon_appointments.go` (reserva pública transaccional, reserva manual, comprobante de seña, verificación/rechazo, `ExpireSalonDeposits`).
- [x] Registrar `ExpireSalonDeposits` en `commands/schedule.go`.
- [x] Endpoints públicos `/api/salon/*` con rate limit y token secreto.
- [x] Vitrina Astro: `layouts/Salon.astro`, `/salon` (`SalonBooking.tsx`) y `/salon/cita/[code]` (`SalonAppointment.tsx`) con captura UTM.
- [x] Backoffice: `Agenda/Index.tsx` (carga manual rápida + recordatorio WhatsApp) y verificación de señas.
- [x] Tests: `tests/feature/salon_booking_test.go` (incluye doble reserva concurrente, vencimiento de seña, atribución TikTok/FB).

### Bloque 3 — Cobro en mostrador, descuentos auditados y comisiones de estilistas
- [x] Implementar `actions/salon_checkout.go` y `actions/salon_commissions.go`.
- [x] Handlers `saloncheckouts` y `saloncommissions`.
- [x] Pantallas `Appointments/Show.tsx` (checkout con servicios extra, descuentos con motivo, pagos mixtos, vista de comisiones) y `Commissions/Index.tsx` (saldos y liquidaciones/adelantos).
- [x] Tests: `tests/feature/salon_checkout_test.go` (comisión sobre neto vs bruto, pagos mixtos, reasignación de estilista por ítem, liquidaciones y adelantos).

### Bloque 4 — Egresos, balance contable, arqueo diario, clientas y seeder demo
- [x] Implementar `actions/salon_finance.go` (balance por rango, arqueo de caja, cierre diario, rendimiento por origen/campaña).
- [x] Handlers `salonexpenses`, `salonbalance`, `salonclients`, `salondashboard`.
- [x] Pantallas `Expenses/Index.tsx`, `Balance/Index.tsx` (con copia de resumen WhatsApp), `Clients/Index.tsx`, `Clients/Show.tsx` y `Dashboard.tsx`.
- [x] Seeder demo de salón (3 estilistas, 8 servicios, horarios, citas de ejemplo, gastos y cierre) para demostración comercial.
- [x] Tests: `tests/feature/salon_finance_test.go` (arqueo exacto efectivo vs banco, descuentos, egresos, utilidad neta y cierre).

### Verificación obligatoria al cerrar cada bloque
```bash
go test ./...
go vet ./... && gofmt -l .
npm run check
npm --prefix vitrina run check
```

---

## 9. Backlog Fase 2 (fuera del MVP inicial)

No implementar en el MVP salvo solicitud explícita, pero el esquema ya queda preparado:
- Fotos antes/después en la ficha técnica de cada clienta (`salon_client_photos`).
- Reactivación automática ("Clientas sin visita hace >45 días" con mensaje WhatsApp 1 toque).
- Venta de productos de reventa en el mismo ticket e inventario de insumos.
- Cupones con código para TikTok (`TIKTOK15`) y tarjeta de fidelidad (sellos por visitas).
- Reporte de ROI cruzando egresos `category = publicidad` vs ventas atribuidas por `source`/`campaign`.

---

## 10. Etapa 2 — Equipo, paquetes, alquiler y avisos

Cuatro bloques, entregados y probados por separado. Sin cuentas para las especialistas en esta etapa.

### 10.1 Caja diaria (hecho el 2026-12-31)

- **Asistente:** el precio se divide (300 = 200 principal + 100 asistente) y cada una gana su % sobre su parte. Es otra fila de `salon_appointment_items` con el mismo `line_group`, `is_assistant`, duración e insumo en cero. No bloquea su horario en la agenda.
- **Comisión:** porcentaje o monto fijo en Bs. El % del servicio vale para la principal; la asistente usa el de su ficha.
- **Modelo:** paga 0 y la especialista gana el monto de Ajustes (Bs 40), editable en la línea.
- **Productos:** cada servicio prevé sus productos; la caja llega llena. Lo gastado de más no se cobra: queda lo previsto, lo real y qué especialista lo gastó (Inventario → «Quién gastó qué»).
- **Venta de producto:** comisión en % o Bs por unidad, según el producto.
- **Agenda:** «Sin anticipo» solo desde el panel; reagendar conserva el anticipo.
- **Reembolsos:** todo o parte, con motivo y quién lo hizo (`salon_refunds`); salen de la caja del día.
- **Quién cobró:** `salon_payments.created_by_id` y total por persona en el balance.
- **Pago semanal:** ganado en la semana + pendiente anterior − adelantos. El día de inicio se elige en Ajustes.
- **Duración:** se escribe en horas:minutos (0:90 → 1:30); la base sigue en minutos.
- **Imagen de la agenda:** se dibuja en el navegador; copiar, y abrir el grupo de WhatsApp para pegarla.

### 10.2 Paquetes (hecho el 2026-12-31)

- **Catálogo** (dueña): precio de la novia + precio por acompañante, qué incluye cada una, foto, y monto fijo por especialista opcional.
- **Reserva:** guarda una línea por persona y servicio con su parte del precio (proporcional al precio normal; el redondeo cae en la última). Cambiar el catálogo no toca reservas. Se puede sumar acompañantes y extras.
- **Sesiones:** cada una es una cita normal (`package_booking_id`, `person_label`) de una persona con una especialista. No se cobra: se marca como hecha, con asistentes y producto gastado, y ahí se congelan las comisiones. La dueña puede reabrirla si no se pagó.
- **Comisión:** monto escrito en la sesión, o el del paquete para esa especialista, o proporcional a la parte.
- **Plata:** pagos libres y devoluciones en `salon_package_payments`; entran al balance, al arqueo y a «cobrado por persona».
- **Cancelar:** libera las citas abiertas y permite devolver.
- **Público:** la página del salón muestra los paquetes marcados, con botón de WhatsApp.

### 10.3 Alquiler (hecho el 2026-12-31)

- **Catálogo** (dueña): foto, categoría libre (propone vestidos y accesorios), precio por alquiler, garantía sugerida y unidades.
- **Reserva** (dueña y cajera): clienta, día de entrega y de devolución, piezas, cantidad y precio editable. No se promete la misma unidad en fechas que se cruzan; lo entregado y atrasado sigue ocupado.
- **Entrega:** cobra lo que falte y recibe la garantía. No deja entregar una unidad que todavía no volvió.
- **Devolución:** devuelve la garantía entera o retiene una parte, con motivo.
- **Cancelar:** solo antes de entregar; lo pagado se puede devolver con motivo.
- **Balance:** el alquiler cuenta como venta el día de la entrega. La garantía entra y sale de caja sin ser venta; lo retenido es ingreso (línea propia, suma a la utilidad).
- **Foto de productos:** `salon_products.image_path`.

Siempre fuera del paquete y sin comisión. El CSV de atenciones no incluye alquileres.

### 10.4 Avisos (hecho el 2026-12-31)

Pantalla «Avisos» (menú «Más» y Panel) con contador. Cada botón abre WhatsApp con el texto escrito y marca el aviso; también se puede marcar sin escribir.

- **Comprobantes por revisar** y **reservas nuevas** de la vitrina (lo agendado en el panel nace visto).
- **Recordar** las citas de mañana.
- **Avisar a especialistas:** cita nueva, movida o cancelada. Si cambió de especialista, también a la anterior (`moved_from_stylist_id`).
- Una cita que espera su seña no se recuerda ni se avisa.
- Reagendar reinicia recordatorio y aviso. Las citas anteriores a la migración nacen atendidas.
- Los usuarios propios de especialistas quedan fuera.

### 10.5 Servicio a domicilio (hecho el 2026-12-31)

A veces el equipo va donde la clienta: por ejemplo 4 especialistas, 3 horas. Mientras dura la **salida** (`salon_outings` + `salon_outing_stylists`) ninguna de las que van está disponible, ni en el salón, ni en la página pública, ni para otra salida.

- **La salida va de que salen hasta que vuelven**, con el viaje incluido.
- **Cita suelta** (Agenda → Nueva cita → «A domicilio»): dirección, quiénes van, cuánto dura allá (vacío suma los servicios) y viaje de ida (el de vuelta se cuenta igual). La primera marcada encabeza la cita y cada servicio va a la primera del equipo que lo hace; en caja se puede repartir de otra forma.
- **Paquete** (ficha de la reserva → «Servicio a domicilio»): primero la salida, con hora de salida y regreso; después cada sesión dentro de ese horario.
- **Horario de trabajo:** la salida no exige turno ni respeta almuerzo o día libre (una novia a las 6:00). Sí respeta bloqueos, otras citas y otras salidas.
- **Agenda:** tarjeta «No disponibles este día» (salidas y bloqueos), también en la imagen para el grupo. El filtro por especialista incluye las salidas en las que va.
- **Reagendar** la cita mueve la salida; cancelar o «no asistió» libera al equipo, igual que cancelar el paquete.
- **Avisos:** el mensaje lleva dirección, horas y equipo, con un botón de WhatsApp por cada una.
- **Solo desde el panel:** la página pública no ofrece domicilio.
- **Pendiente:** no hay recargo de transporte aparte.
