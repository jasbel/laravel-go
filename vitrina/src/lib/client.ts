import { ApiError } from './errors';
import type { CheckoutInput, Order, Payment, PlacedOrder } from './types';

const base = import.meta.env.PUBLIC_API_BASE_URL ?? '';

type Options = { method?: 'GET' | 'POST'; body?: BodyInit | null; token?: string };

/** Calls the store's API from the browser. `token` is the order's secret link. */
async function call<T>(path: string, { method = 'GET', body, token }: Options = {}): Promise<T> {
    const headers = new Headers({ accept: 'application/json' });
    if (typeof body === 'string') {
        headers.set('content-type', 'application/json');
    }
    if (token) {
        headers.set('X-Order-Token', token);
    }

    let response: Response;

    try {
        response = await fetch(`${base}${path}`, { method, headers, body });
    } catch {
        throw new ApiError(0, 'No pudimos hablar con la tienda. Revisa tu conexión.');
    }

    const payload = (await response.json().catch(() => null)) as { message?: string; errors?: Record<string, string[]> } | null;

    if (!response.ok) {
        throw new ApiError(response.status, payload?.message ?? 'Algo salió mal.', payload?.errors ?? {});
    }

    return payload as T;
}

export function placeOrder(input: CheckoutInput): Promise<PlacedOrder> {
    return call<PlacedOrder>('/api/orders', { method: 'POST', body: JSON.stringify(input) });
}

export function orderStatus(id: number, token: string): Promise<Order> {
    return call<Order>(`/api/orders/${id}`, { token });
}

export function requestQr(id: number, token: string): Promise<Payment> {
    return call<Payment>(`/api/orders/${id}/qr`, { method: 'POST', token });
}

export function uploadVoucher(id: number, token: string, form: FormData): Promise<Payment> {
    return call<Payment>(`/api/orders/${id}/voucher`, { method: 'POST', body: form, token });
}

/** The link of the orders this browser placed, newest first. */
const ORDERS = 'hilo.orders';

export type SavedOrder = { id: number; code: string; token: string; at: number };

export function rememberOrder(order: { id: number; code: string }, token: string): void {
    const saved: SavedOrder = { id: order.id, code: order.code, token, at: Date.now() };
    const rest = knownOrders().filter((known) => known.id !== order.id);

    window.localStorage.setItem(ORDERS, JSON.stringify([saved, ...rest].slice(0, 10)));
}

export function knownOrders(): SavedOrder[] {
    try {
        const saved: unknown = JSON.parse(window.localStorage.getItem(ORDERS) ?? '[]');

        return Array.isArray(saved)
            ? saved.filter((item) => typeof item?.id === 'number' && typeof item?.token === 'string')
            : [];
    } catch {
        return [];
    }
}
