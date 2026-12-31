import { Form } from '@inertiajs/react';
import { Pencil, Plus, Trash2, X } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    PageHeader,
    Select,
    Textarea,
    Thumb,
    useConfirm,
} from '@/components/ui';
import { money } from '@/lib/format';
import type { SalonPackage, SalonService, SalonStylist } from '@/types';

type Props = { packages: SalonPackage[]; services: SalonService[]; stylists: SalonStylist[] };

export default function Catalog({ packages, services, stylists }: Props) {
    const [editing, setEditing] = useState<SalonPackage | 'new' | null>(null);
    const confirmDelete = useConfirm('¿Eliminar este paquete? Las reservas hechas no cambian.');
    const names = new Map(services.map((service) => [service.id, service.name]));

    return (
        <AppLayout title="Catálogo de paquetes">
            <PageHeader
                title="Catálogo de paquetes"
                description="Cuánto cuesta la novia, cuánto cada acompañante y qué incluye cada una."
                actions={
                    <>
                        <Button href="/salon/packages">Reservas</Button>
                        {editing ? (
                            <Button onClick={() => setEditing(null)}>
                                <X className="size-4" aria-hidden />
                                Cerrar
                            </Button>
                        ) : (
                            <Button variant="primary" onClick={() => setEditing('new')}>
                                <Plus className="size-4" aria-hidden />
                                Nuevo paquete
                            </Button>
                        )}
                    </>
                }
            />

            {editing && (
                <PackageForm
                    key={editing === 'new' ? 'new' : editing.id}
                    pack={editing === 'new' ? null : editing}
                    services={services}
                    stylists={stylists}
                    onDone={() => setEditing(null)}
                />
            )}

            <Card className={editing ? 'mt-6' : undefined}>
                {packages.length === 0 ? (
                    <EmptyState title="Todavía no hay paquetes" hint="Crea el de novia con lo que incluye." />
                ) : (
                    <ul className="divide-y divide-ink/10">
                        {packages.map((pack) => (
                            <li key={pack.id} className="flex items-start gap-3 py-3">
                                <Thumb src={pack.image_url} alt={pack.name} className="size-14" />
                                <div className="min-w-0 flex-1">
                                    <p className="font-semibold">{pack.name}</p>
                                    <p className="text-sm text-ink-soft">
                                        {money(pack.base_price)}
                                        {Number(pack.person_price) > 0 &&
                                            ` + ${money(pack.person_price)} por acompañante`}
                                    </p>
                                    <p className="text-sm text-ink-soft">
                                        {(pack.services ?? [])
                                            .filter((entry) => !entry.for_companion)
                                            .map((entry) => names.get(entry.service_id))
                                            .join(', ')}
                                    </p>
                                    <p className="mt-1 flex flex-wrap gap-1">
                                        {pack.active ? (
                                            <Badge tone="moss">Activo</Badge>
                                        ) : (
                                            <Badge tone="ink">Apagado</Badge>
                                        )}
                                        {pack.public && <Badge tone="denim">En la web</Badge>}
                                    </p>
                                </div>
                                <Button size="sm" variant="ghost" onClick={() => setEditing(pack)}>
                                    <Pencil className="size-4" aria-hidden />
                                    Editar
                                </Button>
                                <Form
                                    action={`/salon/package-catalog/${pack.id}`}
                                    method="delete"
                                    onBefore={confirmDelete}
                                >
                                    {({ processing }) => (
                                        <Button
                                            type="submit"
                                            size="sm"
                                            variant="ghost"
                                            aria-label={`Eliminar ${pack.name}`}
                                            disabled={processing}
                                        >
                                            <Trash2 className="size-4" aria-hidden />
                                        </Button>
                                    )}
                                </Form>
                            </li>
                        ))}
                    </ul>
                )}
            </Card>
        </AppLayout>
    );
}

type Fixed = { serviceId: number; stylistId: number; amount: string };

