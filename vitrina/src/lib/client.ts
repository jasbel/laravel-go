import { ApiError } from './errors';
import type { Account, CheckoutInput, Order, OrderCard, Payment, PlacedOrder, ProfileInput, RegisterInput, Session } from './types';

const base = import.meta.env.PUBLIC_API_BASE_URL ?? '';

type Options = { method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'; body?: BodyInit | null; token?: string };

/**
 * Calls the store's API from the browser. `token` is the order's secret link,
 * and the customer's session travels along whenever this browser holds one.
 */
async function call<T>(path: string, { method = 'GET', body, token }: Options = {}): Promise<T> {
    const headers = new Headers({ accept: 'application/json' });
    if (typeof body === 'string') {
        headers.set('content-type', 'application/json');
    }
    if (token) {
        headers.set('X-Order-Token', token);
    }

    const current = session();
    if (current) {
        headers.set('authorization', `Bearer ${current.token}`);
    }

    let response: Response;

    try {
        response = await fetch(`${base}${path}`, { method, headers, body });
    } catch {
        throw new ApiError(0, 'No pudimos hablar con la tienda. Revisa tu conexión.');
    }

    // A session the API no longer honours (expired, or signed out elsewhere) is
    // worse than none: it would keep failing every call until it is forgotten.
    if (response.status === 401 && current) {
        forgetSession();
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

export function register(input: RegisterInput): Promise<Session> {
    return call<Session>('/api/account', { method: 'POST', body: JSON.stringify(input) });
}

export function signIn(email: string, password: string): Promise<Session> {
    return call<Session>('/api/account/session', { method: 'POST', body: JSON.stringify({ email, password }) });
}

export function account(): Promise<Account> {
    return call<Account>('/api/account');
}

export function saveProfile(input: ProfileInput): Promise<Account> {
    return call<Account>('/api/account', { method: 'PATCH', body: JSON.stringify(input) });
}

export function myOrders(): Promise<{ orders: OrderCard[] }> {
    return call<{ orders: OrderCard[] }>('/api/account/orders');
}

export function resendVerification(): Promise<unknown> {
    return call('/api/account/verification', { method: 'POST' });
}

export function requestReset(email: string): Promise<{ message: string }> {
    return call<{ message: string }>('/api/account/password/forgot', { method: 'POST', body: JSON.stringify({ email }) });
}

export function resetPassword(input: { email: string; token: string; password: string; password_confirmation: string }): Promise<Session> {
    return call<Session>('/api/account/password/reset', { method: 'POST', body: JSON.stringify(input) });
}

/**
 * The session of this browser. It lives in localStorage, like the tokens of the
 * orders placed here, so a script injected into the storefront could read it.
 */
const SESSION = 'hilo.session';

export function session(): Session | null {
    try {
        const saved: unknown = JSON.parse(window.localStorage.getItem(SESSION) ?? 'null');

        return saved && typeof (saved as Session).token === 'string' ? (saved as Session) : null;
    } catch {
        return null;
    }
}

export function keepSession(saved: Session): void {
    window.localStorage.setItem(SESSION, JSON.stringify(saved));
    window.dispatchEvent(new Event(SESSION));
}

export function forgetSession(): void {
    window.localStorage.removeItem(SESSION);
    window.dispatchEvent(new Event(SESSION));
}

/** signOut forgets the session here and tells the API to drop its token too. */
export async function signOut(): Promise<void> {
    try {
        await call('/api/account/session', { method: 'DELETE' });
    } catch {
        // A browser that can't reach the store still has to end its session.
    }

    forgetSession();
}

/** onSession runs whenever this browser signs in or out, in any tab. */
export function onSession(listen: () => void): () => void {
    window.addEventListener(SESSION, listen);
    window.addEventListener('storage', listen);

    return () => {
        window.removeEventListener(SESSION, listen);
        window.removeEventListener('storage', listen);
    };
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
