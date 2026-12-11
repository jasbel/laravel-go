import type { PriceRule, SizeGroup } from '@/types';

/** El catálogo de tallas en una sola lista, de la más chica a la más grande. */
export function allSizes(groups: SizeGroup[]): string[] {
    return groups.flatMap((group) => group.sizes);
}

export type Suggestion = {
    unit: string;
    dozen: string;
    /** Por qué se sugiere, para que el panel lo diga en una línea. */
    reason: string;
};

type Product = {
    categoryId: string;
    name: string;
    sizes: string[];
};

/**
 * suggest es el precio que la captura propone para un producto: la regla más
 * específica que le calza. Sugiere y nada más, el precio se escribe a mano.
 */
export function suggest(rules: PriceRule[], groups: SizeGroup[], product: Product): Suggestion | null {
    const order = allSizes(groups);

    let best: PriceRule | null = null;
    let bestScore = -1;

    for (const rule of rules) {
        const score = scoreOf(rule, product, order);
        if (score > bestScore) {
            best = rule;
            bestScore = score;
        }
    }

    if (best === null) {
        return null;
    }

    return { unit: best.unit_price, dozen: best.dozen_price, reason: reasonOf(best) };
}

/**
 * scoreOf mide cuánto calza una regla, y da -1 a la que no calza. La categoría
 * pesa más que la palabra del nombre, y el rango de tallas desempata.
 */
function scoreOf(rule: PriceRule, product: Product, order: string[]): number {
    let score = 0;

    if (rule.category_id !== null) {
        if (String(rule.category_id) !== product.categoryId) {
            return -1;
        }
        score += 4;
    }

    if (rule.keyword !== null && rule.keyword !== '') {
        if (!product.name.toLocaleLowerCase().includes(rule.keyword.toLocaleLowerCase())) {
            return -1;
        }
        score += 2;
    }

    if (rule.from_size !== null || rule.to_size !== null) {
        if (!product.sizes.some((size) => inRange(size, rule, order))) {
            return -1;
        }
        score += 1;
    }

    return score;
}

function inRange(size: string, rule: PriceRule, order: string[]): boolean {
    const at = order.indexOf(size);
    if (at === -1) {
        return false;
    }

    const from = rule.from_size === null ? 0 : order.indexOf(rule.from_size);
    const to = rule.to_size === null ? order.length - 1 : order.indexOf(rule.to_size);

    return at >= from && at <= to;
}

function reasonOf(rule: PriceRule): string {
    const parts: string[] = [];

    if (rule.category?.name) {
        parts.push(rule.category.name);
    }
    if (rule.keyword) {
        parts.push(`«${rule.keyword}»`);
    }
    if (rule.from_size !== null && rule.to_size !== null) {
        parts.push(`tallas ${rule.from_size} a ${rule.to_size}`);
    } else if (rule.from_size !== null) {
        parts.push(`talla ${rule.from_size} y más`);
    } else if (rule.to_size !== null) {
        parts.push(`hasta la talla ${rule.to_size}`);
    }

    return parts.join(' · ') || 'Precio general';
}
