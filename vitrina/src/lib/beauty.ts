import { api } from './api';
import { mockCatalog } from './beauty-mock';
import type { BeautyCatalog, BeautyService } from './types';

/**
 * Fuerza los datos de ejemplo aunque la API ya publique el catálogo. Está pensado
 * para desarrollo; en producción la API manda y el mock es el salvavidas mientras
 * el endpoint no exista.
 */
const forcedMock = import.meta.env.PUBLIC_BEAUTY_MOCK === '1';

/** El catálogo que muestra el sitio del salón, con servicios, paquetes y productos. */
export async function getBeautyCatalog(): Promise<BeautyCatalog> {
    if (forcedMock) {
        return mockCatalog;
    }

    try {
        return await api<BeautyCatalog>('/api/salon/catalog');
    } catch {
        // El backend todavía no publica el catálogo: mientras tanto, datos de ejemplo.
        return mockCatalog;
    }
}

/** Agrupa los servicios por su categoría, en el orden en que llegaron. */
export function servicesByCategory(services: BeautyService[]): Map<string, BeautyService[]> {
    const groups = new Map<string, BeautyService[]>();
    for (const service of services) {
        const group = groups.get(service.category) ?? [];
        group.push(service);
        groups.set(service.category, group);
    }

    return groups;
}
