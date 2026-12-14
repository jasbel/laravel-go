import type { Payment, ProductCondition, StoreSection } from './types';

const cents = new Intl.NumberFormat('es-BO', { minimumFractionDigits: 2, maximumFractionDigits: 2 });

/** La raíz de las páginas de una sección: ropa en /productos, juguetes en /juguetes, Bazar USA en /bazar. */
export const SECTION_ROOT: Record<StoreSection, string> = {
    apparel: '/productos',
    toys: '/juguetes',
    bazar: '/bazar',
    perfumes: '/perfumes',
};

/** La ruta canónica de un producto, según la sección a la que pertenece. */
export function productPath(slug: string, section?: StoreSection): string {
    return `${SECTION_ROOT[section ?? 'apparel']}/${slug}`;
}

/** La etiqueta con la que una sección nombra lo que vende, para los textos de la vitrina. */
export const SECTION_NOUN: Record<StoreSection, { one: string; many: string }> = {
    apparel: { one: 'prenda', many: 'prendas' },
    toys: { one: 'juguete', many: 'juguetes' },
    bazar: { one: 'producto', many: 'productos' },
    perfumes: { one: 'perfume', many: 'perfumes' },
};

/** Etiqueta y tono visual del estado físico de los artículos de Bazar USA. */
export const CONDITION_META: Record<ProductCondition, { label: string; badgeClass: string }> = {
    new: { label: 'Nuevo', badgeClass: 'border-moss/40 bg-moss/10 text-moss' },
    open_box: { label: 'Caja abierta', badgeClass: 'border-ochre/50 bg-ochre/10 text-ochre' },
    used: { label: 'Usado', badgeClass: 'border-ink/25 bg-linen text-ink-soft' },
};

/**
 * Lo que distingue una línea de pedido de las demás: la talla de una prenda, el
 * modelo de un juguete o artículo de Bazar USA, o «Unidad» cuando es pieza única.
 */
export function lineDetail(size: string, section?: StoreSection): string {
    if (section === 'toys' || section === 'bazar') {
        return size === 'Único' || size === '' ? 'Unidad' : size;
    }
    if (size === 'Único' || size === '') {
        return 'Unidad';
    }

    return `Talla ${size}`;
}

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

/**
 * Abre WhatsApp apuntando a un número específico (como el WhatsApp propio de
 * la sección de perfumería), y cae al número general de la tienda si está vacío.
 */
export function whatsappTo(phone: string | null | undefined, message: string): string | null {
    let digits = (phone ?? '').replace(/\D/g, '');
    if (digits.length === 8) {
        digits = `591${digits}`;
    }
    if (digits.length >= 10) {
        return `https://wa.me/${digits}?text=${encodeURIComponent(message)}`;
    }

    return whatsappLink(message);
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
