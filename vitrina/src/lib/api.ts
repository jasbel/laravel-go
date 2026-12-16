import { ApiError } from './errors';
import type { DeliveryOption, PerfumeConfig } from './types';

// Baked in when the storefront is built, because a Cloudflare Worker has no
// environment to read at runtime. Empty means development, where the API answers
// on the loopback and the dev server proxies the browser's calls to it.
const base = import.meta.env.PUBLIC_API_BASE_URL || 'http://127.0.0.1:8000';

/** Calls the Laravel Go app from the server, while a page is being rendered. */
export async function api<T>(path: string): Promise<T> {
    let response: Response;

    try {
        response = await fetch(new URL(path, base), { headers: { accept: 'application/json' } });
    } catch {
        throw new ApiError(502, 'La tienda no responde. Vuelve a intentar en un momento.');
    }

    if (!response.ok) {
        // A 403 means the link's token is wrong, which to a visitor is the same as no order.
        throw new ApiError(response.status === 404 || response.status === 403 ? 404 : 502, 'No pudimos cargar esta página.');
    }

    return (await response.json()) as T;
}

/**
 * cities asks the API where the store delivers, so the register and profile
 * forms offer exactly what it validates. An unreachable API leaves the list
 * empty, which the forms turn into a plain text field.
 */
export async function cities(): Promise<string[]> {
    try {
        return (await api<{ cities: string[] }>('/api/cities')).cities;
    } catch {
        return [];
    }
}

/** Opciones activas de entrega configuradas en el backoffice. */
export async function deliveryOptions(): Promise<DeliveryOption[]> {
    try {
        return (await api<{ options: DeliveryOption[] }>('/api/delivery-options')).options;
    } catch {
        return [];
    }
}

/**
 * Dice si un slug es el de un perfume publicado. «Todo» mezcla la ropa con la
 * perfumería, así que un perfume puede llegar con la dirección de la ropa:
 * desde aquí se sabe que su página es la de perfumería.
 */
export async function publishedPerfumeSlug(slug: string): Promise<boolean> {
    try {
        await api(`/api/perfumes/${encodeURIComponent(slug)}`);

        return true;
    } catch {
        return false;
    }
}

/** Configuración pública de perfumería: ciudades permitidas, entrega personal y WhatsApp. */
export async function perfumeConfig(): Promise<PerfumeConfig> {
    try {
        return await api<PerfumeConfig>('/api/perfumes/config');
    } catch {
        return {
            seller_name: 'Perfumería',
            whatsapp: '',
            allowed_cities: ['Cochabamba'],
            allow_on_delivery: true,
            delivery_options: [],
            brands: [],
            genders: ['mujer', 'hombre', 'unisex'],
        };
    }
}
