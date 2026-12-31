import { useState } from 'react';
import { Form, Link, router } from '@inertiajs/react';
import {
    CalendarPlus,
    Check,
    CircleSlash,
    House,
    ImageIcon,
    MessageCircle,
    UserX,
    Wallet,
    X,
    Gift,
} from 'lucide-react';
import AgendaImage from '@/components/AgendaImage';
import ClientSearch from '@/components/ClientSearch';
import TeamPicker from '@/components/TeamPicker';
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
    useConfirm,
} from '@/components/ui';
import { money, whatsapp } from '@/lib/format';
import {
    addDays,
    clock,
    doesService,
    duration,
    methodLabels,
    outingTeam,
    salonDay,
    sourceLabels,
    statusLabels,
    statusTones,
} from '@/lib/salon';
import type {
    SalonAppointment,
    SalonBlock,
    SalonClient,
    SalonMethod,
    SalonOuting,
    SalonService,
    SalonSettings,
    SalonSource,
    SalonStylist,
} from '@/types';

type Props = {
    date: string;
    stylistId: number;
    appointments: SalonAppointment[];
    stylists: SalonStylist[];
    services: SalonService[];
    settings: SalonSettings;
    sources: SalonSource[];
    methods: SalonMethod[];
    clients: SalonClient[];
    storefront: string;
    outings: SalonOuting[];
    blocks: SalonBlock[];
};

