import { useState } from 'react';
import { Form } from '@inertiajs/react';
import { Pencil, Plus, Scissors, Trash2, X } from 'lucide-react';
import DurationInput from '@/components/DurationInput';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    List,
    PageHeader,
    Select,
    Textarea,
    Thumb,
    useConfirm,
    type Column,
} from '@/components/ui';
import { money } from '@/lib/format';
import { duration, productLabel } from '@/lib/salon';
import type { SalonProduct, SalonService, SalonServiceProduct } from '@/types';

type Service = SalonService & { image_url?: string | null };

type Props = {
    services: Service[];
    categories: string[];
    serviceUses: SalonServiceProduct[];
    shelf: SalonProduct[];
};

export default function Index({ services, categories, serviceUses, shelf }: Props) {
    const [editing, setEditing] = useState<Service | null>(null);
    const [creating, setCreating] = useState(false);
    const confirmDelete = useConfirm('¿Eliminar este servicio? Las citas ya hechas conservan su nombre y precio.');

    const form = editing ?? (creating ? null : undefined);
    const open = form !== undefined;

    function close() {
        setEditing(null);
        setCreating(false);
    }

    const columns: Column<Service>[] = [
        {
            label: '',
            slot: 'media',
            cell: (service) => <Thumb src={service.image_url} alt={service.name} className="size-12" />,
            className: 'w-14',
        },
        {
            label: 'Servicio',
            slot: 'title',
            cell: (service) => (
                <span>
                    {service.name}
                    <span className="mt-0.5 block text-xs font-normal text-ink-soft">{service.category}</span>
                </span>
            ),
        },
        { label: 'Dura', cell: (service) => duration(service.duration_minutes) },
        {
            label: 'Seña',
            cell: (service) => (Number(service.deposit_amount) > 0 ? money(service.deposit_amount) : 'Sin seña'),
        },
        {
            label: 'Comisión',
            cell: (service) => {
                if (service.default_commission_amount !== null) {
                    return money(service.default_commission_amount);
                }

                return service.default_commission_rate !== null
                    ? `${Number(service.default_commission_rate)} %`
                    : 'La de la especialista';
            },
        },
        { label: 'Precio', slot: 'amount', cell: (service) => money(service.price) },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (service) => (
                <span className="flex flex-wrap justify-end gap-1">
                    {service.active ? <Badge tone="moss">Activo</Badge> : <Badge tone="ink">Apagado</Badge>}
                    {service.public ? <Badge tone="denim">En la web</Badge> : <Badge tone="ink">Solo interno</Badge>}
                </span>
            ),
        },
        {
            label: 'Acciones',
            slot: 'actions',
            cell: (service) => (
                <span className="flex gap-2">
                    <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => {
                            setCreating(false);
                            setEditing(service);
                        }}
                    >
                        <Pencil className="size-4" aria-hidden />
                        Editar
                    </Button>
                    <Form action={`/salon/services/${service.id}`} method="delete" onBefore={confirmDelete}>
                        {({ processing }) => (
                            <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                <Trash2 className="size-4" aria-hidden />
                            </Button>
                        )}
                    </Form>
                </span>
            ),
        },
    ];

    return (
        <AppLayout title="Servicios del salón">
            <PageHeader
                title="Servicios"
                description="Lo que el salón hace y cobra: cuánto dura, cuánto cuesta y qué seña pide para reservarlo por internet."
                actions={
                    open ? (
                        <Button onClick={close}>
                            <X className="size-4" aria-hidden />
                            Cerrar
                        </Button>
                    ) : (
                        <Button
                            variant="primary"
                            onClick={() => {
                                setEditing(null);
                                setCreating(true);
                            }}
                        >
                            <Plus className="size-4" aria-hidden />
                            Nuevo servicio
                        </Button>
                    )
                }
            />

            {open && (
                <ServiceForm
                    key={editing?.id ?? 'new'}
                    service={editing}
                    categories={categories}
                    recipe={serviceUses.filter((use) => use.service_id === editing?.id)}
                    shelf={shelf}
                    onDone={close}
                />
            )}

            <Card className={open ? 'mt-6' : undefined}>
                {services.length === 0 ? (
                    <EmptyState
                        title="Todavía no hay servicios"
                        hint="Carga lo que el salón ofrece: corte, color, manicure. Sin servicios la página no puede tomar reservas."
                    />
                ) : (
                    <List items={services} columns={columns} itemKey={(service) => service.id} />
                )}
            </Card>
        </AppLayout>
    );
}

