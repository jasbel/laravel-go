import { useState } from 'react';
import { Form, Link, router } from '@inertiajs/react';
import { CalendarPlus, Check, CircleSlash, MessageCircle, UserX, Wallet, X } from 'lucide-react';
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
import { addDays, clock, duration, salonDay, sourceLabels, statusLabels, statusTones } from '@/lib/salon';
import type { SalonAppointment, SalonService, SalonSettings, SalonSource, SalonStylist } from '@/types';

type Props = {
    date: string;
    stylistId: number;
    appointments: SalonAppointment[];
    stylists: SalonStylist[];
    services: SalonService[];
    settings: SalonSettings;
    sources: SalonSource[];
    storefront: string;
};

export default function Index({ date, stylistId, appointments, stylists, services, settings, sources }: Props) {
    const [booking, setBooking] = useState(false);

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
                    booking ? (
                        <Button onClick={() => setBooking(false)}>
                            <X className="size-4" aria-hidden />
                            Cerrar
                        </Button>
                    ) : (
                        <Button variant="primary" onClick={() => setBooking(true)}>
                            <CalendarPlus className="size-4" aria-hidden />
                            Nueva cita
                        </Button>
                    )
                }
            />

            <Card className="mb-5">
                <div className="grid gap-3 sm:grid-cols-[1fr_1fr_auto]">
                    <Field label="Día">
                        <Input type="date" value={date} onChange={(event) => goTo(event.target.value)} />
                    </Field>
                    <Field label="Estilista">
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

            {booking && (
                <ManualBooking
                    date={date}
                    stylists={stylists}
                    services={services}
                    sources={sources}
                    onDone={() => setBooking(false)}
                />
            )}

            <div className={`space-y-3 ${booking ? 'mt-6' : ''}`}>
                {appointments.length === 0 ? (
                    <Card>
                        <EmptyState
                            title="Este día no tiene citas"
                            hint="Las reservas de la página llegan solas; las de WhatsApp las cargas con «Nueva cita»."
                        />
                    </Card>
                ) : (
                    appointments.map((appointment) => (
                        <AppointmentRow key={appointment.id} appointment={appointment} settings={settings} />
                    ))
                )}
            </div>
        </AppLayout>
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
                        {appointment.stylist?.name ?? 'Sin estilista'} ·{' '}
                        {items.map((item) => item.service_name).join(', ') || 'Sin servicios'}
                    </p>
                    <div className="mt-2 flex flex-wrap gap-1.5">
                        <Badge tone={statusTones[appointment.status]}>{statusLabels[appointment.status]}</Badge>
                        <Badge tone="ink">{sourceLabels[appointment.source]}</Badge>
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

                {appointment.status !== 'completed' && (
                    <Button size="sm" variant="primary" href={`/salon/appointments/${appointment.id}`}>
                        <Wallet className="size-4" aria-hidden />
                        Cobrar
                    </Button>
                )}

                {(appointment.status === 'pending' || appointment.status === 'pending_deposit') && (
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
    onDone,
}: {
    date: string;
    stylists: SalonStylist[];
    services: SalonService[];
    sources: SalonSource[];
    onDone: () => void;
}) {
    const [chosen, setChosen] = useState<number[]>([]);
    const total = services
        .filter((service) => chosen.includes(service.id))
        .reduce((sum, service) => sum + Number(service.price), 0);
    const minutes = services
        .filter((service) => chosen.includes(service.id))
        .reduce((sum, service) => sum + service.duration_minutes, 0);

    function toggle(id: number) {
        setChosen((current) => (current.includes(id) ? current.filter((value) => value !== id) : [...current, id]));
    }

    return (
        <Card title="Nueva cita a mano">
            <p className="mb-4 text-sm text-ink-soft">
                Para la clienta que llamó por WhatsApp o que llegó al salón. No pide seña: ya estás hablando con ella.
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

                        <div className="grid gap-4 md:grid-cols-2">
                            <Field label="Nombre de la clienta" error={errors.name}>
                                <Input name="name" required maxLength={150} />
                            </Field>
                            <Field label="WhatsApp (8 dígitos)" error={errors.phone}>
                                <Input name="phone" inputMode="numeric" required placeholder="70712345" />
                            </Field>
                        </div>

                        <div className="grid gap-4 md:grid-cols-4">
                            <Field label="Día" error={errors.date}>
                                <Input type="date" name="date" defaultValue={date} required />
                            </Field>
                            <Field label="Hora" error={errors.start}>
                                <Input type="time" step={900} name="start" defaultValue="09:00" required />
                            </Field>
                            <Field label="Estilista" error={errors.stylist_id}>
                                <Select name="stylist_id" defaultValue={String(stylists[0]?.id ?? '')} required>
                                    {stylists.map((stylist) => (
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
