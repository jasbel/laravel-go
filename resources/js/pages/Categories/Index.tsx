import { Form, Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { usePage } from '@inertiajs/react';
import { Button, Card, Cell, EmptyState, Input, PageHeader, Row, Table, useConfirm } from '@/components/ui';
import type { Category } from '@/types';

export default function Index({ categories }: { categories: Category[] }) {
    const { props } = usePage();
    const confirmDestroy = useConfirm('¿Eliminar esta categoría?');
    const problem = props.errors.name ?? props.errors.slug ?? props.errors.category;

    return (
        <AppLayout title="Categorías">
            <PageHeader
                title="Categorías"
                description="Los grupos de la vitrina: camisas, poleras y lo que sumes después."
            />

            {problem && (
                <p role="alert" className="seam mb-4 bg-linen px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem}
                </p>
            )}

            <Card title="Nueva categoría" className="mb-6">
                <Form action="/categories" method="post">
                    {({ processing }) => (
                        <div className="flex flex-wrap items-center gap-3">
                            <Input
                                name="name"
                                required
                                placeholder="Poleras"
                                aria-label="Nombre de la categoría"
                                className="max-w-xs"
                            />
                            <Button type="submit" variant="primary" disabled={processing}>
                                <Plus className="size-4" aria-hidden />
                                Crear
                            </Button>
                        </div>
                    )}
                </Form>
            </Card>

            {categories.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="Sin categorías" hint="Crea la primera con el formulario de arriba." />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <Table head={['Nombre', 'Slug', 'Productos', '']}>
                        {categories.map((category) => (
                            <Row key={category.id}>
                                <Cell className="w-1/3">
                                    <Form action={`/categories/${category.id}`} method="put">
                                        {({ processing }) => (
                                            <div className="flex items-center gap-2">
                                                <Input
                                                    name="name"
                                                    defaultValue={category.name}
                                                    required
                                                    aria-label={`Nombre de ${category.name}`}
                                                />
                                                <Button type="submit" size="sm" disabled={processing}>
                                                    Guardar
                                                </Button>
                                            </div>
                                        )}
                                    </Form>
                                </Cell>
                                <Cell className="font-mono text-xs text-ink-soft">{category.slug}</Cell>
                                <Cell className="tabular-nums">
                                    <Link href="/products" className="underline-offset-4 hover:underline">
                                        {category.products_count ?? 0}
                                    </Link>
                                </Cell>
                                <Cell className="text-right">
                                    <Form
                                        action={`/categories/${category.id}`}
                                        method="delete"
                                        onBefore={confirmDestroy}
                                    >
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" variant="danger" disabled={processing}>
                                                Eliminar
                                            </Button>
                                        )}
                                    </Form>
                                </Cell>
                            </Row>
                        ))}
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
