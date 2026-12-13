import type { Payment } from './types';

const cents = new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** Writes a decimal string from the API as a price in bolivianos. */
export function money(value: string | number | null | undefined): string {
    return `Bs ${cents.format(Number(value ?? 0))}`;
}

/** La fecha en palabras, como la lee el cliente en su teléfono. */
export function day(value: string): string {
    return new Intl.DateTimeFormat('es-BO', { dateStyle: 'long' }).format(new Date(value));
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

/**
 * Opens WhatsApp with the message already written, which is how most customers
 * of this store reach it. Returns null when the store set no number, so the
 * buttons that offer it simply don't appear.
 */
export function whatsappLink(message: string): string | null {
    const number = import.meta.env.PUBLIC_STORE_WHATSAPP?.replace(/\D/g, '');

    return number ? `https://wa.me/${number}?text=${encodeURIComponent(message)}` : null;
}

export type SocialLink = { kind: 'facebook' | 'tiktok' | 'instagram'; label: string; href: string };

/** Redes de la tienda configuradas al compilar; las vacías se omiten sin ruido. */
export function socialLinks(): SocialLink[] {
    const candidates: { kind: SocialLink['kind']; label: string; raw?: string }[] = [
        { kind: 'facebook', label: 'Facebook', raw: import.meta.env.PUBLIC_STORE_FACEBOOK },
        { kind: 'tiktok', label: 'TikTok', raw: import.meta.env.PUBLIC_STORE_TIKTOK },
        { kind: 'instagram', label: 'Instagram', raw: import.meta.env.PUBLIC_STORE_INSTAGRAM },
    ];

    return candidates
        .map((item) => ({ kind: item.kind, label: item.label, href: item.raw?.trim() ?? '' }))
        .filter((item) => /^https?:\/\//.test(item.href));
}

const LETTER_SIZES = ['XXS', 'XS', 'S', 'M', 'L', 'XL', 'XXL', 'XXXL'];

/** Ordena tallas numéricas (0, 2, 4, 6, 8...) y alfabéticas (XS, S, M, L, XL...) de forma natural. */
export function compareSizes(a: string, b: string): number {
    const na = Number(a);
    const nb = Number(b);
    const aNum = a.trim() !== '' && Number.isFinite(na);
    const bNum = b.trim() !== '' && Number.isFinite(nb);
    if (aNum && bNum) {
        return na - nb;
    }
    if (aNum !== bNum) {
        return aNum ? -1 : 1;
    }
    const la = LETTER_SIZES.indexOf(a.trim().toUpperCase());
    const lb = LETTER_SIZES.indexOf(b.trim().toUpperCase());
    if (la !== -1 && lb !== -1) {
        return la - lb;
    }
    if (la !== -1 || lb !== -1) {
        return la !== -1 ? -1 : 1;
    }

    return a.localeCompare(b, 'es', { numeric: true });
}

export function sortSizes(sizes: string[]): string[] {
    return [...sizes].sort(compareSizes);
}

export const paymentLabels: Record<Payment['status'], string> = {
    pending: 'Esperando tu pago',
    review: 'Comprobante en revisión',
    paid: 'Pago verificado',
    rejected: 'Pago rechazado',
    expired: 'QR vencido',
};
