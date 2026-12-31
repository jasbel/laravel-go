import { api } from './api';
import { mockCatalog } from './beauty-mock';
import type { BeautyCatalog, SalonConfig } from './types';

/**
 * Fuerza los datos de ejemplo aunque la API ya publique el catálogo. Está pensado
 * para desarrollo; en producción la API manda y el mock es el salvavidas mientras
 * el endpoint no exista.
 */
const forcedMock = import.meta.env.PUBLIC_BEAUTY_MOCK === '1';

/**
 * El catálogo que muestra el sitio del salón. Viene de /api/salon/config, el
 * mismo endpoint de la reserva: el salón publica servicios y paquetes desde su
 * panel y la vitrina los viste. Los productos y las ofertas no se publican
 * todavía; cuando la API los traiga, entran solos.
 */
export async function getBeautyCatalog(): Promise<BeautyCatalog> {
    if (forcedMock) {
        return mockCatalog;
    }

    try {
        const config = await api<SalonConfig>('/api/salon/config');

        return {
            salon: { name: config.name, address: config.address, whatsapp: config.whatsapp, instagram: null },
            services: config.services.map((service) => ({ ...service, offer: null })),
            packages: config.packages.map((pack) => ({ ...pack, offer: null })),
            products: [],
        };
    } catch {
        // La API no responde: mientras tanto, datos de ejemplo.
        return mockCatalog;
    }
}

/** Agrupa los servicios por su categoría, en el orden en que llegaron. */
export function servicesByCategory(services: BeautyCatalog['services']): Map<string, BeautyCatalog['services']> {
    const groups = new Map<string, BeautyCatalog['services']>();
    for (const service of services) {
        const group = groups.get(service.category) ?? [];
        group.push(service);
        groups.set(service.category, group);
    }

    return groups;
}
