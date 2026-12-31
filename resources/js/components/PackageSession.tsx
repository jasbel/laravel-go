import { Form, Link, usePage } from '@inertiajs/react';
import { Check, Trash2, UserPlus } from 'lucide-react';
import { useState } from 'react';
import ProductUses, { type ProductUse } from '@/components/ProductUses';
import { newLine, recipeUses, type AssistantLine } from '@/components/SalonLines';
import { Button, Card, Field, Input, Select, useConfirm } from '@/components/ui';
import { money } from '@/lib/format';
import type {
    SalonAppointment,
    SalonPackageBooking,
    SalonProduct,
    SalonServiceProduct,
    SalonStockMovement,
    SalonStylist,
} from '@/types';

/** La cita de un paquete: no se cobra, se marca como hecha. */
export default function PackageSession({
    appointment,
    booking,
    stylists,
    products,
    used,
    serviceUses,
    today,
}: {
    appointment: SalonAppointment;
    booking: SalonPackageBooking;
    stylists: SalonStylist[];
    products: SalonProduct[];
    used: SalonStockMovement[];
    serviceUses: SalonServiceProduct[];
    today: string;
}) {
    const items = appointment.items ?? [];
    const own = items.filter((item) => !item.is_assistant);
    const open = ['pending', 'confirmed', 'in_progress'].includes(appointment.status);
    const owner = usePage().props.auth.user?.admin_scope !== 'salon_cashier';
    const confirmReopen = useConfirm('¿Reabrir la sesión? El producto vuelve al inventario.');
    const [uses, setUses] = useState<ProductUse[]>(() =>
        own.flatMap((item) =>
            recipeUses(newLine(item.service_id ?? 0, item.stylist_id), serviceUses).map((use) => ({
                ...use,
                lineKey: undefined,
            })),
        ),
    );
    const [assistants, setAssistants] = useState<Record<number, AssistantLine[]>>({});

    function update(itemId: number, position: number, patch: Partial<AssistantLine>) {
        setAssistants({
            ...assistants,
            [itemId]: assistants[itemId].map((line, i) => (i === position ? { ...line, ...patch } : line)),
        });
    }

    return (
        <Card title={`Sesión de paquete · ${appointment.person_label}`}>
            <p className="mb-3 text-sm text-ink-soft">
                Se cobra por la reserva{' '}
                <Link href={`/salon/packages/${booking.id}`} className="font-semibold underline underline-offset-4">
                    {booking.package_name} de {booking.client_name}
                </Link>
                .
            </p>

            <ul className="divide-y divide-ink/10 text-sm">
                {items.map((item) => (
                    <li key={item.id} className="flex justify-between gap-3 py-2">
                        <span>
                            <span className="font-semibold">{item.service_name}</span>
                            <span className="block text-ink-soft">
                                {item.stylist?.name}
                                {item.is_assistant && ' · asistente'}
                                {appointment.status === 'completed' && ` · gana ${money(item.commission_amount)}`}
                            </span>
                        </span>
                        <span className="tabular-nums">{money(item.list_price)}</span>
                    </li>
                ))}
            </ul>

            {open && appointment.appointment_date <= today && (
                <Form action={`/salon/appointments/${appointment.id}/completion`} method="post" className="mt-4">
                    {({ errors, processing }) => (
                        <div className="space-y-4">
                            {own.map((item, index) => (
                                <div key={item.id} className="space-y-2">
                                    <input type="hidden" name={`lines[${index}][item_id]`} value={item.id} />
                                    {(assistants[item.id] ?? []).map((assistant, position) => {
                                        const prefix = `lines[${index}][assistants][${position}]`;

                                        return (
                                            <div
                                                key={position}
                                                className="grid grid-cols-[1fr_1fr_auto] items-end gap-2 border-l-2 border-ink/20 pl-3"
                                            >
                                                <Field
                                                    label={`Asistente en ${item.service_name}`}
                                                    className="col-span-3"
                                                >
                                                    <Select
                                                        name={`${prefix}[stylist_id]`}
                                                        value={String(assistant.stylistId)}
                                                        onChange={(event) =>
                                                            update(item.id, position, {
                                                                stylistId: Number(event.target.value),
                                                            })
                                                        }
                                                        required
                                                    >
                                                        <option value="0" disabled>
                                                            Elige
                                                        </option>
                                                        {stylists
                                                            .filter((stylist) => stylist.id !== item.stylist_id)
                                                            .map((stylist) => (
                                                                <option key={stylist.id} value={stylist.id}>
                                                                    {stylist.name}
                                                                </option>
                                                            ))}
                                                    </Select>
                                                </Field>
                                                <Field label="Su parte">
                                                    <Input
                                                        name={`${prefix}[amount]`}
                                                        type="number"
                                                        inputMode="decimal"
                                                        min="0.01"
                                                        step="0.01"
                                                        value={assistant.amount}
                                                        onChange={(event) =>
                                                            update(item.id, position, { amount: event.target.value })
                                                        }
                                                        required
                                                    />
                                                </Field>
                                                <Field label="Su %">
                                                    <Input
                                                        name={assistant.rate ? `${prefix}[commission_rate]` : undefined}
                                                        type="number"
                                                        inputMode="decimal"
                                                        min="0"
                                                        max="100"
                                                        step="0.01"
                                                        value={assistant.rate}
                                                        onChange={(event) =>
                                                            update(item.id, position, { rate: event.target.value })
                                                        }
                                                        placeholder={
                                                            stylists.find((s) => s.id === assistant.stylistId)
                                                                ?.commission_rate
                                                        }
                                                    />
                                                </Field>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    aria-label="Quitar asistente"
                                                    onClick={() =>
                                                        setAssistants({
                                                            ...assistants,
                                                            [item.id]: assistants[item.id].filter(
                                                                (_, i) => i !== position,
                                                            ),
                                                        })
                                                    }
                                                >
                                                    <Trash2 className="size-4" aria-hidden />
                                                </Button>
                                            </div>
                                        );
                                    })}
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        onClick={() =>
                                            setAssistants({
                                                ...assistants,
                                                [item.id]: [
                                                    ...(assistants[item.id] ?? []),
                                                    { stylistId: 0, amount: '', rate: '' },
                                                ],
                                            })
                                        }
                                    >
                                        <UserPlus className="size-4" aria-hidden />
                                        Asistente en {item.service_name}
                                    </Button>
                                </div>
                            ))}

                            <ProductUses
                                stylists={stylists}
                                products={products}
                                value={uses}
                                onChange={setUses}
                                error={errors.uses}
                            />

                            {errors.items && <p className="text-xs font-semibold text-thread-dark">{errors.items}</p>}

                            <Button type="submit" variant="primary" disabled={processing}>
                                <Check className="size-4" aria-hidden />
                                Marcar como hecha
                            </Button>
                        </div>
                    )}
                </Form>
            )}

            {appointment.status === 'completed' && owner && (
                <Form
                    action={`/salon/appointments/${appointment.id}/reopening`}
                    method="post"
                    onBefore={confirmReopen}
                    className="mt-4"
                >
                    {({ processing }) => (
                        <Button type="submit" variant="ghost" disabled={processing}>
                            Reabrir la sesión
                        </Button>
                    )}
                </Form>
            )}

            {used.length > 0 && (
                <p className="mt-3 text-xs text-ink-soft">El producto gastado ya se descontó del inventario.</p>
            )}
        </Card>
    );
}
