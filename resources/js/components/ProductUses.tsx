import { Plus, Search, Trash2 } from 'lucide-react';
import { useMemo, useState } from 'react';
import { Input, Select } from '@/components/ui';
import { fold, productLabel, quantity, stockLabel } from '@/lib/salon';
import type { SalonProduct, SalonStylist } from '@/types';

/** Un producto gastado en la atención y cuánto: 45 g de un tinte. */
export type ProductUse = {
    productId: number;
    quantity: string;
    /** Quién lo gastó; 0 es quien hizo el servicio. */
    stylistId: number;
    /** La línea de la que vino, cuando lo puso la lista del servicio. */
    lineKey?: number;
};

/**
 * Lo que se gastó del estante en la atención. La cajera busca el tinte por marca
 * o tono, escribe los gramos y al guardar se descuenta del stock.
 */
export default function ProductUses({
    stylists,
    products,
    value,
    onChange,
    error,
}: {
    stylists: SalonStylist[];
    products: SalonProduct[];
    value: ProductUse[];
    onChange: (uses: ProductUse[]) => void;
    error?: string;
}) {
    const [search, setSearch] = useState('');
    const byId = useMemo(() => new Map(products.map((product) => [product.id, product])), [products]);

    const matches = useMemo(() => {
        const needle = fold(search.trim());
        if (needle === '') {
            return [];
        }

        return products.filter((product) => fold(productLabel(product)).includes(needle)).slice(0, 8);
    }, [products, search]);

    if (products.length === 0) {
        return null;
    }

    function add(product: SalonProduct) {
        onChange([...value, { productId: product.id, quantity: '', stylistId: 0 }]);
        setSearch('');
    }

    function update(index: number, amount: string) {
        onChange(value.map((use, i) => (i === index ? { ...use, quantity: amount } : use)));
    }

    return (
        <div>
            <p className="mb-2 text-sm font-semibold">Producto usado</p>

            {value.length > 0 && (
                <ul className="mb-3 divide-y divide-ink/10 border-y border-ink/15">
                    {value.map((use, index) => {
                        const product = byId.get(use.productId);
                        if (!product) {
                            return null;
                        }

                        return (
                            <li key={index} className="grid items-center gap-2 py-2 sm:grid-cols-[1fr_8rem_auto]">
                                <input type="hidden" name={`uses[${index}][product_id]`} value={use.productId} />
                                <div className="min-w-0">
                                    <p className="font-semibold">{productLabel(product)}</p>
                                    <p className="text-xs text-ink-soft">Quedan {stockLabel(product)}</p>
                                    <Select
                                        aria-label={`Quién usó ${productLabel(product)}`}
                                        name={use.stylistId ? `uses[${index}][stylist_id]` : undefined}
                                        value={String(use.stylistId)}
                                        onChange={(event) =>
                                            onChange(
                                                value.map((item, i) =>
                                                    i === index
                                                        ? { ...item, stylistId: Number(event.target.value) }
                                                        : item,
                                                ),
                                            )
                                        }
                                        className="mt-1"
                                    >
                                        <option value="0">Quien hizo el servicio</option>
                                        {stylists.map((stylist) => (
                                            <option key={stylist.id} value={stylist.id}>
                                                {stylist.name}
                                            </option>
                                        ))}
                                    </Select>
                                </div>
                                <div className="flex min-w-0 items-center gap-2">
                                    <Input
                                        aria-label={`Cantidad de ${productLabel(product)}`}
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.5"
                                        name={`uses[${index}][quantity]`}
                                        value={use.quantity}
                                        onChange={(event) => update(index, event.target.value)}
                                        placeholder="0"
                                        className="min-w-0"
                                        required
                                    />
                                    <span className="text-sm text-ink-soft">{product.unit}</span>
                                </div>
                                <button
                                    type="button"
                                    className="justify-self-end p-2 text-ink-soft hover:text-ink"
                                    aria-label={`Quitar ${productLabel(product)}`}
                                    onClick={() => onChange(value.filter((_, i) => i !== index))}
                                >
                                    <Trash2 className="size-4" aria-hidden />
                                </button>
                            </li>
                        );
                    })}
                </ul>
            )}

            <div className="relative">
                <Search
                    className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-soft"
                    aria-hidden
                />
                <Input
                    className="pl-9"
                    autoComplete="off"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                    placeholder="Buscar producto por marca o tono (7.1, Igora…)"
                    aria-label="Buscar producto usado"
                />
                {matches.length > 0 && (
                    <ul className="absolute inset-x-0 top-full z-20 mt-1 max-h-72 overflow-y-auto border border-ink/25 bg-paper shadow-lg">
                        {matches.map((product) => (
                            <li key={product.id}>
                                <button
                                    type="button"
                                    onClick={() => add(product)}
                                    className="flex min-h-11 w-full items-center justify-between gap-3 px-3 py-2 text-left hover:bg-linen"
                                >
                                    <span className="flex items-center gap-2 font-semibold">
                                        <Plus className="size-4 shrink-0" aria-hidden />
                                        {productLabel(product)}
                                    </span>
                                    <span
                                        className={`shrink-0 text-xs ${Number(product.stock) <= Number(product.min_stock) ? 'font-semibold text-thread-dark' : 'text-ink-soft'}`}
                                    >
                                        {stockLabel(product)}
                                    </span>
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
            {value.length > 0 && (
                <p className="mt-2 text-xs text-ink-soft">
                    Se descuenta del stock al guardar:{' '}
                    {value
                        .map((use) => {
                            const product = byId.get(use.productId);

                            return product ? quantity(Number(use.quantity) || 0, product.unit) : '';
                        })
                        .join(' + ')}
                </p>
            )}
            {error && <p className="mt-1 text-xs font-semibold text-thread-dark">{error}</p>}
        </div>
    );
}
