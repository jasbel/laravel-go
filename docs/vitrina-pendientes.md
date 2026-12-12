# Pendientes de la vitrina para los clientes de los viajes

Auditoría del 2026-12-11 de `vitrina/` contra el público real de la tienda: los
clientes a los que se entrega en persona viajando a La Paz y/o Potosí. Son
adultos que manejan el teléfono para WhatsApp y TikTok, así que la vitrina tiene
que resolverse en un móvil sin ayuda de nadie.

Lo que ya está resuelto y no hay que rehacer: `.input` y `.btn` a 48 px y 1 rem
(con eso iOS no hace zoom al enfocar), `inputMode="numeric"` en el teléfono,
`capture="environment"` en el comprobante, y el viewport sin `maximum-scale`,
que deja al cliente acercar la pantalla.

## 1. La entrega no existe en la vitrina

Buscar entrega, envío o ciudad en `vitrina/src` solo encuentra el hint de
`Register.tsx` y el `CityField` del registro. El cliente paga y la pantalla dice
«ya está en preparación»; nunca sabe cuándo ni dónde recibe la prenda.

El checkout de invitado tampoco pide ciudad, así que `Order.CustomerCity` queda
en `nil`: `actions/orders.go` solo la copia de la cuenta. La columna existe
desde `2026_12_09_000002_add_user_to_orders_table.go` y la lista de ciudades
válidas está en `models/user.go`.

Falta: ciudad en el checkout como menú (no texto libre), una referencia o zona
para encontrarse, y una página de entregas enlazada desde el pie, al lado de
«Cómo pagas».

- [x] Ciudad obligatoria en el checkout, validada contra `models.Cities`, y la
      del formulario manda sobre la de la cuenta: el cliente puede estar de
      viaje y recibir en otra ciudad
- [x] La ciudad se muestra en la pantalla de pago y en la lista del backoffice,
      para saber en qué viaje sale cada pedido
- [x] Página `/entregas` y su enlace en el pie y en el home
- [x] Zona o referencia de entrega, opcional (`orders.delivery_note`, en checkout, pantalla de pago, correos al admin y `Orders/Show`)
- [x] La entrega se registra: `orders.delivered_at`, «Marcar entregado» y
      «Deshacer la entrega» en `Orders/Show`, la pestaña «Por entregar» que es
      la lista del viaje, y el cliente ve «Entregado» en su pedido
- [x] El backoffice escribe por WhatsApp con el mensaje ya redactado según en
      qué está el pedido: cobrarlo, coordinar la entrega o agradecer

## 2. Nadie avisa a la tienda de un pedido nuevo

`actions/notify.go` solo manda correos al cliente y `PaymentNeedsReview` al
`ADMIN_EMAIL`. No existe aviso de pedido creado ni de pedido pagado. Con el
checkout por teléfono eso se agrava: un invitado sin correo que paga con QR no
genera ningún correo, y la venta solo se ve entrando al backoffice.

- [x] `mails.OrderSold` al `ADMIN_EMAIL` cuando un pedido queda pagado, con el
      WhatsApp y la ciudad del cliente a la vista. Sin `ADMIN_EMAIL` no manda
      nada y el pago sigue su curso
- [x] `mails.OrderReceived` al `ADMIN_EMAIL` cuando entra el pedido, antes del
      pago: es el único aviso de un pedido que nadie paga, y lleva el chat del
      cliente para perseguirlo
- [x] `ADMIN_EMAIL` documentado en `.env.example`; vacío apaga los tres avisos
      de la tienda y eso solo estaba dicho en `docs/deploy.md`

## 3. El cliente sin correo no tiene copia durable del pedido

Hoy la única llave es anotar a mano el código `PED-000123`, que es lo que pide
`Payment.tsx`. Un adulto comprando desde el teléfono no lo anota.

- [x] Botón que abra WhatsApp con el código y el enlace del pedido ya escritos,
      para que queden guardados en el chat de la tienda. Está en `Payment.tsx`,
      y desaparece si `PUBLIC_STORE_WHATSAPP` no está puesto al compilar

## 4. El encabezado ocupa media pantalla en un móvil

`Header.astro` apila el logo, las categorías, un buscador de ancho completo,
«Mis pedidos», la cuenta y el carrito con `flex-wrap`, y además es `sticky`. En
360 px son tres o cuatro filas pegadas, ninguna con el objetivo táctil de 48 px.

- [x] Encabezado mínimo en móvil (`Header.astro` compacto + búsqueda plegable), categorías como fichas desplazables y barra inferior fija (`BottomNav.astro`)

## 5. Textos que ya no coinciden con el producto

- [x] `index.astro`: el paso 01 ya pide «nombre y tu WhatsApp»
- [x] `Base.astro`: el pie ya no se anuncia como una tienda de prueba

## 6. WhatsApp casi invisible

Solo aparecía en `/pago/{id}` y en `/pedidos/buscar`, no en el catálogo, el
producto ni el carrito, que es donde el cliente se tranca.

El número sí está puesto en `vitrina/.env`, y `astro build` lo hornea en el
paquete. Lo que no está en ninguna parte es una copia fuera de esta máquina:
ese archivo no va en git, así que un despliegue hecho desde otro lado compila
sin error y deja los botones invisibles.

- [x] WhatsApp en el pie, así que aparece en todas las páginas
- [x] `vitrina/.env.example` documenta el formato que toma `wa.me`, y
      `docs/deploy.md` advierte que las `PUBLIC_*` se hornean al compilar
- [x] Ofrecerlo también junto al botón de comprar (`AddToCart.tsx`, con prenda, talla/docena, precio y enlace) y en el hero (`index.astro`)

## 7. Las tallas no dicen medidas

La página del producto muestra S, M y L pelados. Un cliente que no se puede
probar la prenda no sabe cuál pedir, y cada error vuelve en el viaje de regreso.

- [ ] Medidas en centímetros por talla

## 8. Los errores de validación quedan fuera de pantalla

El aviso se pinta arriba del formulario, pero en un móvil el botón está al
fondo: el cliente lo pulsa, no ve ningún cambio y no sabe que algo falló. Pasa
en `Checkout.tsx`, `FindOrder.tsx` y `Register.tsx`.

- [ ] Llevar la pantalla al aviso y el foco al primer campo con error

## 9. El carrito no sobrevive el salto de navegador

Los clientes llegan por un enlace de WhatsApp, que abre su navegador interno. Si
después eligen «abrir en Chrome», el carrito y la sesión se quedan en el otro
navegador, sin ninguna explicación en pantalla.

- [ ] Decidir qué se le dice al cliente cuando esto pasa