function ServiceForm({
    service,
    categories,
    recipe,
    shelf,
    onDone,
}: {
    service: Service | null;
    categories: string[];
    recipe: SalonServiceProduct[];
    shelf: SalonProduct[];
    onDone: () => void;
}) {
    const editingService = service !== null;
    const [products, setProducts] = useState(() =>
        recipe.map((use) => ({ productId: use.product_id, quantity: String(Number(use.quantity)) })),
    );

    return (
        <Card title={editingService ? `Editar ${service.name}` : 'Nuevo servicio'}>
            <Form
                action={editingService ? `/salon/services/${service.id}` : '/salon/services'}
                method={editingService ? 'patch' : 'post'}
                onSuccess={onDone}
            >
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <div className="grid gap-4 md:grid-cols-2">
                            <Field label="Nombre" error={errors.name}>
                                <Input
                                    name="name"
                                    defaultValue={service?.name ?? ''}
                                    required
                                    maxLength={160}
                                    placeholder="Corte y peinado"
                                />
                            </Field>

                            <Field label="Categoría" error={errors.category}>
                                <Select name="category" defaultValue={service?.category ?? categories[0]}>
                                    {categories.map((category) => (
                                        <option key={category} value={category}>
                                            {category}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>

                        <Field label="Descripción (opcional)" error={errors.description}>
                            <Textarea
                                name="description"
                                defaultValue={service?.description ?? ''}
                                rows={2}
                                maxLength={500}
                                placeholder="Lo que incluye, para que la clienta sepa qué está reservando."
                            />
                        </Field>

                        <div className="grid gap-4 md:grid-cols-3">
                            <Field
                                label="Duración (horas:minutos)"
                                error={errors.duration_minutes}
                                hint="Es el rato que bloquea en la agenda."
                            >
                                <DurationInput
                                    name="duration_minutes"
                                    defaultMinutes={service?.duration_minutes ?? 60}
                                />
                            </Field>

                            <Field label="Precio (Bs)" error={errors.price}>
                                <Input
                                    name="price"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={service?.price ?? ''}
                                    required
                                />
                            </Field>

                            <Field
                                label="Seña (Bs)"
                                error={errors.deposit_amount}
                                hint="Cero no pide seña para reservar."
                            >
                                <Input
                                    name="deposit_amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={service?.deposit_amount ?? '0'}
                                />
                            </Field>
                        </div>

                        <div className="grid gap-4 md:grid-cols-3">
                            <Field
                                label="Costo de insumo (Bs)"
                                error={errors.material_cost}
                                hint="Privado: lo que te cuesta el producto que se gasta."
                            >
                                <Input
                                    name="material_cost"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={service?.material_cost ?? '0'}
                                />
                            </Field>

                            <Field
                                label="Comisión propia (%)"
                                error={errors.default_commission_rate}
                                hint="Vacío usa el porcentaje de cada especialista."
                            >
                                <Input
                                    name="default_commission_rate"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    max="100"
                                    step="0.01"
                                    defaultValue={service?.default_commission_rate ?? ''}
                                />
                            </Field>

                            <Field
                                label="Comisión fija (Bs)"
                                error={errors.default_commission_amount}
                                hint="En vez del porcentaje. Llena solo uno."
                            >
                                <Input
                                    name="default_commission_amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={service?.default_commission_amount ?? ''}
                                />
                            </Field>

                            <Field label="Orden en la lista" error={errors.sort_order}>
                                <Input
                                    name="sort_order"
                                    type="number"
                                    min="0"
                                    max="999"
                                    defaultValue={String(service?.sort_order ?? 0)}
                                />
                            </Field>
                        </div>

                        {shelf.length > 0 && (
                            <div>
                                <p className="mb-1 text-sm font-semibold">Productos que usa (lo máximo)</p>
                                <p className="mb-2 text-xs text-ink-soft">
                                    Van incluidos en el precio. La caja los trae llenos y anota lo que se gaste de más.
                                </p>
                                <ul className="space-y-2">
                                    {products.map((use, index) => {
                                        const change = (patch: Partial<typeof use>) =>
                                            setProducts((current) =>
                                                current.map((item, i) => (i === index ? { ...item, ...patch } : item)),
                                            );

                                        return (
                                            <li
                                                key={index}
                                                className="grid grid-cols-[1fr_6rem_auto] items-center gap-2"
                                            >
                                                <Select
                                                    aria-label="Producto"
                                                    name={`products[${index}][product_id]`}
                                                    value={String(use.productId)}
                                                    onChange={(event) =>
                                                        change({ productId: Number(event.target.value) })
                                                    }
                                                    required
                                                >
                                                    <option value="">Elige el producto</option>
                                                    {shelf.map((product) => (
                                                        <option key={product.id} value={product.id}>
                                                            {productLabel(product)} ({product.unit})
                                                        </option>
                                                    ))}
                                                </Select>
                                                <Input
                                                    aria-label="Cantidad máxima"
                                                    type="number"
                                                    inputMode="decimal"
                                                    min="0.01"
                                                    step="0.01"
                                                    name={`products[${index}][quantity]`}
                                                    value={use.quantity}
                                                    onChange={(event) => change({ quantity: event.target.value })}
                                                    required
                                                />
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    aria-label="Quitar producto"
                                                    onClick={() =>
                                                        setProducts((current) => current.filter((_, i) => i !== index))
                                                    }
                                                >
                                                    <Trash2 className="size-4" aria-hidden />
                                                </Button>
                                            </li>
                                        );
                                    })}
                                </ul>
                                <Button
                                    size="sm"
                                    className="mt-2"
                                    onClick={() =>
                                        setProducts((current) => [...current, { productId: 0, quantity: '' }])
                                    }
                                >
                                    <Plus className="size-4" aria-hidden />
                                    Agregar producto
                                </Button>
                                {errors.products && (
                                    <p className="mt-1 text-xs font-semibold text-thread-dark">{errors.products}</p>
                                )}
                            </div>
                        )}

                        <Field
                            label="Foto (opcional)"
                            error={errors.image}
                            hint={
                                service?.image_url
                                    ? 'Elige otra imagen solo si quieres reemplazar la actual.'
                                    : 'JPG, PNG o WebP de hasta 4 MB.'
                            }
                        >
                            <div className="flex items-center gap-3">
                                {service?.image_url && (
                                    <Thumb
                                        src={service.image_url}
                                        alt={service.name}
                                        className="size-20 shrink-0 object-cover"
                                    />
                                )}
                                <Input
                                    type="file"
                                    name="image"
                                    accept="image/jpeg,image/png,image/webp"
                                    className="file:mr-3 file:border-0 file:bg-linen file:px-3 file:py-1 file:text-sm file:font-semibold"
                                />
                            </div>
                        </Field>

                        <div className="flex flex-wrap gap-5">
                            <label className="flex items-center gap-3 text-sm font-semibold">
                                <input
                                    type="checkbox"
                                    name="active"
                                    defaultChecked={service?.active ?? true}
                                    className="size-5 accent-thread"
                                />
                                Se puede agendar
                            </label>
                            <label className="flex items-center gap-3 text-sm font-semibold">
                                <input
                                    type="checkbox"
                                    name="public"
                                    defaultChecked={service?.public ?? true}
                                    className="size-5 accent-thread"
                                />
                                Aparece en la página de reservas
                            </label>
                        </div>

                        <Button type="submit" variant="primary" disabled={processing}>
                            <Scissors className="size-4" aria-hidden />
                            {processing ? 'Guardando…' : editingService ? 'Guardar cambios' : 'Crear servicio'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
