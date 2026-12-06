import type { Payment } from './types';

const cents = new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Writes a decimal string from the API as a price in bolivianos. */
export function money(value: string | number | null | undefined): string {
    return `Bs ${cents.format(Number(value ?? 0))}`;
}

/** Prefixes a path the API returns for a file, such as a product photo. */
export function asset(path: string | null | undefined): string {
    return path ? `${import.meta.env.PUBLIC_API_BASE_URL ?? ''}${path}` : '';
}

export const paymentLabels: Record<Payment['status'], string> = {
    pending: 'Esperando tu pago',
    review: 'Comprobante en revisión',
    paid: 'Pago verificado',
    rejected: 'Pago rechazado',
    expired: 'QR vencido',
};
