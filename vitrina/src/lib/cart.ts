import { useSyncExternalStore } from 'react';

export type CartLine = {
    variantId: number;
    productId: number;
    slug: string;
    name: string;
    /** Category of the product, which decides how it is drawn without a photo. */
    kind: string;
    size: string;
    price: string;
    image: string | null;
    quantity: number;
};

const KEY = 'hilo.cart';

let lines: CartLine[] | null = null;
const listeners = new Set<() => void>();

function isLine(value: unknown): value is CartLine {
    const line = value as Partial<CartLine> | null;

    return typeof line?.variantId === 'number' && typeof line?.quantity === 'number' && typeof line?.name === 'string';
}

function read(): CartLine[] {
    if (lines !== null) {
        return lines;
    }

    lines = [];
    if (typeof window !== 'undefined') {
        try {
            const saved: unknown = JSON.parse(window.localStorage.getItem(KEY) ?? '[]');

            if (Array.isArray(saved)) {
                lines = saved.filter(isLine).map((line) => ({ ...line, image: line.image ?? null }));
            }
        } catch {
            lines = [];
        }
    }

    return lines;
}

function write(next: CartLine[]): void {
    lines = next;

    if (typeof window !== 'undefined') {
        window.localStorage.setItem(KEY, JSON.stringify(next));
    }
    for (const listener of listeners) {
        listener();
    }
}

/** The shopping cart, kept in this browser. The API re-checks stock and prices when the order is placed. */
export const cart = {
    get: (): CartLine[] => read(),
    subscribe(listener: () => void): () => void {
        listeners.add(listener);

        return () => listeners.delete(listener);
    },
    add(line: Omit<CartLine, 'quantity'>, quantity = 1): void {
        const current = read();
        const known = current.find((item) => item.variantId === line.variantId);

        write(
            known
                ? current.map((item) => (item === known ? { ...item, quantity: item.quantity + quantity } : item))
                : [...current, { ...line, quantity }],
        );
    },
    setQuantity(variantId: number, quantity: number): void {
        const next = read().filter((item) => item.variantId !== variantId || quantity > 0);

        write(next.map((item) => (item.variantId === variantId ? { ...item, quantity } : item)));
    },
    remove(variantId: number): void {
        write(read().filter((item) => item.variantId !== variantId));
    },
    clear(): void {
        write([]);
    },
};

const NO_LINES: CartLine[] = [];

export function useCart(): CartLine[] {
    return useSyncExternalStore(cart.subscribe, cart.get, () => NO_LINES);
}

export function total(lines: CartLine[]): number {
    return lines.reduce((sum, line) => sum + Number(line.price) * line.quantity, 0);
}
