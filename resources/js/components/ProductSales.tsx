import { Plus, Search, Trash2 } from 'lucide-react';
import { useMemo, useState } from 'react';
import { Input, Select } from '@/components/ui';
import { money } from '@/lib/format';
import { fold, productLabel, stockLabel } from '@/lib/salon';
import type { SalonProduct, SalonStylist } from '@/types';

/** Un producto que la clienta se lleva: cuántos tubos y, si cambió, a cuánto. */
export type ProductSale = { productId: number; packages: string; price: string; stylistId: number };

/** Lo que suman los productos vendidos, con el precio de lista donde no se cambió. */
export function salesTotal(sales: ProductSale[], products: SalonProduct[]): number {
    const byId = new Map(products.map((product) => [product.id, product]));

    return sales.reduce((sum, sale) => {
        const price = sale.price ? Number(sale.price) : Number(byId.get(sale.productId)?.package_price ?? 0);

        return sum + (Number(sale.packages) || 0) * price;
    }, 0);
}

/**
 * Lo que la clienta se lleva del estante. Solo ofrece lo que está marcado para
 * la venta. Si se anota quién lo vendió, gana la comisión del producto.
 */
export default function ProductSales({
    stylists,
    products,
    value,
    onChange,
    error,
}: {
    stylists: SalonStylist[];
    products: SalonProduct[];
    value: ProductSale[];
    onChange: (sales: ProductSale[]) => void;
    error?: string;
}) {
    const [search, setSearch] = useState('');
    const sellable = useMemo(() => products.filter((product) => product.sellable), [products]);
    const byId = useMemo(() => new Map(sellable.map((product) => [product.id, product])), [sellable]);

    const matches = useMemo(() => {
        const needle = fold(search.trim());
        if (needle === '') {
            return [];
        }

        return sellable.filter((product) => fold(productLabel(product)).includes(needle)).slice(0, 8);
    }, [sellable, search]);

    if (sellable.length === 0) {
        return null;
    }

    function update(index: number, patch: Partial<ProductSale>) {
        onChange(value.map((sale, i) => (i === index ? { ...sale, ...patch } : sale)));
    }

    return (
        <div>
            <p className="mb-2 text-sm font-semibold">Productos que se lleva</p>

            {value.length > 0 && (
                <ul className="mb-3 divide-y divide-ink/10 border-y border-ink/15">
                    {value.map((sale, index) => {
                        const product = byId.get(sale.productId);
                        if (!product) {
                            return null;
                        }

                        return (
                            <li key={index} className="grid items-center gap-2 py-2 sm:grid-cols-[1fr_6rem_7rem_auto]">
                                <input type="hidden" name={`sales[${index}][product_id]`} value={sale.productId} />
                                <div className="min-w-0">
                                    <p className="font-semibold">{productLabel(product)}</p>
                                    <p className="text-xs text-ink-soft">Quedan {stockLabel(product)}</p>
                                    <Select
                                        aria-label={`Quién vendió ${productLabel(product)}`}
                                        name={sale.stylistId ? `sales[${index}][stylist_id]` : undefined}
                                        value={String(sale.stylistId)}
                                        onChange={(event) => update(index, { stylistId: Number(event.target.value) })}
                                        className="mt-1"
                                    >
                                        <option value="0">Sin comisión por venta</option>
                                        {stylists.map((stylist) => (
                                            <option key={stylist.id} value={stylist.id}>
                                                Vendió {stylist.name}
                                            </option>
                                        ))}
                                    </Select>
                                </div>
                                <Input
                                    aria-label={`Tubos de ${productLabel(product)}`}
                                    type="number"
                                    inputMode="numeric"
                                    min="1"
                                    step="1"
                                    name={`sales[${index}][packages]`}
                                    value={sale.packages}
                                    onChange={(event) => update(index, { packages: event.target.value })}
                                    className="min-w-0"
                                    required
                                />
                                <Input
                                    aria-label={`Precio del tubo de ${productLabel(product)}`}
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    name={sale.price ? `sales[${index}][price]` : undefined}
                                    value={sale.price}
                                    onChange={(event) => update(index, { price: event.target.value })}
                                    placeholder={product.package_price}
                                    className="min-w-0"
                                />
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
                    placeholder="Buscar producto para vender"
                    aria-label="Buscar producto para vender"
                />
                {matches.length > 0 && (
                    <ul className="absolute inset-x-0 top-full z-20 mt-1 max-h-72 overflow-y-auto border border-ink/25 bg-paper shadow-lg">
                        {matches.map((product) => (
                            <li key={product.id}>
                                <button
                                    type="button"
                                    onClick={() => {
                                        onChange([
                                            ...value,
                                            { productId: product.id, packages: '1', price: '', stylistId: 0 },
                                        ]);
                                        setSearch('');
                                    }}
                                    className="flex min-h-11 w-full items-center justify-between gap-3 px-3 py-2 text-left hover:bg-linen"
                                >
                                    <span className="flex items-center gap-2 font-semibold">
                                        <Plus className="size-4 shrink-0" aria-hidden />
                                        {productLabel(product)}
                                    </span>
                                    <span className="shrink-0 text-xs text-ink-soft">
                                        {money(product.package_price)} · {stockLabel(product)}
                                    </span>
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
            </div>
            {value.length > 0 && (
                <p className="mt-2 text-xs text-ink-soft">Productos: {money(salesTotal(value, sellable))}</p>
            )}
            {error && <p className="mt-1 text-xs font-semibold text-thread-dark">{error}</p>}
        </div>
    );
}
