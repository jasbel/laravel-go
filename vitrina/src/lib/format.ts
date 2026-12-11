import type { Payment } from './types';

const cents = new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Writes a decimal string from the API as a price in bolivianos. */
export function money(value: string | number | null | undefined): string {
    return `Bs ${cents.format(Number(value ?? 0))}`;
}

/**
 * Resolves what the API returns for a file, such as a product photo.
 *
 * Which of the two it is depends on where the photos live. On a local disk the
 * API returns a path of its own origin ("/storage/..."), which needs the API's
 * address in front; on R2 it returns the bucket's own address, already whole.
 * Prefixing that one gave "https://api-tienda.asbel.devhttps://cdn...", and the
 * browser showed no photos at all.
 */
export function asset(path: string | null | undefined): string {
    if (!path) {
        return '';
    }

    return /^https?:\/\//.test(path) ? path : `${import.meta.env.PUBLIC_API_BASE_URL ?? ''}${path}`;
}

export const paymentLabels: Record<Payment['status'], string> = {
    pending: 'Esperando tu pago',
    review: 'Comprobante en revisión',
    paid: 'Pago verificado',
    rejected: 'Pago rechazado',
    expired: 'QR vencido',
};
