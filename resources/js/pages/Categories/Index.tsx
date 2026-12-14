import { useState } from 'react';
import { Form, Link, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Input,
    List,
    PageHeader,
    Select,
    useConfirm,
    type Column,
} from '@/components/ui';
import type { Category, MainStoreSection } from '@/types';

type SectionFilter = 'all' | MainStoreSection;

const sectionOf = (category: Category): MainStoreSection =>
    category.section === 'toys' ? 'toys' : category.section === 'bazar' ? 'bazar' : 'apparel';

export default function Index({ categories }: { categories: Category[] }) {
    const { props } = usePage();
    const scope = props.auth.user?.admin_scope ?? 'all';
    const lockedSection: MainStoreSection | null = scope === 'bazar' ? 'bazar' : scope === 'toys' ? 'toys' : null;
    const [filter, setFilter] = useState<SectionFilter>(() => lockedSection ?? 'all');
    const confirmDestroy = useConfirm('¿Eliminar esta categoría?');
    const problem = props.errors.name ?? props.errors.slug ?? props.errors.category ?? props.errors.section;

    const counts = {
        all: categories.length,
        apparel: categories.filter((c) => sectionOf(c) === 'apparel').length,
        toys: categories.filter((c) => sectionOf(c) === 'toys').length,
        bazar: categories.filter((c) => sectionOf(c) === 'bazar').length,
    };
    const shown = filter === 'all' ? categories : categories.filter((c) => sectionOf(c) === filter);
    const defaultCreateSection: MainStoreSection =
        lockedSection ?? (filter === 'toys' ? 'toys' : filter === 'bazar' ? 'bazar' : 'apparel');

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
            label: 'Sección',
            slot: 'badge',
            cell: (category) => {
                const sec = sectionOf(category);
                if (sec === 'toys') {
                    return <Badge tone="ochre">Juguetes</Badge>;
                }
                if (sec === 'bazar') {
                    return <Badge tone="moss">Bazar USA</Badge>;
                }

                return <Badge tone="denim">Ropa</Badge>;
            },
        },
        {
            label: 'Slug',
            cell: (category) => <span className="font-mono text-xs text-ink-soft">{category.slug}</span>,
        },
        {
            label: 'Productos',
            className: 'tabular-nums',
            cell: (category) => (
                <Link href={`/products?section=${sectionOf(category)}`} className="underline-offset-4 hover:underline">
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
                description={
                    lockedSection === 'bazar'
                        ? 'Los grupos de la vitrina para Bazar USA.'
                        : lockedSection === 'toys'
                          ? 'Los grupos de la vitrina para juguetes diminutos.'
                          : 'Los grupos de la vitrina para ropa, juguetes diminutos y Bazar USA.'
                }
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
                            {lockedSection ? (
                                <input type="hidden" name="section" value={lockedSection} />
                            ) : (
                                <Select
                                    key={defaultCreateSection}
                                    name="section"
                                    defaultValue={defaultCreateSection}
                                    aria-label="Sección de la categoría"
                                    className="sm:w-44"
                                >
                                    <option value="apparel">Ropa</option>
                                    <option value="toys">Juguetes</option>
                                    <option value="bazar">Bazar USA</option>
                                </Select>
                            )}
                            <Input
                                name="name"
                                required
                                placeholder={
                                    defaultCreateSection === 'toys'
                                        ? 'Miniaturas'
                                        : defaultCreateSection === 'bazar'
                                          ? 'Hogar y Cocina'
                                          : 'Poleras'
                                }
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

            {!lockedSection && (
                <div className="mb-4 flex flex-wrap gap-2" role="tablist" aria-label="Filtrar categorías por sección">
                    {(
                        [
                            ['all', `Todas (${counts.all})`],
                            ['apparel', `Ropa (${counts.apparel})`],
                            ['toys', `Juguetes (${counts.toys})`],
                            ['bazar', `Bazar USA (${counts.bazar})`],
                        ] as const
                    ).map(([key, label]) => (
                        <button
                            key={key}
                            type="button"
                            role="tab"
                            aria-selected={filter === key}
                            onClick={() => setFilter(key)}
                            className={`border px-3.5 py-2 text-sm font-semibold transition-colors ${
                                filter === key
                                    ? 'border-denim bg-denim text-paper'
                                    : 'border-ink/20 bg-paper text-ink hover:border-ink'
                            }`}
                        >
                            {label}
                        </button>
                    ))}
                </div>
            )}

            {shown.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState
                        title={categories.length === 0 ? 'Sin categorías' : 'Sin categorías en esta sección'}
                        hint="Crea la primera con el formulario de arriba."
                    />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={shown} columns={columns} itemKey={(category) => category.id} />
                </div>
            )}
        </AppLayout>
    );
}
