import { useState } from 'react';
import { Form, Link } from '@inertiajs/react';
import { Camera, Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Cell, EmptyState, Input, PageHeader, Row, Table, Thumb, useConfirm } from '@/components/ui';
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
                    className="max-w-xs"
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
                    <Table head={['Producto', 'Categoría', 'Precio', 'Stock', 'Estado', '']}>
                        {shown.map((product) => {
                            const stock = product.variants.reduce((sum, variant) => sum + variant.stock, 0);

                            return (
                                <Row key={product.id}>
                                    <Cell>
                                        <div className="flex items-center gap-3">
                                            <Thumb
                                                src={asset(product.images[0]?.path)}
                                                alt={product.name}
                                                className="size-12 shrink-0"
                                            />
                                            <div className="min-w-0">
                                                {product.status === 'draft' ? (
                                                    <Link
                                                        href={`/products/capture?product=${product.id}`}
                                                        className="block truncate font-semibold text-ink-soft underline-offset-4 hover:underline"
                                                    >
                                                        {product.name === 'Borrador' ? 'Sin nombre' : product.name}
                                                    </Link>
                                                ) : (
                                                    <Link
                                                        href={`/products/${product.id}/edit`}
                                                        className="block truncate font-semibold underline-offset-4 hover:underline"
                                                    >
                                                        {product.name}
                                                    </Link>
                                                )}
                                                <span className="block truncate text-xs text-ink-soft">
                                                    {product.variants.map((variant) => variant.size).join(' · ')}
                                                </span>
                                            </div>
                                        </div>
                                    </Cell>
                                    <Cell>{product.category?.name ?? '—'}</Cell>
                                    <Cell className="tabular-nums">{money(product.price)}</Cell>
                                    <Cell className="tabular-nums">
                                        <span className={stock === 0 ? 'font-semibold text-thread-dark' : ''}>
                                            {stock}
                                        </span>
                                        {stock > 0 && stock < 6 && (
                                            <span className="ml-1.5 text-xs font-semibold text-ochre">bajo</span>
                                        )}
                                    </Cell>
                                    <Cell>
                                        {product.status === 'draft' ? (
                                            <Badge tone="ochre">Borrador</Badge>
                                        ) : (
                                            <Badge tone={product.active ? 'moss' : 'ink'}>
                                                {product.active ? 'Publicado' : 'Oculto'}
                                            </Badge>
                                        )}
                                    </Cell>
                                    <Cell className="whitespace-nowrap text-right">
                                        {product.status === 'draft' && (
                                            <Button
                                                size="sm"
                                                variant="primary"
                                                href={`/products/capture?product=${product.id}`}
                                            >
                                                Continuar
                                            </Button>
                                        )}
                                        <Button
                                            size="sm"
                                            href={`/products/${product.id}/edit`}
                                            className={product.status === 'draft' ? 'ml-2' : ''}
                                        >
                                            Editar
                                        </Button>
                                        <span className="inline-block align-middle">
                                            <Form
                                                action={`/products/${product.id}`}
                                                method="delete"
                                                onBefore={confirmDestroy}
                                            >
                                                {({ processing }) => (
                                                    <Button
                                                        size="sm"
                                                        variant="danger"
                                                        type="submit"
                                                        disabled={processing}
                                                        className="ml-2"
                                                    >
                                                        Eliminar
                                                    </Button>
                                                )}
                                            </Form>
                                        </span>
                                    </Cell>
                                </Row>
                            );
                        })}
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
