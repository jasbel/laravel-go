import { ApiError } from './errors';

const base = import.meta.env.API_BASE_URL ?? 'http://127.0.0.1:8000';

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
