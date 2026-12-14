import { Form, Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, EmptyState, Input, List, PageHeader, useConfirm, type Column } from '@/components/ui';
import type { Category } from '@/types';

export default function Index({ categories }: { categories: Category[] }) {
    const { props } = usePage();
    const confirmDestroy = useConfirm('¿Eliminar esta categoría de perfumería?');
    const problem = props.errors.name ?? props.errors.slug ?? props.errors.category;

    const columns: Column<Category>[] = [
        {
            label: 'Nombre',
            slot: 'title',
            className: 'w-1/3',
            cell: (category) => (
                <Form action={`/perfumes/categories/${category.id}`} method="put">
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
            ),
        },
        {
            label: 'Slug',
            cell: (category) => <span className="font-mono text-xs text-ink-soft">{category.slug}</span>,
        },
        {
            label: 'Perfumes',
            className: 'tabular-nums',
            cell: (category) => (
                <Link href="/perfumes/products" className="underline-offset-4 hover:underline">
                    {category.products_count ?? 0}
                    <span className="md:hidden"> producto{(category.products_count ?? 0) === 1 ? '' : 's'}</span>
                </Link>
            ),
        },
        {
            label: '',
            slot: 'actions',
            className: 'text-right',
            cell: (category) => (
                <Form action={`/perfumes/categories/${category.id}`} method="delete" onBefore={confirmDestroy}>
                    {({ processing }) => (
                        <Button type="submit" size="sm" variant="danger" disabled={processing}>
                            Eliminar
                        </Button>
                    )}
                </Form>
            ),
        },
    ];

    return (
        <AppLayout title="Categorías de perfumería">
            <PageHeader
                title="Categorías de perfumería"
                description="Ejemplos: Perfumes Mujer, Perfumes Hombre, Perfumes Unisex, Sets y Regalos, Cremas."
            />

            {problem && (
                <p role="alert" className="seam mb-4 bg-linen px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem}
                </p>
            )}

            <Card title="Nueva categoría" className="mb-6">
                <Form action="/perfumes/categories" method="post">
                    {({ processing }) => (
                        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
                            <Input
                                name="name"
                                required
                                placeholder="Perfumes Mujer"
                                aria-label="Nombre de la categoría"
                                className="sm:max-w-xs"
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
                    <EmptyState
                        title="Sin categorías"
                        hint="Crea la primera categoría arriba para empezar a cargar perfumes."
                    />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={categories} columns={columns} itemKey={(category) => category.id} />
                </div>
            )}
        </AppLayout>
    );
}