function PackageForm({
    pack,
    services,
    stylists,
    onDone,
}: {
    pack: SalonPackage | null;
    services: SalonService[];
    stylists: SalonStylist[];
    onDone: () => void;
}) {
    const initial = (companion: boolean) =>
        (pack?.services ?? []).filter((entry) => entry.for_companion === companion).map((entry) => entry.service_id);
    const [bride, setBride] = useState<number[]>(() => initial(false));
    const [companion, setCompanion] = useState<number[]>(() => initial(true));
    const [fixed, setFixed] = useState<Fixed[]>(() =>
        (pack?.commissions ?? []).map((item) => ({
            serviceId: item.service_id,
            stylistId: item.stylist_id,
            amount: String(Number(item.amount)),
        })),
    );
    const included = services.filter((service) => bride.includes(service.id) || companion.includes(service.id));
    const entries = [
        ...bride.map((id) => ({ id, companion: false })),
        ...companion.map((id) => ({ id, companion: true })),
    ];
    const update = (index: number, patch: Partial<Fixed>) =>
        setFixed(fixed.map((item, i) => (i === index ? { ...item, ...patch } : item)));

    return (
        <Card title={pack ? `Editar ${pack.name}` : 'Nuevo paquete'}>
            <Form
                action={pack ? `/salon/package-catalog/${pack.id}` : '/salon/package-catalog'}
                method={pack ? 'patch' : 'post'}
                onSuccess={onDone}
            >
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <div className="grid gap-4 md:grid-cols-2">
                            <Field label="Nombre" error={errors.name}>
                                <Input name="name" defaultValue={pack?.name} required maxLength={160} />
                            </Field>
                            <Field label="Foto (opcional)" error={errors.image}>
                                <Input name="image" type="file" accept="image/png,image/jpeg,image/webp" />
                            </Field>
                            <Field label="Precio de la novia (Bs)" error={errors.base_price}>
                                <Input
                                    name="base_price"
                                    type="number"
                                    inputMode="decimal"
                                    min="0.01"
                                    step="0.01"
                                    defaultValue={pack?.base_price}
                                    required
                                />
                            </Field>
                            <Field label="Por cada acompañante (Bs)" error={errors.person_price}>
                                <Input
                                    name="person_price"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={pack?.person_price ?? '0'}
                                />
                            </Field>
                        </div>
                        <Field label="Descripción (opcional)" error={errors.description}>
                            <Textarea
                                name="description"
                                rows={2}
                                maxLength={500}
                                defaultValue={pack?.description ?? ''}
                            />
                        </Field>

                        <Included label="Incluye la novia" services={services} value={bride} onChange={setBride} />
                        <Included
                            label="Incluye cada acompañante"
                            services={services}
                            value={companion}
                            onChange={setCompanion}
                        />
                        {entries.map((entry, index) => (
                            <span key={`${entry.companion}-${entry.id}`}>
                                <input type="hidden" name={`services[${index}][service_id]`} value={entry.id} />
                                <input
                                    type="hidden"
                                    name={`services[${index}][for_companion]`}
                                    value={entry.companion ? '1' : '0'}
                                />
                            </span>
                        ))}
                        {errors.services && <p className="text-xs font-semibold text-thread-dark">{errors.services}</p>}

                        <div>
                            <p className="text-sm font-semibold">Comisión fija por especialista</p>
                            <p className="mb-2 text-xs text-ink-soft">
                                Opcional. Quien no esté aquí gana en proporción al precio normal.
                            </p>
                            {fixed.map((item, index) => (
                                <div
                                    key={index}
                                    className="mb-2 grid grid-cols-[1fr_6rem_auto] items-end gap-2 sm:grid-cols-[1fr_1fr_8rem_auto]"
                                >
                                    <Select
                                        aria-label="Servicio"
                                        name={`commissions[${index}][service_id]`}
                                        value={String(item.serviceId)}
                                        onChange={(event) => update(index, { serviceId: Number(event.target.value) })}
                                        className="col-span-3 sm:col-span-1"
                                        required
                                    >
                                        {included.map((service) => (
                                            <option key={service.id} value={service.id}>
                                                {service.name}
                                            </option>
                                        ))}
                                    </Select>
                                    <Select
                                        aria-label="Especialista"
                                        name={`commissions[${index}][stylist_id]`}
                                        value={String(item.stylistId)}
                                        onChange={(event) => update(index, { stylistId: Number(event.target.value) })}
                                    >
                                        {stylists.map((stylist) => (
                                            <option key={stylist.id} value={stylist.id}>
                                                {stylist.name}
                                            </option>
                                        ))}
                                    </Select>
                                    <Input
                                        aria-label="Monto en Bs"
                                        name={`commissions[${index}][amount]`}
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        value={item.amount}
                                        onChange={(event) => update(index, { amount: event.target.value })}
                                        required
                                    />
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        aria-label="Quitar"
                                        onClick={() => setFixed(fixed.filter((_, i) => i !== index))}
                                    >
                                        <Trash2 className="size-4" aria-hidden />
                                    </Button>
                                </div>
                            ))}
                            <Button
                                size="sm"
                                disabled={included.length === 0 || stylists.length === 0}
                                onClick={() =>
                                    setFixed([
                                        ...fixed,
                                        { serviceId: included[0].id, stylistId: stylists[0].id, amount: '' },
                                    ])
                                }
                            >
                                <Plus className="size-4" aria-hidden />
                                Agregar monto
                            </Button>
                            {errors.commissions && (
                                <p className="mt-1 text-xs font-semibold text-thread-dark">{errors.commissions}</p>
                            )}
                        </div>

                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                            <input
                                type="checkbox"
                                name="active"
                                className="size-5"
                                defaultChecked={pack?.active ?? true}
                            />
                            Se puede reservar
                        </label>
                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                            <input
                                type="checkbox"
                                name="public"
                                className="size-5"
                                defaultChecked={pack?.public ?? false}
                            />
                            Aparece en la página de reservas
                        </label>

                        <Button type="submit" variant="primary" disabled={processing}>
                            Guardar paquete
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function Included({
    label,
    services,
    value,
    onChange,
}: {
    label: string;
    services: SalonService[];
    value: number[];
    onChange: (ids: number[]) => void;
}) {
    return (
        <fieldset>
            <legend className="mb-2 text-sm font-semibold">{label}</legend>
            <div className="flex flex-wrap gap-2">
                {services.map((service) => {
                    const on = value.includes(service.id);

                    return (
                        <button
                            key={service.id}
                            type="button"
                            aria-pressed={on}
                            onClick={() =>
                                onChange(on ? value.filter((id) => id !== service.id) : [...value, service.id])
                            }
                            className={`min-h-11 border px-3 py-2 text-sm font-semibold ${
                                on ? 'border-denim bg-denim text-paper' : 'border-ink/25 text-ink'
                            }`}
                        >
                            {service.name}
                        </button>
                    );
                })}
            </div>
        </fieldset>
    );
}
