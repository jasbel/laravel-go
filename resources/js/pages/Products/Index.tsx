import { useState } from 'react';
import { Form, Link, router, usePage } from '@inertiajs/react';
import { Camera, Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    EmptyState,
    Input,
    List,
    PageHeader,
    Select,
    Thumb,
    useConfirm,
    type Column,
} from '@/components/ui';
import { money, productCondition, useAsset } from '@/lib/format';
import type { MainStoreSection, Product, Shop } from '@/types';

type SectionFilter = 'all' | MainStoreSection;

const sectionOf = (product: Product): MainStoreSection =>
    product.section === 'toys' ? 'toys' : product.section === 'bazar' ? 'bazar' : 'apparel';

const isUnit = (section: MainStoreSection): boolean => section === 'toys' || section === 'bazar';

function variantsSummary(product: Product): string {
    const section = sectionOf(product);
    if (isUnit(section)) {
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

export default function Index({
    products,
    section,
    shops = [],
    shop = '',
}: {
    products: Product[];
    section?: string;
    shops?: Shop[];
    shop?: string;
}) {
    const asset = useAsset();
    const { props } = usePage();
    const scope = props.auth.user?.admin_scope ?? 'all';
    const lockedSection: MainStoreSection | null = scope === 'bazar' ? 'bazar' : scope === 'toys' ? 'toys' : null;
    const [query, setQuery] = useState('');
    const [tab, setTab] = useState<SectionFilter>(() => {
        if (lockedSection) {
            return lockedSection;
        }

        return section === 'toys' || section === 'bazar' || section === 'apparel' ? section : 'all';
    });
    const confirmDestroy = useConfirm('¿Eliminar este producto? Los pedidos ya hechos conservan su información.');
    const search = query.trim().toLowerCase();
    const counts = {
        all: products.length,
        apparel: products.filter((product) => sectionOf(product) === 'apparel').length,
        toys: products.filter((product) => sectionOf(product) === 'toys').length,
        bazar: products.filter((product) => sectionOf(product) === 'bazar').length,
    };
    const shown = products.filter(
        (product) =>
            (tab === 'all' || sectionOf(product) === tab) &&
            (product.name.toLowerCase().includes(search) ||
                (product.category?.name ?? '').toLowerCase().includes(search)),
    );
    const targetSection: MainStoreSection =
        lockedSection ?? (tab === 'toys' ? 'toys' : tab === 'bazar' ? 'bazar' : 'apparel');
    const captureHref =
        targetSection === 'apparel' ? '/products/capture' : `/products/capture?section=${targetSection}`;
    const createHref = targetSection === 'apparel' ? '/products/create' : `/products/create?section=${targetSection}`;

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
            cell: (product) => {
                const productSection = sectionOf(product);
                const cond = product.condition ? productCondition[product.condition] : null;

                return (
                    <>
                        {product.category?.name ?? '—'}
                        {product.shop && (
                            <span className="ml-1.5 inline-block align-middle">
                                <Badge tone="denim">{product.shop.name}</Badge>
                            </span>
                        )}
                        {tab === 'all' && productSection === 'toys' && (
                            <span className="ml-1.5 inline-block align-middle">
                                <Badge tone="ochre">Juguetes</Badge>
                            </span>
                        )}
                        {tab === 'all' && productSection === 'bazar' && (
                            <span className="ml-1.5 inline-block align-middle">
                                <Badge tone="moss">Bazar USA</Badge>
                            </span>
                        )}
                        {productSection === 'bazar' && cond && (
                            <span className="ml-1.5 inline-block align-middle">
                                <Badge tone={cond.tone}>{cond.label}</Badge>
                            </span>
                        )}
                        <span className="md:hidden"> · {stockNote(product)}</span>
                    </>
                );
            },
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
        <AppLayout
            title={lockedSection === 'bazar' ? 'Bazar USA' : lockedSection === 'toys' ? 'Juguetes' : 'Productos'}
        >
            <PageHeader
                title={lockedSection === 'bazar' ? 'Bazar USA' : lockedSection === 'toys' ? 'Juguetes' : 'Productos'}
                description={
                    lockedSection === 'bazar'
                        ? 'Productos variados traídos de USA, nuevos y usados. Cada uno con su estado, stock y fotos.'
                        : lockedSection === 'toys'
                          ? 'Juguetes diminutos a la venta por unidad.'
                          : 'Ropa, juguetes diminutos y Bazar USA a la venta. Cada producto tiene su stock, variantes y fotos.'
                }
                actions={
                    <>
                        <Button variant="primary" href={captureHref}>
                            <Camera className="size-4" aria-hidden />
                            {targetSection === 'toys'
                                ? 'Capturar juguete'
                                : targetSection === 'bazar'
                                  ? 'Capturar producto'
                                  : 'Desde el celular'}
                        </Button>
                        <Button href={createHref}>
                            <Plus className="size-4" aria-hidden />
                            {targetSection === 'toys' ? 'Nuevo juguete' : 'Nuevo producto'}
                        </Button>
                    </>
                }
            />

            {shops.length > 0 && (
                <div className="mb-4 max-w-xs">
                    <Select
                        aria-label="Filtrar por marca"
                        value={shop}
                        onChange={(event) => {
                            const query = new URLSearchParams(window.location.search);
                            if (event.target.value) {
                                query.set('shop', event.target.value);
                            } else {
                                query.delete('shop');
                            }
                            router.get(`/products${query.size > 0 ? `?${query}` : ''}`, {}, { preserveScroll: true });
                        }}
                    >
                        <option value="">Todas las marcas</option>
                        <option value="none">Solo la tienda general</option>
                        {shops.map((item) => (
                            <option key={item.id} value={item.id}>
                                {item.name}
                            </option>
                        ))}
                    </Select>
                </div>
            )}

            {!lockedSection && (
                <div className="mb-4 flex flex-wrap gap-2" role="tablist" aria-label="Filtrar por sección">
                    {(
                        [
                            ['all', `Todos (${counts.all})`],
                            ['apparel', `Ropa (${counts.apparel})`],
                            ['toys', `Juguetes (${counts.toys})`],
                            ['bazar', `Bazar USA (${counts.bazar})`],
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
            )}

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
                                  : tab === 'bazar' && counts.bazar === 0
                                    ? 'Todavía no hay productos en Bazar USA'
                                    : 'Sin coincidencias'
                        }
                        hint={
                            products.length === 0
                                ? 'Con fotos y stock ya aparece en la vitrina.'
                                : tab === 'toys' && counts.toys === 0
                                  ? 'Sube el primer juguete diminuto desde el celular o con el formulario.'
                                  : tab === 'bazar' && counts.bazar === 0
                                    ? 'Sube el primer producto de Bazar USA desde el celular o con el formulario.'
                                    : 'Prueba con otro nombre.'
                        }
                    >
                        {(products.length === 0 ||
                            (tab === 'toys' && counts.toys === 0) ||
                            (tab === 'bazar' && counts.bazar === 0)) && (
                            <Button variant="primary" href={createHref}>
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
