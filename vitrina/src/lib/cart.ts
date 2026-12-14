import { useSyncExternalStore } from 'react';
import type { StoreSection } from './types';

export type CartLine = {
    variantId: number;
    productId: number;
    slug: string;
    name: string;
    /** De qué sección es el producto: ropa, juguetes y Bazar USA van juntos al checkout; perfumes, aparte. */
    section?: StoreSection;
    brand?: string | null;
    /** Category of the product, which decides how it is drawn without a photo. */
    kind: string;
    size: string;
    price: string;
    image: string | null;
    quantity: number;
    /** Último stock conocido al agregar desde la ficha; la API siempre vuelve a validar al confirmar. */
    stock?: number;
};

/**
 * Un paquete surtido: la docena (o la cuarta, o la media) con las unidades
 * repartidas entre las tallas. Se paga el precio del paquete, no la suma de
 * las unidades, y solo los clientes con cuenta pueden llevarlo.
 */
export type CartPack = {
    /** Clave local, para que dos docenas del mismo producto convivan. */
    id: string;
    productId: number;
    slug: string;
    name: string;
    section?: StoreSection;
    kind: string;
    image: string | null;
    units: number;
    label: string;
    price: string;
    sizes: { variantId: number; size: string; quantity: number }[];
};

export type Contents = { lines: CartLine[]; packs: CartPack[] };

const KEY = 'hilo.cart';

let contents: Contents | null = null;
const listeners = new Set<() => void>();

function isLine(value: unknown): value is CartLine {
    const line = value as Partial<CartLine> | null;

    return typeof line?.variantId === 'number' && typeof line?.quantity === 'number' && typeof line?.name === 'string';
}

function isPack(value: unknown): value is CartPack {
    const pack = value as Partial<CartPack> | null;

    return typeof pack?.id === 'string' && typeof pack?.units === 'number' && Array.isArray(pack?.sizes);
}

function read(): Contents {
    if (contents !== null) {
        return contents;
    }

    contents = { lines: [], packs: [] };
    if (typeof window === 'undefined') {
        return contents;
    }

    try {
        const saved: unknown = JSON.parse(window.localStorage.getItem(KEY) ?? 'null');
        // Los carritos guardados antes del mayoreo son un arreglo de líneas.
        const lines: unknown[] = Array.isArray(saved) ? saved : ((saved as Contents | null)?.lines ?? []);
        const packs: unknown[] = Array.isArray(saved) ? [] : ((saved as Contents | null)?.packs ?? []);

        contents = {
            lines: lines.filter(isLine).map((line) => ({ ...line, image: line.image ?? null })),
            packs: packs.filter(isPack).map((pack) => ({ ...pack, image: pack.image ?? null })),
        };
    } catch {
        contents = { lines: [], packs: [] };
    }

    return contents;
}

function write(next: Contents): void {
    contents = next;

    if (typeof window !== 'undefined') {
        window.localStorage.setItem(KEY, JSON.stringify(next));
    }
    for (const listener of listeners) {
        listener();
    }
}

if (typeof window !== 'undefined') {
    window.addEventListener('storage', (event) => {
        if (event.key !== KEY) {
            return;
        }
        contents = null;
        for (const listener of listeners) {
            listener();
        }
    });
}

/** The shopping cart, kept in this browser. The API re-checks stock and prices when the order is placed. */
export const cart = {
    get: (): Contents => read(),
    subscribe(listener: () => void): () => void {
        listeners.add(listener);

        return () => listeners.delete(listener);
    },
    add(line: Omit<CartLine, 'quantity'>, quantity = 1): void {
        const current = read();
        const known = current.lines.find((item) => item.variantId === line.variantId);

        write({
            ...current,
            lines: known
                ? current.lines.map((item) =>
                      item === known
                          ? { ...item, quantity: item.quantity + quantity, stock: line.stock ?? item.stock }
                          : item,
                  )
                : [...current.lines, { ...line, quantity }],
        });
    },
    setQuantity(variantId: number, quantity: number): void {
        const current = read();
        const kept = current.lines.filter((item) => item.variantId !== variantId || quantity > 0);

        write({ ...current, lines: kept.map((item) => (item.variantId === variantId ? { ...item, quantity } : item)) });
    },
    remove(variantId: number): void {
        const current = read();

        write({ ...current, lines: current.lines.filter((item) => item.variantId !== variantId) });
    },
    addPack(pack: Omit<CartPack, 'id'>): void {
        const current = read();
        const id = `${pack.productId}-${pack.units}-${Date.now()}`;

        write({ ...current, packs: [...current.packs, { ...pack, id }] });
    },
    removePack(id: string): void {
        const current = read();

        write({ ...current, packs: current.packs.filter((pack) => pack.id !== id) });
    },
    clear(): void {
        write({ lines: [], packs: [] });
    },
    clearSection(section: 'apparel' | 'perfumes'): void {
        const current = read();
        if (section === 'perfumes') {
            write({
                lines: current.lines.filter((line) => (line.section ?? 'apparel') !== 'perfumes'),
                packs: current.packs,
            });
            return;
        }
        write({
            lines: current.lines.filter((line) => (line.section ?? 'apparel') === 'perfumes'),
            packs: [],
        });
    },
};

const NOTHING: Contents = { lines: [], packs: [] };

export function useCart(): Contents {
    return useSyncExternalStore(cart.subscribe, cart.get, () => NOTHING);
}

export function apparelLines(contents: Contents): CartLine[] {
    return contents.lines.filter((line) => (line.section ?? 'apparel') !== 'perfumes');
}

export function perfumeLines(contents: Contents): CartLine[] {
    return contents.lines.filter((line) => line.section === 'perfumes');
}

export function apparelTotal(contents: Contents): number {
    return (
        apparelLines(contents).reduce((sum, line) => sum + Number(line.price) * line.quantity, 0) +
        contents.packs.reduce((sum, pack) => sum + Number(pack.price), 0)
    );
}

export function perfumeTotal(contents: Contents): number {
    return perfumeLines(contents).reduce((sum, line) => sum + Number(line.price) * line.quantity, 0);
}

export function apparelUnits(contents: Contents): number {
    return (
        apparelLines(contents).reduce((sum, line) => sum + line.quantity, 0) +
        contents.packs.reduce((sum, pack) => sum + pack.units, 0)
    );
}

export function perfumeUnits(contents: Contents): number {
    return perfumeLines(contents).reduce((sum, line) => sum + line.quantity, 0);
}

export function total({ lines, packs }: Contents): number {
    return (
        lines.reduce((sum, line) => sum + Number(line.price) * line.quantity, 0) +
        packs.reduce((sum, pack) => sum + Number(pack.price), 0)
    );
}

/** Las prendas que el carrito lleva, sueltas y en paquetes. */
export function units({ lines, packs }: Contents): number {
    return (
        lines.reduce((sum, line) => sum + line.quantity, 0) + packs.reduce((sum, pack) => sum + pack.units, 0)
    );
}

export function isEmpty(contents: Contents): boolean {
    return contents.lines.length === 0 && contents.packs.length === 0;
}
