# Vitrina de Hilo

La tienda pública, hecha con **Astro 7** (renderizado en servidor) con islas **React** para lo interactivo: carrito, checkout y la pantalla de pago.

Consume la API de la aplicación Laravel Go que vive en la raíz del repositorio.

```bash
npm install
npm run dev      # http://localhost:4321, reenvía /api y /storage a la API en el puerto 8000
npm run check    # tipos
npm run build    # build de producción; se ejecuta con `node dist/server/entry.mjs`
```

## Dónde está cada cosa

| Ruta | Qué pasa ahí |
| --- | --- |
| `/` | Portada: novedades, categorías y cómo se paga. |
| `/productos` (`?categoria=`, `?q=`) | Catálogo con filtros. |
| `/productos/[slug]` | Ficha del producto: tallas, stock y agregar al carrito. |
| `/carrito`, `/checkout` | El carrito (guardado en el navegador) y los datos del cliente. |
| `/pago/[id]?token=…` | El QR, la espera y el comprobante. El enlace con el token es el único acceso al pedido. |
| `/pedidos` | Los pedidos hechos desde este navegador. |

| Archivo | Para qué |
| --- | --- |
| `src/lib/api.ts` | Llamadas a la API desde el servidor, al renderizar una página. |
| `src/lib/client.ts` | Llamadas a la API desde el navegador. |
| `src/lib/cart.ts` | El carrito en `localStorage`. |
| `src/components/react/` | Las islas: `AddToCart`, `Cart`, `Checkout`, `Payment`, `OrderHistory`. |
| `src/lib/garment.ts` | La ilustración de prenda que reemplaza a una foto faltante. |

## Variables

Ver `.env.example`. En desarrollo no hace falta configurar nada: el servidor de Astro reenvía `/api` y `/storage` a la API.
