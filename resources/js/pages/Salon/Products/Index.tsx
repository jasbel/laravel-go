import { Link } from '@inertiajs/react';
import { PackagePlus, Plus, Search } from 'lucide-react';
import { useMemo, useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { EntryForm, ProductForm } from '@/components/SalonStockForms';
import { Badge, Button, Card, EmptyState, Input, PageHeader, Stat } from '@/components/ui';
import { money } from '@/lib/format';
import { fold, productLabel, stockLabel } from '@/lib/salon';
import type { SalonMethod, SalonProduct } from '@/types';

type Props = {
    products: SalonProduct[];
    methods: SalonMethod[];
    cashier: boolean;
    /** Lo que vale el stock a costo. La cajera no lo recibe. */
    stockValue?: string;
};

export default function Index({ products, methods, cashier, stockValue }: Props) {
    const [search, setSearch] = useState('');
    const [creating, setCreating] = useState(false);
    const [receiving, setReceiving] = useState<number | null>(null);

    const active = products.filter((product) => product.active);
    const low = active.filter((product) => Number(product.stock) <= Number(product.min_stock));
    const shown = useMemo(() => {
        const needle = fold(search.trim());

        return needle === '' ? products : products.filter((product) => fold(productLabel(product)).includes(needle));
    }, [products, search]);

    return (
        <AppLayout title="Inventario">
            <PageHeader
                title="Inventario de tintes"
                description="Cuánto queda de cada tinte. Se descuenta solo al anotar el tinte usado en una atención."
                actions={
                    !cashier && (
                        <Button variant="primary" onClick={() => setCreating((current) => !current)}>
                            <Plus className="size-4" aria-hidden />
                            Nuevo tinte
                        </Button>
                    )
                }
            />

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-3">
                <Stat label="Tintes" value={String(active.length)} />
                <Stat label="Por acabarse" value={String(low.length)} />
                {stockValue !== undefined && <Stat label="Valor del stock" value={money(stockValue)} />}
            </div>

            {creating && (
                <Card title="Nuevo tinte" className="mb-6">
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
                    aria-label="Buscar tinte"
                />
            </div>

            {shown.length === 0 ? (
                <Card>
                    <EmptyState
                        title={products.length === 0 ? 'Todavía no hay tintes' : 'Ningún tinte coincide'}
                        hint={
                            products.length === 0
                                ? 'Carga cada tinte con su marca, tono y cuántos tubos hay hoy.'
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
                                        <p className="font-semibold">{productLabel(product)}</p>
                                        <p className="mt-0.5 text-sm text-ink-soft">
                                            Tubo de {Number(product.package_size)} {product.unit}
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
                                        Llegaron tubos
                                    </Button>
                                )}
                            </li>
                        );
                    })}
                </ul>
            )}
        </AppLayout>
    );
}
