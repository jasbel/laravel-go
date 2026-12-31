import { Form, Link, router, usePage } from '@inertiajs/react';
import { MessageCircle, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, Input, PageHeader, Select, Stat, useConfirm } from '@/components/ui';
import { money, whatsapp } from '@/lib/format';
import {
    clock,
    duration,
    methodLabels,
    outingTeam,
    salonDay,
    statusLabels,
    statusTones,
    useSeesCommissions,
} from '@/lib/salon';
import TeamPicker from '@/components/TeamPicker';
import type {
    SalonMethod,
    SalonOuting,
    SalonPackageBooking,
    SalonPackageCommission,
    SalonPackageLine,
    SalonService,
    SalonStylist,
} from '@/types';

type Props = {
    booking: SalonPackageBooking;
    services: SalonService[];
    stylists: SalonStylist[];
    proposed: SalonPackageCommission[];
    methods: SalonMethod[];
    refundMethods: SalonMethod[];
    today: string;
    outings: SalonOuting[];
};

const GONE = ['cancelled', 'no_show', 'expired'];

export default function Show({ booking, services, stylists, proposed, methods, refundMethods, today, outings }: Props) {
    const confirmCancel = useConfirm('¿Cancelar la reserva? Sus citas pendientes se liberan.');
    const cancelled = booking.status === 'cancelled';
    const appointments = new Map((booking.appointments ?? []).map((appointment) => [appointment.id, appointment]));
    const lines = booking.lines ?? [];
    const payments = booking.payments ?? [];
    const sessionOf = (line: SalonPackageLine) => {
        const appointment = line.appointment_id ? appointments.get(line.appointment_id) : undefined;

        return appointment && !GONE.includes(appointment.status) ? appointment : undefined;
    };
    const pending = lines.filter((line) => !sessionOf(line));
    const people = [...new Set(lines.map((line) => line.person))];
    const refundable = Math.max(Number(booking.paid_amount) - Number(booking.refunded_amount), 0);
    const chat = whatsapp(booking.client_phone, `Hola ${booking.client_name}, sobre tu paquete ${booking.code}.`);

    return (
        <AppLayout title={`Paquete ${booking.code}`}>
            <PageHeader
                title={booking.client_name}
                description={`${booking.code} · ${booking.package_name} · evento el ${salonDay(booking.event_date)}`}
                actions={
                    <>
                        {chat && (
                            <Button href={chat}>
                                <MessageCircle className="size-4" aria-hidden />
                                WhatsApp
                            </Button>
                        )}
                        <Button href="/salon/packages">Volver</Button>
                    </>
                }
            />

            {cancelled && (
                <p className="mb-4">
                    <Badge tone="ink">Reserva cancelada</Badge>
                </p>
            )}

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Total" value={money(booking.total)} />
                <Stat label="Pagado" value={money(booking.paid_amount)} />
                <Stat label="Falta" value={money(booking.balance)} />
                <Stat label="Acompañantes" value={String(booking.companions)} />
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-3">
                <div className="space-y-6 lg:col-span-2">
                    <Card title="Quién se hace qué">
                        {people.map((person) => (
                            <PersonLines
                                key={person}
                                bookingId={booking.id}
                                person={person}
                                lines={lines.filter((line) => line.person === person)}
                                sessionOf={sessionOf}
                                locked={cancelled}
                            />
                        ))}
                        {!cancelled && <AddToBooking bookingId={booking.id} people={people} services={services} />}
                    </Card>

                    {!cancelled && <OutingCard booking={booking} stylists={stylists} outings={outings} today={today} />}

                    {!cancelled && pending.length > 0 && (
                        <SessionForm
                            key={pending.map((line) => line.id).join()}
                            booking={booking}
                            pending={pending}
                            services={services}
                            stylists={stylists}
                            proposed={proposed}
                            today={today}
                        />
                    )}
                </div>

                <div className="space-y-6">
                    {!cancelled && Number(booking.balance) > 0 && (
                        <MoneyForm
                            title="Anotar un pago"
                            action={`/salon/packages/${booking.id}/payments`}
                            methods={methods}
                            amount={booking.balance}
                            button="Registrar pago"
                        />
                    )}
                    {cancelled && refundable > 0 && (
                        <MoneyForm
                            title="Devolver dinero"
                            action={`/salon/packages/${booking.id}/refunds`}
                            methods={refundMethods}
                            amount={refundable.toFixed(2)}
                            button="Registrar devolución"
                            reason
                        />
                    )}

                    <Card title="Pagos">
                        {payments.length === 0 ? (
                            <p className="text-sm text-ink-soft">Todavía no pagó nada.</p>
                        ) : (
                            <ul className="divide-y divide-ink/10 text-sm">
                                {payments.map((payment) => (
                                    <li key={payment.id} className="py-2">
                                        <p className="font-semibold">
                                            {payment.is_refund ? 'Devolución −' : ''}
                                            {money(payment.amount)} · {methodLabels[payment.method]}
                                        </p>
                                        <p className="text-ink-soft">
                                            {payment.paid_date}
                                            {payment.created_by ? ` · ${payment.created_by.name}` : ''}
                                            {payment.note ? ` · ${payment.note}` : ''}
                                        </p>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>

                    {booking.notes && (
                        <Card title="Nota">
                            <p className="text-sm whitespace-pre-line text-ink-soft">{booking.notes}</p>
                        </Card>
                    )}

                    {!cancelled && (
                        <Form
                            action={`/salon/packages/${booking.id}/cancellation`}
                            method="post"
                            onBefore={confirmCancel}
                        >
                            {({ processing }) => (
                                <Button type="submit" variant="ghost" disabled={processing}>
                                    Cancelar la reserva
                                </Button>
                            )}
                        </Form>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}

function OutingCard({
    booking,
    stylists,
    outings,
    today,
}: {
    booking: SalonPackageBooking;
    stylists: SalonStylist[];
    outings: SalonOuting[];
    today: string;
}) {
    const [open, setOpen] = useState(false);
    const [team, setTeam] = useState<number[]>([]);

    return (
        <Card title="Servicio a domicilio">
            <ul className="divide-y divide-ink/10 text-sm">
                {outings.map((outing) => (
                    <li key={outing.id} className="py-3 first:pt-0">
                        <p className="font-semibold">
                            {salonDay(outing.outing_date)} · fuera {clock(outing.from_min)}–{clock(outing.to_min)}
                        </p>
                        <p className="text-ink-soft">{outing.address}</p>
                        <p className="text-ink-soft">Van {outingTeam(outing)}</p>
                        <div className="mt-2 flex flex-wrap gap-2">
                            {(outing.stylists ?? []).map((member) => {
                                const link = whatsapp(
                                    member.stylist?.phone,
                                    `Hola ${member.stylist?.name}, el ${salonDay(outing.outing_date)} salimos a domicilio de ${clock(outing.from_min)} a ${clock(outing.to_min)}: ${outing.address}. Van ${outingTeam(outing)}.`,
                                );

                                return link ? (
                                    <Button key={member.id} size="sm" href={link}>
                                        <MessageCircle className="size-4" aria-hidden />
                                        {member.stylist?.name}
                                    </Button>
                                ) : null;
                            })}
                            <Button
                                size="sm"
                                variant="ghost"
                                onClick={() => {
                                    if (window.confirm('¿Quitar la salida y liberar al equipo?')) {
                                        router.delete(`/salon/packages/${booking.id}/outings/${outing.id}`, {
                                            preserveScroll: true,
                                        });
                                    }
                                }}
                            >
                                <Trash2 className="size-4" aria-hidden />
                                Quitar
                            </Button>
                        </div>
                    </li>
                ))}
            </ul>
            {!open ? (
                <Button size="sm" onClick={() => setOpen(true)}>
                    <Plus className="size-4" aria-hidden />
                    Agendar salida
                </Button>
            ) : (
                <Form
                    action={`/salon/packages/${booking.id}/outings`}
                    method="post"
                    onSuccess={() => setOpen(false)}
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <div className="space-y-4 pt-3">
                            <Field label="Día" error={errors.date}>
                                <Input name="date" type="date" min={today} defaultValue={booking.event_date} required />
                            </Field>
                            <div className="grid grid-cols-2 gap-4">
                                <Field label="Salen" error={errors.from ?? errors.start}>
                                    <Input name="from" type="time" required />
                                </Field>
                                <Field label="Vuelven" error={errors.to}>
                                    <Input name="to" type="time" required />
                                </Field>
                            </div>
                            <Field label="Dirección" error={errors.address}>
                                <Input name="address" maxLength={255} required />
                            </Field>
                            <div>
                                <p className="mb-2 text-sm font-semibold">¿Quiénes van?</p>
                                <TeamPicker stylists={stylists} team={team} onChange={setTeam} />
                                {errors.team && (
                                    <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.team}</p>
                                )}
                            </div>
                            <p className="text-xs text-ink-soft">
                                Primero la salida; después agenda cada sesión dentro de ese horario.
                            </p>
                            <Button type="submit" variant="primary" disabled={processing || team.length === 0}>
                                Guardar salida
                            </Button>
                        </div>
                    )}
                </Form>
            )}
        </Card>
    );
}

function PersonLines({
    bookingId,
    person,
    lines,
    sessionOf,
    locked,
}: {
    bookingId: number;
    person: string;
    lines: SalonPackageLine[];
    sessionOf: (line: SalonPackageLine) => NonNullable<SalonPackageBooking['appointments']>[number] | undefined;
    locked: boolean;
}) {
    const free = lines.every((line) => !sessionOf(line));
    const remove = (line: SalonPackageLine, question: string) => {
        if (window.confirm(question)) {
            router.delete(`/salon/packages/${bookingId}/lines/${line.id}`, { preserveScroll: true });
        }
    };
    const error = usePage().props.errors.line;

    return (
        <div className="border-b border-ink/15 py-3 first:pt-0">
            <div className="flex items-center justify-between gap-3">
                <p className="font-semibold">{person}</p>
                {!locked && free && person !== 'Novia' && (
                    <Button size="sm" variant="ghost" onClick={() => remove(lines[0], `¿Quitar a ${person}?`)}>
                        <Trash2 className="size-4" aria-hidden />
                        Quitar
                    </Button>
                )}
            </div>
            <ul className="mt-1 space-y-2 text-sm">
                {lines.map((line) => {
                    const session = sessionOf(line);

                    return (
                        <li key={line.id} className="flex items-start justify-between gap-3">
                            <span className="min-w-0">
                                {line.service_name} {line.is_extra && <Badge tone="denim">Extra</Badge>}
                                {session ? (
                                    <Link
                                        href={`/salon/appointments/${session.id}`}
                                        className="block text-ink-soft underline underline-offset-4"
                                    >
                                        {salonDay(session.appointment_date)} · {clock(session.start_min)} ·{' '}
                                        {session.stylist?.name}
                                    </Link>
                                ) : (
                                    <span className="block text-ink-soft">Por agendar</span>
                                )}
                            </span>
                            <span className="flex shrink-0 items-center gap-2">
                                {session && (
                                    <Badge tone={statusTones[session.status]}>{statusLabels[session.status]}</Badge>
                                )}
                                <span className="tabular-nums">{money(line.price)}</span>
                                {!locked && !session && line.is_extra && (
                                    <button
                                        type="button"
                                        className="p-2 text-ink-soft hover:text-ink"
                                        aria-label={`Quitar ${line.service_name}`}
                                        onClick={() => remove(line, `¿Quitar ${line.service_name}?`)}
                                    >
                                        <Trash2 className="size-4" aria-hidden />
                                    </button>
                                )}
                            </span>
                        </li>
                    );
                })}
            </ul>
            {error && person === 'Novia' && <p className="mt-1 text-xs font-semibold text-thread-dark">{error}</p>}
        </div>
    );
}

function AddToBooking({
    bookingId,
    people,
    services,
}: {
    bookingId: number;
    people: string[];
    services: SalonService[];
}) {
    const action = `/salon/packages/${bookingId}/lines`;

    return (
        <div className="space-y-3 pt-3">
            <Form action={action} method="post" options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <>
                        <Button type="submit" size="sm" disabled={processing}>
                            <Plus className="size-4" aria-hidden />
                            Otra acompañante
                        </Button>
                        {errors.companions && (
                            <p className="mt-1 text-xs font-semibold text-thread-dark">{errors.companions}</p>
                        )}
                    </>
                )}
            </Form>
            <Form action={action} method="post" resetOnSuccess options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="grid items-end gap-2 sm:grid-cols-[1fr_1fr_auto]">
                        <Field label="Extra para" error={errors.person}>
                            <Select name="person">
                                {people.map((person) => (
                                    <option key={person} value={person}>
                                        {person}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label="Servicio extra" error={errors.service_id}>
                            <Select name="service_id" required defaultValue="">
                                <option value="" disabled>
                                    Elige
                                </option>
                                {services.map((service) => (
                                    <option key={service.id} value={service.id}>
                                        {service.name} · {money(service.price)}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Button type="submit" disabled={processing}>
                            Agregar
                        </Button>
                    </div>
                )}
            </Form>
        </div>
    );
}

function SessionForm({
    booking,
    pending,
    services,
    stylists,
    proposed,
    today,
}: {
    booking: SalonPackageBooking;
    pending: SalonPackageLine[];
    services: SalonService[];
    stylists: SalonStylist[];
    proposed: SalonPackageCommission[];
    today: string;
}) {
    const people = [...new Set(pending.map((line) => line.person))];
    const [person, setPerson] = useState(people[0]);
    const [chosen, setChosen] = useState<number[]>([]);
    const [stylistId, setStylistId] = useState(stylists[0]?.id ?? 0);
    const [commissions, setCommissions] = useState<Record<number, string>>({});
    const owner = useSeesCommissions();
    const mine = pending.filter((line) => line.person === person);
    const picked = mine.filter((line) => chosen.includes(line.id));
    const minutes = picked.reduce(
        (sum, line) => sum + (services.find((service) => service.id === line.service_id)?.duration_minutes ?? 0),
        0,
    );
    const written = picked.filter((line) => commissions[line.id]);

    return (
        <Card title="Agendar una sesión">
            <Form action={`/salon/packages/${booking.id}/sessions`} method="post" options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="¿Para quién?">
                                <Select
                                    value={person}
                                    onChange={(event) => {
                                        setPerson(event.target.value);
                                        setChosen([]);
                                    }}
                                >
                                    {people.map((option) => (
                                        <option key={option} value={option}>
                                            {option}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Field label="Especialista" error={errors.stylist_id}>
                                <Select
                                    name="stylist_id"
                                    value={String(stylistId)}
                                    onChange={(event) => setStylistId(Number(event.target.value))}
                                >
                                    {stylists.map((stylist) => (
                                        <option key={stylist.id} value={stylist.id}>
                                            {stylist.name}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>

                        <ul className="divide-y divide-ink/10 border-y border-ink/15">
                            {mine.map((line) => {
                                const fixed = proposed.find(
                                    (item) => item.service_id === line.service_id && item.stylist_id === stylistId,
                                );
                                const checked = chosen.includes(line.id);

                                return (
                                    <li key={line.id} className="py-2">
                                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                                            <input
                                                type="checkbox"
                                                className="size-5"
                                                checked={checked}
                                                onChange={() =>
                                                    setChosen(
                                                        checked
                                                            ? chosen.filter((id) => id !== line.id)
                                                            : [...chosen, line.id],
                                                    )
                                                }
                                            />
                                            {line.service_name}
                                            <span className="ml-auto tabular-nums">{money(line.price)}</span>
                                        </label>
                                        {owner && checked && (
                                            <Field label="Comisión fija (Bs)" className="ml-7">
                                                <Input
                                                    type="number"
                                                    inputMode="decimal"
                                                    min="0"
                                                    step="0.01"
                                                    value={commissions[line.id] ?? ''}
                                                    onChange={(event) =>
                                                        setCommissions({
                                                            ...commissions,
                                                            [line.id]: event.target.value,
                                                        })
                                                    }
                                                    placeholder={fixed ? fixed.amount : 'Proporcional'}
                                                />
                                            </Field>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                        {picked.map((line, index) => (
                            <input key={line.id} type="hidden" name={`lines[${index}]`} value={line.id} />
                        ))}
                        {written.map((line, index) => (
                            <span key={line.id}>
                                <input type="hidden" name={`commissions[${index}][line_id]`} value={line.id} />
                                <input
                                    type="hidden"
                                    name={`commissions[${index}][amount]`}
                                    value={commissions[line.id]}
                                />
                            </span>
                        ))}
                        {(errors.lines || errors.commissions) && (
                            <p className="text-xs font-semibold text-thread-dark">
                                {errors.lines ?? errors.commissions}
                            </p>
                        )}

                        <div className="grid grid-cols-2 gap-4">
                            <Field label="Día" error={errors.date}>
                                <Input name="date" type="date" min={today} required />
                            </Field>
                            <Field
                                label="Hora"
                                error={errors.start}
                                hint={minutes > 0 ? `Dura ${duration(minutes)}` : undefined}
                            >
                                <Input name="start" type="time" required />
                            </Field>
                        </div>

                        <Button type="submit" variant="primary" disabled={processing || picked.length === 0}>
                            Agendar sesión
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function MoneyForm({
    title,
    action,
    methods,
    amount,
    button,
    reason = false,
}: {
    title: string;
    action: string;
    methods: SalonMethod[];
    amount: string;
    button: string;
    reason?: boolean;
}) {
    return (
        <Card title={title}>
            <Form key={amount} action={action} method="post" options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="space-y-3">
                        <Field label="Monto (Bs)" error={errors.amount}>
                            <Input
                                name="amount"
                                type="number"
                                inputMode="decimal"
                                min="0.01"
                                step="0.01"
                                defaultValue={amount}
                                required
                            />
                        </Field>
                        <Field label="Cómo" error={errors.method}>
                            <Select name="method" defaultValue={methods[0]}>
                                {methods.map((method) => (
                                    <option key={method} value={method}>
                                        {methodLabels[method]}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label={reason ? 'Motivo' : 'Nota (opcional)'} error={errors.note}>
                            <Input name="note" maxLength={255} required={reason} />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing}>
                            {button}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
