import { useState } from 'react';
import { Form, Link } from '@inertiajs/react';
import { Camera, Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, EmptyState, Input, List, PageHeader, Thumb, useConfirm, type Column } from '@/components/ui';
import { useAsset, money } from '@/lib/format';
import type { Product } from '@/types';

export default function Index({ products }: { products: Product[] }) {
    const asset = useAsset();
    const [query, setQuery] = useState('');
    const confirmDestroy = useConfirm('¿Eliminar este producto? Los pedidos ya hechos conservan su información.');
    const search = query.trim().toLowerCase();
    const shown = products.filter(
        (product) =>
            product.name.toLowerCase().includes(search) ||
            (product.category?.name ?? '').toLowerCase().includes(search),
    );

    const columns: Column<Product>[] = [
        {
            label: '',
            slot: 'media',
            className: 'w-16',
            cell: (product) => (
                <Thumb src={asset(product.images[0]?.path)} alt={product.name} className="size-14 md:size-12" />
            ),
        },
        {
            label: 'Producto',
            slot: 'title',
            cell: (product) => (
                <>
                    {product.status === 'draft' ? (
                        <Link
                            href={`/products/capture?product=${product.id}`}
                            className="block font-semibold text-ink-soft underline-offset-4 hover:underline md:truncate"
                        >
                            {product.name === 'Borrador' ? 'Sin nombre' : product.name}
                        </Link>
                    ) : (
                        <Link
                            href={`/products/${product.id}/edit`}
                            className="block font-semibold underline-offset-4 hover:underline md:truncate"
                        >
                            {product.name}
                        </Link>
                    )}
                    <span className="block truncate text-xs font-normal text-ink-soft">
                        {product.variants.map((variant) => variant.size).join(' · ')}
                    </span>
                </>
            ),
        },
        {
            label: 'Categoría',
            cell: (product) => (
                <>
                    {product.category?.name ?? '—'}
                    <span className="md:hidden"> · {stockNote(product)}</span>
                </>
            ),
        },
        { label: 'Precio', slot: 'amount', className: 'tabular-nums', cell: (product) => money(product.price) },
        { label: 'Stock', slot: 'none', className: 'tabular-nums', cell: stockCell },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (product) =>
                product.status === 'draft' ? (
                    <Badge tone="ochre">Borrador</Badge>
                ) : (
                    <div className="flex flex-wrap gap-1.5">
                        <Badge tone={product.active ? 'moss' : 'ink'}>{product.active ? 'Publicado' : 'Oculto'}</Badge>
                        {product.on_order && <Badge tone="ochre">Por encargo</Badge>}
                    </div>
                ),
        },
        {
            label: '',
            slot: 'actions',
            className: 'whitespace-nowrap text-right',
            cell: (product) => (
                <div className="flex flex-wrap items-center gap-2 md:justify-end">
                    {product.status === 'draft' && (
                        <Button size="sm" variant="primary" href={`/products/capture?product=${product.id}`}>
                            Continuar
                        </Button>
                    )}
                    <Button size="sm" href={`/products/${product.id}/edit`}>
                        Editar
                    </Button>
                    <Form action={`/products/${product.id}`} method="delete" onBefore={confirmDestroy}>
                        {({ processing }) => (
                            <Button size="sm" variant="danger" type="submit" disabled={processing}>
                                Eliminar
                            </Button>
                        )}
                    </Form>
                </div>
            ),
        },
    ];

    return (
        <AppLayout title="Productos">
            <PageHeader
                title="Productos"
                description="Camisas y poleras a la venta. Cada producto tiene sus tallas, su stock y sus fotos."
                actions={
                    <>
                        <Button variant="primary" href="/products/capture">
                            <Camera className="size-4" aria-hidden />
                            Desde el celular
                        </Button>
                        <Button href="/products/create">
                            <Plus className="size-4" aria-hidden />
                            Nuevo producto
                        </Button>
                    </>
                }
            />

            <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <Input
                    type="search"
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    placeholder="Buscar por nombre o categoría…"
                    aria-label="Buscar productos"
                    className="sm:max-w-xs"
                />
                <span className="text-sm text-ink-soft">
                    {shown.length} de {products.length}
                </span>
            </div>

            {shown.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState
                        title={products.length === 0 ? 'Sube tu primer producto' : 'Sin coincidencias'}
                        hint={
                            products.length === 0
                                ? 'Con fotos y tallas ya aparece en la vitrina.'
                                : 'Prueba con otro nombre.'
                        }
                    >
                        {products.length === 0 && (
                            <Button variant="primary" href="/products/create">
                                Crear producto
                            </Button>
                        )}
                    </EmptyState>
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={shown} columns={columns} itemKey={(product) => product.id} />
                </div>
            )}
        </AppLayout>
    );
}

function stock(product: Product): number {
    return product.variants.reduce((sum, variant) => sum + variant.stock, 0);
}

function stockCell(product: Product) {
    const total = stock(product);

    return (
        <>
            <span className={total === 0 ? 'font-semibold text-thread-dark' : ''}>{total}</span>
            {total > 0 && total < 6 && <span className="ml-1.5 text-xs font-semibold text-ochre">bajo</span>}
        </>
    );
}

/** El stock en una línea, que es como cabe en la tarjeta del celular. */
function stockNote(product: Product): string {
    const total = stock(product);

    if (total === 0) {
        return 'sin stock';
    }

    return total < 6 ? `${total} en stock, bajo` : `${total} en stock`;
}
