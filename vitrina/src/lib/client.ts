import { ApiError } from './errors';
import type {
    Account,
    AgreementView,
    CheckoutInput,
    Debt,
    DeliveryOption,
    FoundOrder,
    OfferInput,
    Order,
    OrderCard,
    Pack,
    Payment,
    PaymentInstruction,
    PerfumeCheckoutInput,
    PerfumeConfig,
    PlacedOrder,
    ProfileInput,
    PlacedSalonAppointment,
    RegisterInput,
    SalonAvailability,
    SalonBookingInput,
    SalonAppointment,
} from './types';

const base = import.meta.env.PUBLIC_API_BASE_URL ?? '';

type Options = { method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'; body?: BodyInit | null; token?: string };

/**
 * Calls the store's API from the browser. `token` is the order's secret link.
 *
 * The customer's session is a cookie this code never sees: `credentials` is what
 * lets the browser attach it, because the API answers from another subdomain.
 */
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
        response = await fetch(`${base}${path}`, { method, headers, body, credentials: 'include' });
    } catch {
        throw new ApiError(0, 'No pudimos hablar con la tienda. Revisa tu conexión.');
    }

    // The session ended (it expired, or another device signed out). Forgetting
    // whose it was keeps the page from drawing a customer who is no longer here.
    if (response.status === 401) {
        forgetAccount();
    }

    const payload = (await response.json().catch(() => null)) as { message?: string; errors?: Record<string, string[]> } | null;

    if (!response.ok) {
        throw new ApiError(response.status, payload?.message ?? 'Algo salió mal.', payload?.errors ?? {});
    }

    return payload as T;
}

/**
 * packs pregunta cómo puede este navegador comprar un producto por mayor. La
 * página del producto se arma en el servidor de la vitrina, que no tiene la
 * sesión del cliente, así que el precio de su docena se pide desde aquí.
 */
export function packs(slug: string): Promise<{ packs: Pack[] }> {
    return call<{ packs: Pack[] }>(`/api/catalog/${encodeURIComponent(slug)}/packs`);
}

export function placeOrder(input: CheckoutInput): Promise<PlacedOrder> {
    // La tienda de una marca solo vende lo suyo, y el pedido recuerda dónde se hizo.
    const shop = document.documentElement.dataset.shop;

    return call<PlacedOrder>('/api/orders', { method: 'POST', body: JSON.stringify(shop ? { ...input, shop } : input) });
}

export function fetchPerfumeConfig(): Promise<PerfumeConfig> {
    return call<PerfumeConfig>('/api/perfumes/config');
}

export function submitPerfumeOffer(input: OfferInput): Promise<AgreementView> {
    return call<AgreementView>('/api/perfumes/offers', { method: 'POST', body: JSON.stringify(input) });
}

export function lookupAgreement(key: string): Promise<AgreementView> {
    return call<AgreementView>(`/api/perfumes/agreements/${encodeURIComponent(key.trim())}`);
}

export function placePerfumeOrder(input: PerfumeCheckoutInput): Promise<PlacedOrder> {
    return call<PlacedOrder>('/api/perfumes/orders', { method: 'POST', body: JSON.stringify(input) });
}

/**
 * Finds an order again from the number it was bought with and its code. The
 * store kept only the hash of the old link, so what comes back is a new token:
 * the link the customer had before stops working.
 */
export function findOrder(phone: string, code: string): Promise<FoundOrder> {
    return call<FoundOrder>('/api/orders/find', { method: 'POST', body: JSON.stringify({ phone, code }) });
}

/** Las formas de pago que la tienda atiende a mano. Son públicas: nada aquí es un secreto. */
export function paymentMethods(): Promise<{ methods: PaymentInstruction[] }> {
    return call<{ methods: PaymentInstruction[] }>('/api/payment-methods');
}

/** Opciones fijas de entrega activas para el checkout. */
export function deliveryOptions(city?: string): Promise<{ options: DeliveryOption[] }> {
    const query = city ? `?city=${encodeURIComponent(city)}` : '';

    return call<{ options: DeliveryOption[] }>(`/api/delivery-options${query}`);
}

export function orderStatus(id: number, token: string): Promise<Order> {
    return call<Order>(`/api/orders/${id}`, { token });
}

/** Pide el QR de un abono. Sin monto, el QR cobra todo el saldo. */
export function requestQr(id: number, token: string, amount?: string): Promise<Payment> {
    return call<Payment>(`/api/orders/${id}/qr`, {
        method: 'POST',
        body: JSON.stringify(amount ? { amount } : {}),
        token,
    });
}

export function uploadVoucher(id: number, token: string, form: FormData): Promise<Payment> {
    return call<Payment>(`/api/orders/${id}/voucher`, { method: 'POST', body: form, token });
}

export function register(input: RegisterInput): Promise<Account> {
    return call<Account>('/api/account', { method: 'POST', body: JSON.stringify(input) });
}

export function signIn(email: string, password: string): Promise<Account> {
    return call<Account>('/api/account/session', { method: 'POST', body: JSON.stringify({ email, password }) });
}

let inflightAccount: Promise<Account> | null = null;
let settledAccount: { ok: true; value: Account; at: number } | { ok: false; error: unknown; at: number } | null = null;

function clearAccountCache(): void {
    inflightAccount = null;
    settledAccount = null;
}

/**
 * Deduplica las consultas a `/api/account` dentro de la misma página para no
 * disparar múltiples 401 simultáneos cuando conviven AccountBadge, Checkout y Pedidos.
 */
