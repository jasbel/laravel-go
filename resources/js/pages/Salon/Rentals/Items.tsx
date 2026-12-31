import { Form } from '@inertiajs/react';
import { Pencil, Plus, Trash2, X } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Textarea, useConfirm } from '@/components/ui';
import { money } from '@/lib/format';
import type { SalonRentalItem } from '@/types';

type Props = { items: SalonRentalItem[]; categories: string[] };

export default function Items({ items, categories }: Props) {
    const [editing, setEditing] = useState<SalonRentalItem | 'new' | null>(null);
    const confirmDelete = useConfirm('¿Eliminar del catálogo? Los alquileres anotados no cambian.');
    // Las que ya se usaron se ofrecen junto a las de siempre.
    const known = [...new Set([...categories, ...items.map((item) => item.category)])];

    return (
        <AppLayout title="Catálogo de alquiler">
            <PageHeader
                title="Catálogo de alquiler"
                description="Lo que se alquila, cuánto cuesta, qué garantía se pide y cuántas unidades hay."
                actions={
                    <>
                        <Button href="/salon/rentals">Volver</Button>
                        <Button variant="primary" onClick={() => setEditing(editing ? null : 'new')}>
                            {editing ? <X className="size-4" aria-hidden /> : <Plus className="size-4" aria-hidden />}
                            {editing ? 'Cerrar' : 'Agregar'}
                        </Button>
                    </>
                }
            />

            {editing && (
                <ItemForm
                    key={editing === 'new' ? 0 : editing.id}
                    item={editing === 'new' ? null : editing}
                    categories={known}
                    onDone={() => setEditing(null)}
                />
            )}

            {items.length === 0 ? (
                <Card className={editing ? 'mt-6' : ''}>
                    <EmptyState title="Todavía no hay nada" hint="Agrega el primer vestido o accesorio." />
                </Card>
            ) : (
                <ul className={`space-y-3 ${editing ? 'mt-6' : ''}`}>
                    {items.map((item) => (
                        <li key={item.id} className="flex gap-3 border border-ink/15 bg-paper p-4">
                            {item.image_url && (
                                <img src={item.image_url} alt="" className="size-20 shrink-0 object-cover" />
                            )}
                            <div className="min-w-0 flex-1">
                                <p className="font-semibold">
                                    {item.name} {!item.active && <Badge tone="ink">Inactivo</Badge>}
                                </p>
                                <p className="text-sm text-ink-soft">
                                    {item.category} · {item.units} {item.units === 1 ? 'unidad' : 'unidades'}
                                </p>
                                <p className="text-sm tabular-nums">
                                    {money(item.price)} · garantía {money(item.deposit)}
                                </p>
                                <div className="mt-2 flex gap-2">
                                    <Button size="sm" onClick={() => setEditing(item)}>
                                        <Pencil className="size-4" aria-hidden />
                                        Editar
                                    </Button>
                                    <Form
                                        action={`/salon/rental-items/${item.id}`}
                                        method="delete"
                                        onBefore={confirmDelete}
                                    >
                                        {({ processing }) => (
                                            <Button
                                                type="submit"
                                                size="sm"
                                                variant="ghost"
                                                aria-label={`Eliminar ${item.name}`}
                                                disabled={processing}
                                            >
                                                <Trash2 className="size-4" aria-hidden />
                                            </Button>
                                        )}
                                    </Form>
                                </div>
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}

function ItemForm({
    item,
    categories,
    onDone,
}: {
    item: SalonRentalItem | null;
    categories: string[];
    onDone: () => void;
}) {
    return (
        <Card title={item ? `Editar ${item.name}` : 'Agregar al catálogo'}>
            <Form
                action={item ? `/salon/rental-items/${item.id}` : '/salon/rental-items'}
                method={item ? 'patch' : 'post'}
                onSuccess={onDone}
            >
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <div className="grid gap-4 md:grid-cols-2">
                            <Field label="Nombre" error={errors.name}>
                                <Input name="name" defaultValue={item?.name} required maxLength={160} />
                            </Field>
                            <Field label="Categoría" error={errors.category} hint="Puedes escribir una nueva.">
                                <Input
                                    name="category"
                                    list="rental-categories"
                                    defaultValue={item?.category ?? categories[0]}
                                    required
                                    maxLength={60}
                                />
                            </Field>
                        </div>
                        <datalist id="rental-categories">
                            {categories.map((category) => (
                                <option key={category} value={category} />
                            ))}
                        </datalist>
                        <div className="grid grid-cols-2 gap-4 md:grid-cols-3">
                            <Field label="Precio (Bs)" error={errors.price}>
                                <Input
                                    name="price"
                                    type="number"
                                    inputMode="decimal"
                                    min="0.01"
                                    step="0.01"
                                    defaultValue={item?.price}
                                    required
                                />
                            </Field>
                            <Field label="Garantía (Bs)" error={errors.deposit}>
                                <Input
                                    name="deposit"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={item?.deposit ?? '0'}
                                />
                            </Field>
                            <Field label="Unidades" error={errors.units}>
                                <Input
                                    name="units"
                                    type="number"
                                    inputMode="numeric"
                                    min="1"
                                    max="999"
                                    defaultValue={item?.units ?? 1}
                                    required
                                />
                            </Field>
                        </div>
                        <Field label="Descripción (opcional)" error={errors.description}>
                            <Textarea
                                name="description"
                                rows={2}
                                maxLength={500}
                                defaultValue={item?.description ?? ''}
                            />
                        </Field>
                        <Field label="Foto (opcional)" error={errors.image}>
                            <Input name="image" type="file" accept="image/png,image/jpeg,image/webp" />
                        </Field>
                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                            <input
                                type="checkbox"
                                name="active"
                                className="size-5"
                                defaultChecked={item?.active ?? true}
                            />
                            Se puede alquilar
                        </label>
                        <Button type="submit" variant="primary" disabled={processing}>
                            Guardar
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
