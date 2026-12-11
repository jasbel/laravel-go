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

- [ ] Ciudad obligatoria en el checkout de invitado
- [ ] Zona o referencia de entrega, opcional
- [ ] Página `/entregas` y su enlace en el pie

## 2. Nadie avisa a la tienda de un pedido nuevo

`actions/notify.go` solo manda correos al cliente y `PaymentNeedsReview` al
`ADMIN_EMAIL`. No existe aviso de pedido creado ni de pedido pagado. Con el
checkout por teléfono eso se agrava: un invitado sin correo que paga con QR no
genera ningún correo, y la venta solo se ve entrando al backoffice.

- [ ] Aviso al `ADMIN_EMAIL` cuando un pedido queda pagado

## 3. El cliente sin correo no tiene copia durable del pedido

Hoy la única llave es anotar a mano el código `PED-000123`, que es lo que pide
`Payment.tsx`. Un adulto comprando desde el teléfono no lo anota.

- [ ] Botón que abra WhatsApp con el código y el enlace del pedido ya escritos,
      para que queden guardados en el chat de la tienda

## 4. El encabezado ocupa media pantalla en un móvil

`Header.astro` apila el logo, las categorías, un buscador de ancho completo,
«Mis pedidos», la cuenta y el carrito con `flex-wrap`, y además es `sticky`. En
360 px son tres o cuatro filas pegadas, ninguna con el objetivo táctil de 48 px.

- [ ] Encabezado mínimo en móvil y categorías como fichas desplazables

## 5. Textos que ya no coinciden con el producto

- [ ] `index.astro`: el paso 01 pide «nombre y correo», cuando ahora es teléfono
- [ ] `Base.astro`: el pie dice «Una tienda de prueba hecha con Laravel Go y
      Astro», y eso está en producción

## 6. WhatsApp casi invisible

Solo aparece en `/pago/{id}` y en `/pedidos/buscar`, no en el catálogo, el
producto ni el carrito, que es donde el cliente se tranca. Y
`PUBLIC_STORE_WHATSAPP` sigue vacío, así que `whatsappLink()` devuelve `null` y
hoy no se muestra ningún botón en producción.

- [ ] Poner el número real en `PUBLIC_STORE_WHATSAPP`
- [ ] Ofrecer WhatsApp también en el catálogo, el producto y el carrito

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
