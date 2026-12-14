import { useState } from 'react';
import { Form, Link } from '@inertiajs/react';
import { Camera, Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, EmptyState, Input, List, PageHeader, Thumb, useConfirm, type Column } from '@/components/ui';
import { useAsset, money } from '@/lib/format';
import type { Product } from '@/types';

type SectionFilter = 'all' | 'apparel' | 'toys';

const sectionOf = (product: Product): 'apparel' | 'toys' => (product.section === 'toys' ? 'toys' : 'apparel');

function variantsSummary(product: Product): string {
    if (sectionOf(product) === 'toys') {
        if (product.variants.length === 0) {
            return 'Sin stock';
        }
        if (product.variants.length === 1 && product.variants[0].size === 'Único') {
            return 'Unidad única';
        }

        return product.variants.map((variant) => variant.size).join(' · ');
    }

    return product.variants.map((variant) => variant.size).join(' · ');
}

export default function Index({ products, section }: { products: Product[]; section?: string }) {
    const asset = useAsset();
    const [query, setQuery] = useState('');
    const [tab, setTab] = useState<SectionFilter>(() =>
        section === 'toys' || section === 'apparel' ? section : 'all',
    );
    const confirmDestroy = useConfirm('¿Eliminar este producto? Los pedidos ya hechos conservan su información.');
    const search = query.trim().toLowerCase();
    const counts = {
        all: products.length,
        apparel: products.filter((product) => sectionOf(product) === 'apparel').length,
        toys: products.filter((product) => sectionOf(product) === 'toys').length,
    };
    const shown = products.filter(
        (product) =>
            (tab === 'all' || sectionOf(product) === tab) &&
            (product.name.toLowerCase().includes(search) ||
                (product.category?.name ?? '').toLowerCase().includes(search)),
    );
    const targetSection = tab === 'toys' ? 'toys' : 'apparel';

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
                    <span className="block truncate text-xs font-normal text-ink-soft">{variantsSummary(product)}</span>
                </>
            ),
        },
        {
            label: 'Categoría',
            cell: (product) => (
                <>
                    {product.category?.name ?? '—'}
                    {tab === 'all' && sectionOf(product) === 'toys' && (
                        <span className="ml-1.5 inline-block align-middle">
                            <Badge tone="ochre">Juguetes</Badge>
                        </span>
                    )}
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
                description="Ropa y juguetes diminutos a la venta. Cada producto tiene su stock, variantes y fotos."
                actions={
                    <>
                        <Button
                            variant="primary"
                            href={targetSection === 'toys' ? '/products/capture?section=toys' : '/products/capture'}
                        >
                            <Camera className="size-4" aria-hidden />
                            {targetSection === 'toys' ? 'Capturar juguete' : 'Desde el celular'}
                        </Button>
                        <Button href={targetSection === 'toys' ? '/products/create?section=toys' : '/products/create'}>
                            <Plus className="size-4" aria-hidden />
                            {targetSection === 'toys' ? 'Nuevo juguete' : 'Nuevo producto'}
                        </Button>
                    </>
                }
            />

            <div className="mb-4 flex flex-wrap gap-2" role="tablist" aria-label="Filtrar por sección">
                {(
                    [
                        ['all', `Todos (${counts.all})`],
                        ['apparel', `Ropa (${counts.apparel})`],
                        ['toys', `Juguetes (${counts.toys})`],
                    ] as const
                ).map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        role="tab"
                        aria-selected={tab === key}
                        onClick={() => setTab(key)}
                        className={`border px-3.5 py-2 text-sm font-semibold transition-colors ${
                            tab === key
                                ? 'border-denim bg-denim text-paper'
                                : 'border-ink/20 bg-paper text-ink hover:border-ink'
                        }`}
                    >
                        {label}
                    </button>
                ))}
            </div>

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
                    {shown.length} de {tab === 'all' ? products.length : counts[tab]}
                </span>
            </div>

            {shown.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState
                        title={
                            products.length === 0
                                ? 'Sube tu primer producto'
                                : tab === 'toys' && counts.toys === 0
                                  ? 'Todavía no hay juguetes cargados'
                                  : 'Sin coincidencias'
                        }
                        hint={
                            products.length === 0
                                ? 'Con fotos y stock ya aparece en la vitrina.'
                                : tab === 'toys' && counts.toys === 0
                                  ? 'Sube el primer juguete diminuto desde el celular o con el formulario.'
                                  : 'Prueba con otro nombre.'
                        }
                    >
                        {(products.length === 0 || (tab === 'toys' && counts.toys === 0)) && (
                            <Button
                                variant="primary"
                                href={targetSection === 'toys' ? '/products/create?section=toys' : '/products/create'}
                            >
                                {targetSection === 'toys' ? 'Crear juguete' : 'Crear producto'}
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
