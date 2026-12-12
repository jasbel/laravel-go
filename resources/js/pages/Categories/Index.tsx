import { Form, Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { usePage } from '@inertiajs/react';
import { Button, Card, EmptyState, Input, List, PageHeader, useConfirm, type Column } from '@/components/ui';
import type { Category } from '@/types';

export default function Index({ categories }: { categories: Category[] }) {
    const { props } = usePage();
    const confirmDestroy = useConfirm('¿Eliminar esta categoría?');
    const problem = props.errors.name ?? props.errors.slug ?? props.errors.category;

    const columns: Column<Category>[] = [
        {
            // El nombre es el dato de la fila y lo único que se edita, así que
            // en la tarjeta del celular encabeza, ya editable.
            label: 'Nombre',
            slot: 'title',
            className: 'w-1/3',
            cell: (category) => (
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
            ),
        },
        {
            label: 'Slug',
            cell: (category) => <span className="font-mono text-xs text-ink-soft">{category.slug}</span>,
        },
        {
            label: 'Productos',
            className: 'tabular-nums',
            cell: (category) => (
                <Link href="/products" className="underline-offset-4 hover:underline">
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
                <Form action={`/categories/${category.id}`} method="delete" onBefore={confirmDestroy}>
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
                        <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
                            <Input
                                name="name"
                                required
                                placeholder="Poleras"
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
                    <EmptyState title="Sin categorías" hint="Crea la primera con el formulario de arriba." />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={categories} columns={columns} itemKey={(category) => category.id} />
                </div>
            )}
        </AppLayout>
    );
}