export default function Index({
    date,
    stylistId,
    appointments,
    stylists,
    services,
    settings,
    sources,
    methods,
    clients,
    outings,
    blocks,
}: Props) {
    const [booking, setBooking] = useState(false);
    const [picture, setPicture] = useState(
        () => typeof window !== 'undefined' && new URLSearchParams(window.location.search).has('image'),
    );

    const [onlyPackages, setOnlyPackages] = useState(false);
    const hasPackages = appointments.some((appointment) => appointment.package_booking_id);
    // En la pestaña de paquetes las sesiones van juntas por evento.
    const listed =
        hasPackages && onlyPackages
            ? appointments
                  .filter((appointment) => appointment.package_booking_id)
                  .sort((a, b) => a.package_booking_id! - b.package_booking_id! || a.start_min - b.start_min)
            : appointments;

    function goTo(nextDate: string, nextStylist = stylistId) {
        const query = new URLSearchParams({ date: nextDate });
        if (nextStylist > 0) {
            query.set('stylist_id', String(nextStylist));
        }

        router.get(`/salon/agenda?${query.toString()}`, {}, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout title="Agenda del salón">
            <PageHeader
                title="Agenda"
                description={salonDay(date)}
                actions={
                    <>
                        <Button onClick={() => setPicture((current) => !current)}>
                            <ImageIcon className="size-4" aria-hidden />
                            Imagen
                        </Button>
                        {booking ? (
                            <Button onClick={() => setBooking(false)}>
                                <X className="size-4" aria-hidden />
                                Cerrar
                            </Button>
                        ) : (
                            <Button variant="primary" onClick={() => setBooking(true)}>
                                <CalendarPlus className="size-4" aria-hidden />
                                Nueva cita
                            </Button>
                        )}
                    </>
                }
            />

            <Card className="mb-5">
                <div className="grid gap-3 sm:grid-cols-[1fr_1fr_auto]">
                    <Field label="Día">
                        <Input type="date" value={date} onChange={(event) => goTo(event.target.value)} />
                    </Field>
                    <Field label="Especialista">
                        <Select value={String(stylistId)} onChange={(event) => goTo(date, Number(event.target.value))}>
                            <option value="0">Todas</option>
                            {stylists.map((stylist) => (
                                <option key={stylist.id} value={stylist.id}>
                                    {stylist.name}
                                </option>
                            ))}
                        </Select>
                    </Field>
                    <div className="flex items-end gap-2">
                        <Button onClick={() => goTo(addDays(date, -1))}>Ayer</Button>
                        <Button onClick={() => goTo(addDays(date, 1))}>Mañana</Button>
                    </div>
                </div>
            </Card>

            {picture && (
                <AgendaImage
                    date={date}
                    title={settings.name}
                    appointments={appointments}
                    outings={outings}
                    blocks={blocks}
                    group={settings.whatsapp_group}
                />
            )}

            <Unavailable outings={outings} blocks={blocks} />

            {booking && (
                <ManualBooking
                    date={date}
                    stylists={stylists}
                    services={services}
                    sources={sources}
                    methods={methods}
                    clients={clients}
                    minDeposit={Number(settings.min_deposit)}
                    onDone={() => setBooking(false)}
                />
            )}

            <div className={`space-y-3 ${booking ? 'mt-6' : ''}`}>
                {hasPackages && (
                    <div className="flex gap-2">
                        <Button variant={onlyPackages ? 'secondary' : 'primary'} onClick={() => setOnlyPackages(false)}>
                            Todas
                        </Button>
                        <Button variant={onlyPackages ? 'primary' : 'secondary'} onClick={() => setOnlyPackages(true)}>
                            <Gift className="size-4" aria-hidden />
                            Paquetes
                        </Button>
                    </div>
                )}
                {appointments.length === 0 ? (
                    <Card>
                        <EmptyState
                            title="Este día no tiene citas"
                            hint="Las reservas de la página llegan solas; las de WhatsApp las cargas con «Nueva cita»."
                        />
                    </Card>
                ) : (
                    listed.map((appointment) => (
                        <AppointmentRow key={appointment.id} appointment={appointment} settings={settings} />
                    ))
                )}
            </div>
        </AppLayout>
    );
}

function Unavailable({ outings, blocks }: { outings: SalonOuting[]; blocks: SalonBlock[] }) {
    if (outings.length === 0 && blocks.length === 0) {
        return null;
    }

    return (
        <Card title="No disponibles este día" className="mb-5">
            <ul className="divide-y divide-ink/10 text-sm">
                {outings.map((outing) => (
                    <li key={`outing-${outing.id}`} className="py-2">
                        <Link
                            href={
                                outing.appointment_id
                                    ? `/salon/appointments/${outing.appointment_id}`
                                    : `/salon/packages/${outing.package_booking_id}`
                            }
                            className="block underline-offset-4 hover:underline"
                        >
                            <span className="font-semibold tabular-nums">
                                {clock(outing.from_min)}–{clock(outing.to_min)} · {outingTeam(outing)}
                            </span>
                            <span className="block text-ink-soft">
                                A domicilio · {outing.appointment?.client_name ?? outing.package_booking?.client_name} ·{' '}
                                {outing.address}
                            </span>
                        </Link>
                    </li>
                ))}
                {blocks.map((block) => (
                    <li key={`block-${block.id}`} className="py-2">
                        <span className="font-semibold tabular-nums">
                            {block.start_min === null || block.end_min === null
                                ? 'Todo el día'
                                : `${clock(block.start_min)}–${clock(block.end_min)}`}{' '}
                            · {block.stylist?.name ?? 'Todo el salón'}
                        </span>
                        {block.reason && <span className="block text-ink-soft">{block.reason}</span>}
                    </li>
                ))}
            </ul>
        </Card>
    );
}

function AppointmentRow({ appointment, settings }: { appointment: SalonAppointment; settings: SalonSettings }) {
    const confirmCancel = useConfirm('¿Cancelar esta cita y liberar el horario?');
    const confirmNoShow = useConfirm('¿Anotar que la clienta no llegó?');

    const reminder = whatsapp(
        appointment.client_phone,
        `Hola ${appointment.client_name}, te recordamos tu cita en ${settings.name} el ${salonDay(
            appointment.appointment_date,
        )} a las ${clock(appointment.start_min)}. ¡Te esperamos!`,
    );
    const items = appointment.items ?? [];

    return (
        <Card>
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                    <p className="font-display text-lg font-bold tabular-nums">
                        {clock(appointment.start_min)}–{clock(appointment.end_min)}
                        <span className="ml-2 text-sm font-normal text-ink-soft">
                            {duration(appointment.end_min - appointment.start_min)}
                        </span>
                    </p>
                    <p className="mt-0.5 font-semibold">
                        <Link
                            href={`/salon/appointments/${appointment.id}`}
                            className="underline-offset-4 hover:underline"
                        >
                            {appointment.client_name}
                        </Link>
                        <span className="ml-2 text-xs font-normal text-ink-soft">{appointment.code}</span>
                    </p>
                    <p className="mt-0.5 text-sm text-ink-soft">
                        {appointment.stylist?.name ?? 'Sin especialista'} ·{' '}
                        {items
                            .filter((item) => !item.is_assistant)
                            .map((item) => item.service_name)
                            .join(', ') || 'Sin servicios'}
                    </p>
                    {appointment.outing && (
                        <p className="mt-0.5 text-sm text-ink-soft">
                            {appointment.outing.address} · van {outingTeam(appointment.outing)} · fuera{' '}
                            {clock(appointment.outing.from_min)}–{clock(appointment.outing.to_min)}
                        </p>
                    )}
                    <div className="mt-2 flex flex-wrap gap-1.5">
                        {appointment.outing && <Badge tone="ochre">A domicilio</Badge>}
                        <Badge tone={statusTones[appointment.status]}>{statusLabels[appointment.status]}</Badge>
                        <Badge tone="ink">{sourceLabels[appointment.source]}</Badge>
                        {appointment.package_booking_id && (
                            <Badge tone="ochre">Paquete · {appointment.person_label}</Badge>
                        )}
                        {appointment.campaign && <Badge tone="denim">{appointment.campaign}</Badge>}
                    </div>
                </div>

                <div className="text-right">
                    <p className="font-display text-xl font-bold tabular-nums">{money(appointment.total)}</p>
                    {Number(appointment.paid_amount) > 0 && (
                        <p className="text-xs text-ink-soft">Cobrado {money(appointment.paid_amount)}</p>
                    )}
                </div>
            </div>

            <div className="mt-4 flex flex-wrap gap-2 border-t border-ink/15 pt-4">
                {reminder && (
                    <Button size="sm" href={reminder}>
                        <MessageCircle className="size-4" aria-hidden />
                        Recordar
                    </Button>
                )}

                {appointment.status !== 'completed' && !appointment.package_booking_id && (
                    <Button size="sm" variant="primary" href={`/salon/appointments/${appointment.id}`}>
                        <Wallet className="size-4" aria-hidden />
                        Cobrar
                    </Button>
                )}

                {appointment.status !== 'completed' && appointment.package_booking_id && (
                    <>
                        <Button size="sm" variant="primary" href={`/salon/appointments/${appointment.id}`}>
                            <Check className="size-4" aria-hidden />
                            Marcar hecha
                        </Button>
                        <Button size="sm" href={`/salon/packages/${appointment.package_booking_id}`}>
                            <Gift className="size-4" aria-hidden />
                            Ver paquete
                        </Button>
                    </>
                )}

                {(appointment.status === 'pending' || appointment.status === 'pending_deposit') &&
                    Number(appointment.paid_amount) < Number(appointment.deposit_required) && (
                        <Button size="sm" href={`/salon/appointments/${appointment.id}`}>
                            <Wallet className="size-4" aria-hidden />
                            Cobrar anticipo{' '}
                            {money(Number(appointment.deposit_required) - Number(appointment.paid_amount))}
                        </Button>
                    )}

                {(appointment.status === 'pending' || appointment.status === 'pending_deposit') &&
                    Number(appointment.paid_amount) >= Number(appointment.deposit_required) && (
                        <Form action={`/salon/appointments/${appointment.id}`} method="patch">
                            {({ processing }) => (
                                <>
                                    <input type="hidden" name="status" value="confirmed" />
                                    <Button type="submit" size="sm" disabled={processing}>
                                        <Check className="size-4" aria-hidden />
                                        Confirmar
                                    </Button>
                                </>
                            )}
                        </Form>
                    )}

                {appointment.status !== 'completed' &&
                    appointment.status !== 'cancelled' &&
                    appointment.status !== 'no_show' && (
                        <>
                            <Form
                                action={`/salon/appointments/${appointment.id}`}
                                method="patch"
                                onBefore={confirmNoShow}
                            >
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="status" value="no_show" />
                                        <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                            <UserX className="size-4" aria-hidden />
                                            No asistió
                                        </Button>
                                    </>
                                )}
                            </Form>

                            <Form
                                action={`/salon/appointments/${appointment.id}`}
                                method="patch"
                                onBefore={confirmCancel}
                            >
                                {({ processing }) => (
                                    <>
                                        <input type="hidden" name="status" value="cancelled" />
                                        <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                            <CircleSlash className="size-4" aria-hidden />
                                            Cancelar
                                        </Button>
                                    </>
                                )}
                            </Form>
                        </>
                    )}
            </div>
        </Card>
    );
}

