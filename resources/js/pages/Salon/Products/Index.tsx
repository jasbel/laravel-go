import { Link, router } from '@inertiajs/react';
import { PackagePlus, Plus, Search } from 'lucide-react';
import { useMemo, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { EntryForm, ProductForm } from '@/components/SalonStockForms';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Stat } from '@/components/ui';
import { money } from '@/lib/format';
import { fold, productLabel, quantity, stockLabel } from '@/lib/salon';
import type { SalonMethod, SalonProduct, SalonUsageRow } from '@/types';

type Props = {
    products: SalonProduct[];
    methods: SalonMethod[];
    cashier: boolean;
    /** Dirección de la foto de cada producto que la tiene. */
    photos: Record<number, string>;
    /** Lo que vale el stock a costo. La cajera no lo recibe. */
    stockValue?: string;
    /** Consumo por especialista del período; solo para la administradora. */
    usage?: SalonUsageRow[];
    from?: string;
    to?: string;
};

export default function Index({ products, methods, cashier, photos, stockValue, usage, from, to }: Props) {
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(false);
    const [receiving, setReceiving] = useState<number | null>(null);

    const active = products.filter((product) => product.active);
    const low = active.filter((product) => Number(product.stock) <= Number(product.min_stock));
    const shown = useMemo(() => {
        const needle = fold(search.trim());

        return needle === '' ? products : products.filter((product) => fold(productLabel(product)).includes(needle));
    }, [products, search]);

    function goTo(nextFrom: string, nextTo: string) {
        router.get('/salon/products', { from: nextFrom, to: nextTo }, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout title="Inventario">
            <PageHeader
                title="Inventario"
                description="Cuánto queda de cada producto. Se descuenta solo al anotar lo usado en una atención."
                actions={
                    !cashier && (
                        <Button variant="primary" onClick={() => setCreating((current) => !current)}>
                            <Plus className="size-4" aria-hidden />
                            Nuevo producto
                        </Button>
                    )
                }
            />

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-3">
                <Stat label="Productos" value={String(active.length)} />
                <Stat label="Por acabarse" value={String(low.length)} />
                {stockValue !== undefined && <Stat label="Valor del stock" value={money(stockValue)} />}
            </div>

            {creating && (
                <Card title="Nuevo producto" className="mb-6">
                    <ProductForm onDone={() => setCreating(false)} />
                </Card>
            )}

            <div className="relative mb-4">
                <Search
                    className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-soft"
                    aria-hidden
                />
                <Input
                    className="pl-9"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                    placeholder="Buscar por marca o tono"
                    aria-label="Buscar producto"
                />
            </div>

            {shown.length === 0 ? (
                <Card>
                    <EmptyState
                        title={products.length === 0 ? 'Todavía no hay productos' : 'Ningún producto coincide'}
                        hint={
                            products.length === 0
                                ? 'Carga cada producto con su marca y cuántos envases hay hoy.'
                                : 'Prueba con la marca o el número del tono.'
                        }
                    />
                </Card>
            ) : (
                <ul className="space-y-3">
                    {shown.map((product) => {
                        const isLow = Number(product.stock) <= Number(product.min_stock);
                        const negative = Number(product.stock) < 0;

                        return (
                            <li key={product.id} className="border border-ink/15 bg-paper p-4">
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <Link href={`/salon/products/${product.id}`} className="min-w-0 hover:underline">
                                        {photos[product.id] && (
                                            <img
                                                src={photos[product.id]}
                                                alt=""
                                                className="mb-2 size-16 object-cover"
                                            />
                                        )}
                                        <p className="font-semibold">{productLabel(product)}</p>
                                        <p className="mt-0.5 text-sm text-ink-soft">
                                            Envase de {Number(product.package_size)} {product.unit}
                                            {product.sellable && Number(product.package_price) > 0
                                                ? ` · se vende a ${money(product.package_price)}`
                                                : ''}
                                        </p>
                                    </Link>
                                    <div className="flex items-center gap-2">
                                        {!product.active && <Badge tone="ink">Inactivo</Badge>}
                                        {negative ? (
                                            <Badge tone="thread">Revisar conteo</Badge>
                                        ) : (
                                            isLow && product.active && <Badge tone="ochre">Por acabarse</Badge>
                                        )}
                                        <span
                                            className={`font-display text-lg font-bold tabular-nums ${negative ? 'text-thread-dark' : ''}`}
                                        >
                                            {stockLabel(product)}
                                        </span>
                                    </div>
                                </div>

                                {receiving === product.id ? (
                                    <div className="mt-4 border-t border-ink/10 pt-4">
                                        <EntryForm
                                            product={product}
                                            methods={methods}
                                            onDone={() => setReceiving(null)}
                                        />
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            className="mt-2"
                                            onClick={() => setReceiving(null)}
                                        >
                                            Cancelar
                                        </Button>
                                    </div>
                                ) : (
                                    <Button size="sm" className="mt-3" onClick={() => setReceiving(product.id)}>
                                        <PackagePlus className="size-4" aria-hidden />
                                        Llegó mercadería
                                    </Button>
                                )}
                            </li>
                        );
                    })}
                </ul>
            )}

            {usage && from && to && (
                <Card title="Quién gastó qué" className="mt-6">
                    <div className="mb-4 flex flex-wrap items-end gap-3">
                        <Field label="Desde">
                            <Input type="date" value={from} onChange={(event) => goTo(event.target.value, to)} />
                        </Field>
                        <Field label="Hasta">
                            <Input type="date" value={to} onChange={(event) => goTo(from, event.target.value)} />
                        </Field>
                    </div>
                    {usage.length === 0 ? (
                        <p className="text-sm text-ink-soft">No se anotó producto usado en el período.</p>
                    ) : (
                        <ul className="divide-y divide-ink/10 text-sm">
                            {usage.map((row) => (
                                <li key={`${row.stylist}-${row.product}`} className="flex justify-between gap-3 py-2">
                                    <span>
                                        <span className="font-semibold">{row.stylist}</span>
                                        <span className="block text-ink-soft">{row.product}</span>
                                    </span>
                                    <span className="text-right tabular-nums">
                                        {quantity(Number(row.used), row.unit)}
                                        {Number(row.excess) > 0 && (
                                            <span className="block font-semibold text-thread-dark">
                                                {quantity(Number(row.excess), row.unit)} de más ·{' '}
                                                {money(row.excess_cost)}
                                            </span>
                                        )}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            )}
        </AppLayout>
    );
}
