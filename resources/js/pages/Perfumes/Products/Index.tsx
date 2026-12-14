import { Form, Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, EmptyState, List, PageHeader, Thumb, useConfirm, type Column } from '@/components/ui';
import { money, useAsset } from '@/lib/format';
import type { Product } from '@/types';

export default function Index({ products }: { products: Product[] }) {
    const asset = useAsset();
    const confirmDestroy = useConfirm('¿Eliminar este perfume? No se puede deshacer.');

    const columns: Column<Product>[] = [
        {
            label: '',
            slot: 'media',
            className: 'w-14',
            cell: (product) => (
                <Thumb src={asset(product.images?.[0]?.path)} alt={product.name} className="size-14 md:size-12" />
            ),
        },
        {
            label: 'Perfume',
            slot: 'title',
            cell: (product) => (
                <>
                    <Link
                        href={`/perfumes/products/${product.id}/edit`}
                        className="font-semibold text-ink underline-offset-4 hover:text-thread-dark hover:underline"
                    >
                        {product.name}
                    </Link>
                    <span className="block text-xs text-ink-soft">
                        {[product.brand, product.volume ?? product.variants?.[0]?.size, product.category?.name]
                            .filter(Boolean)
                            .join(' · ')}
                    </span>
                </>
            ),
        },
        {
            label: 'Ofrecido',
            slot: 'amount',
            className: 'tabular-nums',
            cell: (product) => (
                <span>
                    {money(product.price)}
                    {product.catalog_price && Number(product.catalog_price) > Number(product.price) && (
                        <span className="block text-xs font-normal text-ink-soft line-through">
                            Cat. {money(product.catalog_price)}
                        </span>
                    )}
                </span>
            ),
        },
        {
            label: 'Costo / Piso',
            className: 'tabular-nums text-xs',
            cell: (product) => {
                const cost = product.cost_price ? Number(product.cost_price) : null;
                const profit = cost !== null ? Number(product.price) - cost : null;

                return (
                    <span className="block space-y-0.5">
                        <span className="block">
                            Costo: <strong>{cost !== null ? money(cost) : '—'}</strong>
                            {profit !== null && (
                                <span className={profit >= 0 ? ' text-moss' : ' text-thread-dark'}>
                                    {' '}
                                    (gan. {money(profit)})
                                </span>
                            )}
                        </span>
                        <span className="block text-ink-soft">
                            Piso: {product.min_price ? money(product.min_price) : 'Manual'}
                            {product.auto_approve_offers && product.min_price ? ' · Auto' : ''}
                        </span>
                    </span>
                );
            },
        },
        {
            label: 'Stock',
            slot: 'badge',
            className: 'tabular-nums',
            cell: (product) => {
                const stock = (product.variants ?? []).reduce((sum, v) => sum + v.stock, 0);

                return (
                    <span className="flex flex-wrap justify-end gap-1">
                        {!product.active && <Badge tone="ink">Oculto</Badge>}
                        {stock > 0 ? (
                            <Badge tone="moss">{stock} u.</Badge>
                        ) : product.on_order ? (
                            <Badge tone="ochre">Por pedido</Badge>
                        ) : (
                            <Badge tone="ink">Agotado</Badge>
                        )}
                    </span>
                );
            },
        },
        {
            label: '',
            slot: 'actions',
            className: 'text-right',
            cell: (product) => (
                <div className="flex items-center justify-end gap-2">
                    <Button href={`/perfumes/products/${product.id}/edit`} size="sm">
                        Editar
                    </Button>
                    <Form action={`/perfumes/products/${product.id}`} method="delete" onBefore={confirmDestroy}>
                        {({ processing }) => (
                            <Button type="submit" size="sm" variant="danger" disabled={processing}>
                                Eliminar
                            </Button>
                        )}
                    </Form>
                </div>
            ),
        },
    ];

    return (
        <AppLayout title="Perfumes">
            <PageHeader
                title="Perfumes y productos"
                description="Registra el precio de catálogo, tu precio ofrecido, el costo real y hasta cuánto puedes rebajar."
                actions={
                    <Button href="/perfumes/products/create" variant="primary">
                        <Plus className="size-4" aria-hidden />
                        Nuevo perfume
                    </Button>
                }
            />

            {products.length === 0 ? (
                <div className="border border-dashed border-ink/30 bg-paper">
                    <EmptyState
                        title="Todavía no cargaste perfumes"
                        hint="Primero crea al menos una categoría (ej. Perfumes Mujer) y luego carga tus productos de Yanbal y otras marcas."
                    >
                        <div className="mt-3 flex flex-wrap justify-center gap-2">
                            <Button href="/perfumes/products/create" variant="primary">
                                Cargar primer perfume
                            </Button>
                            <Button href="/perfumes/categories">Ver categorías</Button>
                        </div>
                    </EmptyState>
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={products} columns={columns} itemKey={(product) => product.id} />
                </div>
            )}
        </AppLayout>
    );
}
