import type { OrderStatus, PaymentStatus } from '@/types';

const cents = new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Formats a decimal string from the API as a price in bolivianos. */
export function money(value: string | number | null | undefined): string {
    return `Bs ${cents.format(Number(value ?? 0))}`;
}

export function dateTime(value: string | null | undefined): string {
    if (!value) {
        return '—';
    }

    return new Intl.DateTimeFormat('es-BO', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(value));
}

export function orderCode(id: number): string {
    return `PED-${String(id).padStart(6, '0')}`;
}

/** Images live on the public disk, which the application serves from /storage. */
export function asset(path: string): string {
    return `/storage/${path}`;
}

export type Tone = 'thread' | 'moss' | 'ochre' | 'ink' | 'denim';

export const orderStatus: Record<OrderStatus, { label: string; tone: Tone }> = {
    pending: { label: 'Pendiente', tone: 'ochre' },
    paid: { label: 'Pagado', tone: 'moss' },
    cancelled: { label: 'Cancelado', tone: 'ink' },
};

export const paymentStatus: Record<PaymentStatus, { label: string; tone: Tone; hint: string }> = {
    pending: { label: 'Esperando pago', tone: 'denim', hint: 'El cliente aún no completa el cobro del QR.' },
    review: { label: 'Para revisar', tone: 'thread', hint: 'Una persona debe confirmar que el dinero llegó.' },
    paid: { label: 'Verificado', tone: 'moss', hint: 'El pedido quedó pagado.' },
    rejected: { label: 'Rechazado', tone: 'ink', hint: 'El cliente puede volver a intentar el pago.' },
    expired: { label: 'Vencido', tone: 'ochre', hint: 'El QR caducó sin pago; el cliente puede pedir otro.' },
};
