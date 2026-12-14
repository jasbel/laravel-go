import { usePage } from '@inertiajs/react';

import type {
    AgreementStatus,
    Order,
    OrderStatus,
    PaymentKind,
    PaymentMode,
    PaymentStatus,
    ProductCondition,
} from '@/types';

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

/**
 * Abre el chat del cliente con el mensaje ya escrito, que es por donde se
 * cobra y se coordina cada entrega. Es null cuando el pedido no guardó un
 * número boliviano de ocho dígitos, para no ofrecer un enlace roto.
 */
export function whatsapp(phone: string | null | undefined, message: string): string | null {
    let digits = (phone ?? '').replace(/\D/g, '');
    if (digits.length > 8) {
        digits = digits.replace(/^591/, '');
    }

    return digits.length === 8 ? `https://wa.me/591${digits}?text=${encodeURIComponent(message)}` : null;
}

/** Builds the address of a file on the public disk, missing when there is no file. */
export type Asset = {
    (path: string): string;
    (path: string | null | undefined): string | undefined;
};

/**
 * The public disk is a directory the application serves from /storage until R2
 * holds it, and then the shared `assets` prop points at the bucket's domain.
 */
export function useAsset(): Asset {
    const { assets } = usePage().props;

    return ((path: string | null | undefined) => (path ? `${assets}/${path}` : undefined)) as Asset;
}

export type Tone = 'thread' | 'moss' | 'ochre' | 'ink' | 'denim';

export const orderStatus: Record<OrderStatus, { label: string; tone: Tone }> = {
    pending: { label: 'Pendiente', tone: 'ochre' },
    paid: { label: 'Pagado', tone: 'moss' },
    cancelled: { label: 'Cancelado', tone: 'ink' },
};

/** Cómo se lee el estado de un pedido cuando el cliente paga por partes: lo
    que tiene algo abonado y todavía debe es «Abonado», no «Pendiente». */
export function orderState(order: Pick<Order, 'status' | 'total' | 'paid_amount'>): { label: string; tone: Tone } {
    if (order.status === 'pending' && Number(order.paid_amount) > 0) {
        return { label: 'Abonado', tone: 'denim' };
    }

    return orderStatus[order.status];
}

/** El saldo que falta cobrar de un pedido, nunca negativo. */
export function balanceOf(order: Pick<Order, 'total' | 'paid_amount'>): number {
    return Math.max(0, Number(order.total) - Number(order.paid_amount));
}

export const paymentKind: Record<PaymentKind, string> = {
    qr: 'QR del banco',
    voucher: 'Comprobante',
    manual: 'Cobrado en mano',
};

export const paymentStatus: Record<PaymentStatus, { label: string; tone: Tone; hint: string }> = {
    pending: { label: 'Esperando pago', tone: 'denim', hint: 'El cliente aún no completa el cobro del QR.' },
    review: { label: 'Para revisar', tone: 'thread', hint: 'Una persona debe confirmar que el dinero llegó.' },
    paid: { label: 'Verificado', tone: 'moss', hint: 'El pedido quedó pagado.' },
    rejected: { label: 'Rechazado', tone: 'ink', hint: 'El cliente puede volver a intentar el pago.' },
    expired: { label: 'Vencido', tone: 'ochre', hint: 'El QR caducó sin pago; el cliente puede pedir otro.' },
};

export const agreementStatus: Record<AgreementStatus, { label: string; tone: Tone }> = {
    pending: { label: 'Por revisar', tone: 'thread' },
    approved: { label: 'Aprobado', tone: 'moss' },
    countered: { label: 'Contraoferta', tone: 'denim' },
    rejected: { label: 'Rechazado', tone: 'ink' },
    redeemed: { label: 'Canjeado', tone: 'denim' },
    expired: { label: 'Vencido', tone: 'ochre' },
    cancelled: { label: 'Cancelado', tone: 'ink' },
};

export const paymentModeLabel: Record<PaymentMode, string> = {
    prepaid: 'QR / Transferencia',
    on_delivery: 'Contra entrega',
};

export const productCondition: Record<ProductCondition, { label: string; tone: Tone }> = {
    new: { label: 'Nuevo', tone: 'moss' },
    open_box: { label: 'Caja abierta', tone: 'ochre' },
    used: { label: 'Usado', tone: 'ink' },
};

export const PRODUCT_CONDITIONS: { value: ProductCondition; label: string; hint: string }[] = [
    { value: 'new', label: 'Nuevo', hint: 'Sin uso, en perfecto estado.' },
    { value: 'open_box', label: 'Caja abierta', hint: 'Sin uso, empaque abierto o sin caja original.' },
    { value: 'used', label: 'Usado', hint: 'Con señales de uso previas.' },
];
