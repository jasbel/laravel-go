/**
 * The places the store delivers to, which the register and profile forms offer.
 *
 * The API validates the city against `models.Cities`, so this list has to match
 * it. A Go test (`TestTheStorefrontOffersTheSameCities`) fails if they drift.
 */
export const cities = [
    'La Paz',
    'El Alto',
    'Santa Cruz de la Sierra',
    'Cochabamba',
    'Sucre',
    'Oruro',
    'Potosí',
    'Tarija',
    'Trinidad',
    'Cobija',
    'Otra',
];