export function account(): Promise<Account> {
    if (settledAccount && Date.now() - settledAccount.at < 5000) {
        return settledAccount.ok ? Promise.resolve(settledAccount.value) : Promise.reject(settledAccount.error);
    }
    if (inflightAccount) {
        return inflightAccount;
    }

    inflightAccount = call<Account>('/api/account')
        .then((found) => {
            settledAccount = { ok: true, value: found, at: Date.now() };
            return found;
        })
        .catch((error: unknown) => {
            settledAccount = { ok: false, error, at: Date.now() };
            throw error;
        })
        .finally(() => {
            inflightAccount = null;
        });

    return inflightAccount;
}

export function saveProfile(input: ProfileInput): Promise<Account> {
    return call<Account>('/api/account', { method: 'PATCH', body: JSON.stringify(input) });
}

export function myOrders(): Promise<{ orders: OrderCard[]; debt: Debt }> {
    return call<{ orders: OrderCard[]; debt: Debt }>('/api/account/orders');
}

export function resendVerification(): Promise<unknown> {
    return call('/api/account/verification', { method: 'POST' });
}

export function requestReset(email: string): Promise<{ message: string }> {
    return call<{ message: string }>('/api/account/password/forgot', { method: 'POST', body: JSON.stringify({ email }) });
}

export function resetPassword(input: { email: string; token: string; password: string; password_confirmation: string }): Promise<Account> {
    return call<Account>('/api/account/password/reset', { method: 'POST', body: JSON.stringify(input) });
}

/**
 * Who this browser last knew it was signed in as. It holds no credential — the
 * session is a cookie the page can't read — so it is only a hint, kept to draw
 * the customer's name on the first paint instead of after a round trip. The API
 * is the authority, and a call that comes back 401 clears it.
 */
const ACCOUNT = 'hilo.account';

export function knownAccount(): Account | null {
    try {
        const saved: unknown = JSON.parse(window.localStorage.getItem(ACCOUNT) ?? 'null');

        return saved && typeof (saved as Account).email === 'string' ? (saved as Account) : null;
    } catch {
        return null;
    }
}

export function rememberAccount(known: Account): void {
    clearAccountCache();
    window.localStorage.setItem(ACCOUNT, JSON.stringify(known));
    window.dispatchEvent(new Event(ACCOUNT));
}

export function forgetAccount(): void {
    const had = window.localStorage.getItem(ACCOUNT) !== null;
    if (!had) {
        return;
    }
    clearAccountCache();
    window.localStorage.removeItem(ACCOUNT);
    window.dispatchEvent(new Event(ACCOUNT));
}

/** signOut ends the session in the API, which is what drops the cookie. */
export async function signOut(): Promise<void> {
    try {
        await call('/api/account/session', { method: 'DELETE' });
    } catch {
        // A browser that can't reach the store still stops drawing the customer.
    }

    clearAccountCache();
    window.localStorage.removeItem(ACCOUNT);
    window.dispatchEvent(new Event(ACCOUNT));
}

/** onAccount runs whenever this browser signs in or out, in any tab. */
export function onAccount(listen: () => void): () => void {
    window.addEventListener(ACCOUNT, listen);
    window.addEventListener('storage', listen);

    return () => {
        window.removeEventListener(ACCOUNT, listen);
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

/* Salón de belleza: reservar no pide cuenta ni contraseña. Lo único que
   identifica una cita es el token secreto de su enlace, que el navegador guarda
   para que la clienta pueda volver a ella. */

export function salonAvailability(date: string, services: number[], stylistId: number): Promise<SalonAvailability> {
    const query = new URLSearchParams({ date, services: services.join(',') });
    if (stylistId > 0) {
        query.set('stylist_id', String(stylistId));
    }

    return call<SalonAvailability>(`/api/salon/availability?${query.toString()}`);
}

export function bookSalonAppointment(input: SalonBookingInput): Promise<PlacedSalonAppointment> {
    return call<PlacedSalonAppointment>('/api/salon/appointments', { method: 'POST', body: JSON.stringify(input) });
}

export function salonAppointment(code: string, token: string): Promise<SalonAppointment> {
    return call<SalonAppointment>(`/api/salon/appointments/${encodeURIComponent(code)}?token=${encodeURIComponent(token)}`);
}

export function uploadSalonVoucher(code: string, token: string, form: FormData): Promise<SalonAppointment> {
    return call<SalonAppointment>(
        `/api/salon/appointments/${encodeURIComponent(code)}/voucher?token=${encodeURIComponent(token)}`,
        { method: 'POST', body: form },
    );
}

/** Las citas que este navegador reservó, para volver a ellas sin el enlace. */
const APPOINTMENTS = 'hilo.salon.citas';

export type SavedAppointment = { code: string; token: string; at: number };

export function rememberAppointment(code: string, token: string): void {
    const saved: SavedAppointment = { code, token, at: Date.now() };
    const rest = knownAppointments().filter((known) => known.code !== code);

    window.localStorage.setItem(APPOINTMENTS, JSON.stringify([saved, ...rest].slice(0, 10)));
}

export function knownAppointments(): SavedAppointment[] {
    try {
        const saved: unknown = JSON.parse(window.localStorage.getItem(APPOINTMENTS) ?? '[]');

        return Array.isArray(saved)
            ? saved.filter((item) => typeof item?.code === 'string' && typeof item?.token === 'string')
            : [];
    } catch {
        return [];
    }
}

/** El token del enlace de una cita, de la dirección o de lo que guardó el navegador. */
export function appointmentToken(code: string): string {
    const fromLink = new URLSearchParams(window.location.search).get('token');
    if (fromLink) {
        return fromLink;
    }

    return knownAppointments().find((known) => known.code === code)?.token ?? '';
}
