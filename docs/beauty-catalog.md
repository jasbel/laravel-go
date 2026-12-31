# Catálogo del salón — de dónde saca datos el sitio

El sitio del salón (`marielbeautyhousemakeup.asbel.dev`, páginas en
`vitrina/src/pages/belleza/`) consume el mismo endpoint público de la reserva:

```
GET /api/salon/config
```

Implementado en `handlers/salonpublic` y `storefront/salon.go`. No hay endpoint
separado de catálogo ni de productos. Los tipos TypeScript de referencia están
en `vitrina/src/lib/types.ts` (`SalonConfig`, `SalonPackagePublic`, `Offer`,
`BeautyService`, `BeautyPackage`, `BeautyProduct`, `BeautyCatalog`).

## Forma de la respuesta (lo que el sitio usa)

```jsonc
{
  "name": "Mariel Beauty House Makeup",
  "address": "Cochabamba, Bolivia",
  "whatsapp": "59168499480",           // dígitos con país, sin «+» ni espacios
  "services": [                        // solo Active y Public
    {
      "id": 2,
      "name": "Maquillaje social",
      "category": "Maquillaje",        // agrupa la grilla de la página /servicios
      "description": "...",
      "image": "/storage/...",         // ruta o URL completa; null → placeholder
      "duration_minutes": 45,
      "price": "250.00",               // numeric.Decimal viaja como texto
      "deposit_amount": "50.00"        // lo usa la reserva, el sitio lo ignora
    }
  ],
  "packages": [                        // solo Active y Public; se reservan por WhatsApp
    {
      "id": 1,
      "name": "Novia completa",
      "description": "...",
      "image": null,
      "price": "1200.00",              // precio de la protagonista
      "person_price": "180.00"         // lo que suma cada acompañante; «0» no cobra por persona
    }
  ],
  "stylists": [ ... ],                 // lo usa la reserva; el sitio lo ignora
  "slot_step_minutes": 30,
  "booking_days": 30,
  "min_deposit": "50.00"
}
```

## Lo que la API todavía no publica

- **Ofertas/promociones**: el frontend ya las sabe mostrar (`Offer`: precio
  tachado, rótulo y vigencia; ver `PriceTag.astro`). Cuando la API añada un
  campo `offer` a servicios o paquetes, entran solos en la portada.
- **Productos**: no hay endpoint público. Mientras la API no traiga un arreglo
  `products`, la portada omite la sección y la pestaña «Productos» desaparece
  del menú.

## Fallback

`vitrina/.env` tiene `PUBLIC_BEAUTY_MOCK=1`: mientras la dueña no cargue su
catálogo real en el panel, el sitio muestra a propósito los datos de ejemplo de
`vitrina/src/lib/beauty-mock.ts` (con ofertas y productos, como avance de la UI).
Cuando el catálogo real esté listo, se borra esa línea de `.env` y se vuelve a
desplegar: `getBeautyCatalog()` volverá a leer `/api/salon/config` primero y el
mock quedará solo como salvavidas si la API no responde.