function ManualBooking({
    date,
    stylists,
    services,
    sources,
    methods,
    clients,
    minDeposit,
    onDone,
}: {
    date: string;
    stylists: SalonStylist[];
    services: SalonService[];
    sources: SalonSource[];
    methods: SalonMethod[];
    clients: SalonClient[];
    minDeposit: number;
    onDone: () => void;
}) {
    const [chosen, setChosen] = useState<number[]>([]);
    const [method, setMethod] = useState<SalonMethod>('qr');
    const [deposit, setDeposit] = useState('');
    const [noDeposit, setNoDeposit] = useState(false);
    const [atHome, setAtHome] = useState(false);
    const [team, setTeam] = useState<number[]>([]);
    const [client, setClient] = useState({ name: '', phone: '' });
    const total = services
        .filter((service) => chosen.includes(service.id))
        .reduce((sum, service) => sum + Number(service.price), 0);
    const minutes = services
        .filter((service) => chosen.includes(service.id))
        .reduce((sum, service) => sum + service.duration_minutes, 0);
    // La misma regla que el servidor: la seña de cada servicio, nunca menos que
    // el mínimo del salón y nunca más que la cuenta.
    const required = Math.min(
        Math.max(
            services
                .filter((service) => chosen.includes(service.id))
                .reduce((sum, service) => sum + Number(service.deposit_amount), 0),
            minDeposit,
        ),
        total,
    );

    function toggle(id: number) {
        setChosen((current) => (current.includes(id) ? current.filter((value) => value !== id) : [...current, id]));
    }

    return (
        <Card title="Nueva cita a mano">
            <p className="mb-4 text-sm text-ink-soft">
                Para la clienta que llamó por WhatsApp o que llegó al salón. Cobra el anticipo antes de guardar, o marca
                que va sin anticipo.
            </p>

            <Form action="/salon/appointments" method="post" onSuccess={onDone}>
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <fieldset>
                            <legend className="mb-2 text-sm font-semibold text-ink">Servicios</legend>
                            <div className="flex flex-wrap gap-2">
                                {services.map((service) => {
                                    const active = chosen.includes(service.id);

                                    return (
                                        <button
                                            key={service.id}
                                            type="button"
                                            onClick={() => toggle(service.id)}
                                            className={`border px-3 py-2 text-xs font-semibold transition-colors ${
                                                active
                                                    ? 'border-denim bg-denim text-paper'
                                                    : 'border-ink/20 bg-paper text-ink-soft hover:border-ink hover:text-ink'
                                            }`}
                                        >
                                            {service.name}
                                            <span className="ml-1.5 font-normal">
                                                {duration(service.duration_minutes)}
                                            </span>
                                        </button>
                                    );
                                })}
                            </div>
                            {chosen.map((id) => (
                                <input key={id} type="hidden" name="services[]" value={id} />
                            ))}
                            {errors.services && (
                                <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.services}</p>
                            )}
                            {chosen.length > 0 && (
                                <p className="mt-2 text-sm text-ink-soft">
                                    {duration(minutes)} · {money(total)}
                                </p>
                            )}
                        </fieldset>

                        <ClientSearch
                            clients={clients}
                            value={client}
                            onChange={setClient}
                            errors={{ name: errors.name, phone: errors.phone }}
                            phoneRequired
                        />

                        <div className="grid gap-4 md:grid-cols-4">
                            <Field label="Día" error={errors.date}>
                                <Input type="date" name="date" defaultValue={date} required />
                            </Field>
                            <Field label="Hora" error={errors.start}>
                                <Input type="time" step={900} name="start" defaultValue="09:00" required />
                            </Field>
                            <Field label="Especialista" error={errors.stylist_id} className={atHome ? 'hidden' : ''}>
                                <Select name="stylist_id" defaultValue="0">
                                    <option value="0">Cualquiera (la que esté libre)</option>
                                    {stylists
                                        .filter((stylist) => chosen.every((id) => doesService(stylist, id)))
                                        .map((stylist) => (
                                            <option key={stylist.id} value={stylist.id}>
                                                {stylist.name}
                                            </option>
                                        ))}
                                </Select>
                            </Field>
                            <Field label="¿Cómo llegó?" error={errors.source}>
                                <Select name="source" defaultValue="whatsapp">
                                    {sources.map((source) => (
                                        <option key={source} value={source}>
                                            {sourceLabels[source]}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>

                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                            <input
                                type="checkbox"
                                className="size-5"
                                checked={atHome}
                                onChange={(event) => setAtHome(event.target.checked)}
                            />
                            <House className="size-4" aria-hidden />
                            A domicilio
                        </label>

                        {atHome && (
                            <fieldset className="space-y-4 border border-ink/20 p-4">
                                <input type="hidden" name="at_home" value="1" />
                                <legend className="px-1 text-sm font-semibold">Servicio a domicilio</legend>
                                <Field label="Dirección" error={errors.address}>
                                    <Input name="address" maxLength={255} required />
                                </Field>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field
                                        label="Cuánto dura allá"
                                        error={errors.duration}
                                        hint="Horas:minutos, con todas trabajando. Vacío suma los servicios."
                                    >
                                        <Input name="duration" placeholder="3:00" inputMode="numeric" />
                                    </Field>
                                    <Field label="Viaje de ida (minutos)" error={errors.travel_minutes}>
                                        <Input
                                            name="travel_minutes"
                                            type="number"
                                            min={0}
                                            max={480}
                                            defaultValue={30}
                                            required
                                        />
                                    </Field>
                                </div>
                                <div>
                                    <p className="mb-2 text-sm font-semibold">¿Quiénes van?</p>
                                    <TeamPicker stylists={stylists} team={team} onChange={setTeam} />
                                    {errors.team && (
                                        <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.team}</p>
                                    )}
                                </div>
                            </fieldset>
                        )}

                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                            <input
                                type="checkbox"
                                className="size-5"
                                checked={noDeposit}
                                onChange={(event) => setNoDeposit(event.target.checked)}
                            />
                            Sin anticipo
                        </label>
                        {noDeposit && <input type="hidden" name="no_deposit" value="1" />}

                        <fieldset
                            className="border border-ochre/50 bg-ochre/5 p-4"
                            hidden={noDeposit}
                            disabled={noDeposit}
                        >
                            <legend className="px-1 text-sm font-semibold text-ink">
                                Anticipo {chosen.length > 0 && `· mínimo ${money(required)}`}
                            </legend>
                            <div className="grid gap-4 md:grid-cols-[10rem_1fr]">
                                <Field label="Monto (Bs)" error={errors.deposit_amount}>
                                    <Input
                                        type="number"
                                        inputMode="decimal"
                                        min={required}
                                        max={total || undefined}
                                        step="0.01"
                                        name="deposit_amount"
                                        value={deposit}
                                        onChange={(event) => setDeposit(event.target.value)}
                                        placeholder={required ? required.toFixed(2) : '0.00'}
                                        required
                                    />
                                </Field>
                                <div>
                                    <p className="mb-2 text-sm font-semibold">¿Cómo pagó?</p>
                                    <input type="hidden" name="deposit_method" value={method} />
                                    <div className="flex flex-wrap gap-2">
                                        {methods.map((option) => (
                                            <button
                                                key={option}
                                                type="button"
                                                aria-pressed={method === option}
                                                onClick={() => setMethod(option)}
                                                className={`min-h-11 border px-3 py-2 text-sm font-semibold ${
                                                    method === option
                                                        ? 'border-denim bg-denim text-paper'
                                                        : 'border-ink/25 text-ink hover:border-ink'
                                                }`}
                                            >
                                                {methodLabels[option]}
                                            </button>
                                        ))}
                                    </div>
                                    {errors.deposit_method && (
                                        <p className="mt-1 text-xs font-semibold text-thread-dark">
                                            {errors.deposit_method}
                                        </p>
                                    )}
                                </div>
                            </div>
                            <Field label="Referencia (opcional)" error={errors.deposit_note} className="mt-4">
                                <Input name="deposit_note" maxLength={200} placeholder="N.º de comprobante del QR" />
                            </Field>
                        </fieldset>

                        <Field label="Nota (opcional)" error={errors.notes}>
                            <Textarea name="notes" rows={2} maxLength={400} />
                        </Field>

                        <Button type="submit" variant="primary" disabled={processing || chosen.length === 0}>
                            <CalendarPlus className="size-4" aria-hidden />
                            {processing ? 'Agendando…' : 'Agendar cita'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
