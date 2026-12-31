# Catálogo público del salón — contrato de la API

El sitio del salón (`marielbeautyhousemakeup.asbel.dev`, páginas en
`vitrina/src/pages/belleza/`) lee un único endpoint:

```
GET /api/salon/catalog
```

Mientras el endpoint no exista, la vitrina muestra los datos de ejemplo de
`vitrina/src/lib/beauty-mock.ts`; la variable `PUBLIC_BEAUTY_MOCK=1` fuerza el
mock aunque la API ya responda. Los tipos TypeScript de referencia están en
`vitrina/src/lib/types.ts` (`Offer`, `BeautyService`, `BeautyPackage`,
`BeautyProduct`, `BeautyCatalog`).

## Forma de la respuesta

```jsonc
{
  "salon": {
    "name": "Mariel Beauty House Makeup",
    "address": "Cochabamba, Bolivia",
    "whatsapp": "59168499480",          // dígitos con país, sin «+» ni espacios
    "instagram": null                    // usuario sin arroba, o null
  },
  "services": [                          // solo Active y Public
    {
      "id": 1,
      "name": "Maquillaje social",
      "category": "Maquillaje",          // agrupa la grilla de la página /servicios
      "description": "...",
      "image": "/storage/...",           // ruta o URL completa; null → placeholder
      "duration_minutes": 45,
      "price": "250.00",                 // numeric.Decimal viaja como texto
      "offer": null                      // o la promoción vigente, ver abajo
    }
  ],
  "packages": [                          // combinación de servicios con precio propio
    {
      "id": 1,
      "name": "Novia completa",
      "description": "...",
      "image": null,
      "services": [
        { "name": "Maquillaje de novia", "quantity": 1 },
        { "name": "Maquillaje social", "quantity": 3 }
      ],
      "price": "1200.00",
      "offer": null
    }
  ],
  "products": [                          // solo Sellable y Active; por ahora solo se miran
    {
      "id": 1,
      "name": "Labial matte SuperStay",
      "brand": "Maybelline",
      "line": "SuperStay Matte Ink",     // nullable
      "shade": "Lover",                  // nullable
      "category": "Maquillaje",
      "image": null,
      "price": "120.00",
      "offer": null
    }
  ]
}
```

## La oferta (la promoción)

```jsonc
"offer": {
  "price": "980.00",      // precio de oferta; el real se muestra tachado al lado
  "label": "Promo de enero",  // rótulo corto, o null
  "ends_at": "2027-01-31"     // último día, fecha simple YYYY-MM-DD, o null si no vence
}
```

Solo hay oferta si `Number(offer.price) < Number(price)`; la vitrina descarta
cualquier otro caso. La vigencia la filtra la API: si la promoción ya venció, el
servicio sale con `offer: null`.

## Notas para el backend

- El endpoint es público, como `GET /api/salon/config` (`storefront/salon.go`),
  pero no expone costos de insumos ni porcentajes de comisión.
- Paquetes y promociones no existen todavía como modelo: ahí está el grueso del
  trabajo (migraciones, panel en `mariel.asbel.dev` y este endpoint, con tests).
- Para las imágenes de servicios y productos conviene el mismo mecanismo de
  `SalonService.ImagePath` + `services.Asset`, que ya devuelve URLs servibles.
- Tests: los mismos de `salonpublic` alcanzan (`go test ./tests/feature -run Salon`).
