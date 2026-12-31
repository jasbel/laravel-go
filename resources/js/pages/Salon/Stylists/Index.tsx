import { useState } from 'react';
import { Form } from '@inertiajs/react';
import { CalendarOff, Clock, MessageCircle, Pencil, Scissors, Trash2, UserPlus, X } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Select, useConfirm } from '@/components/ui';
import { money, whatsapp } from '@/lib/format';
import { clock, salonDay, salonToday, weekdays } from '@/lib/salon';
import type { SalonBlock, SalonService, SalonStylist, SalonStylistHours, SalonStylistService } from '@/types';

type Props = {
    stylists: SalonStylist[];
    blocks: SalonBlock[];
    weekdays: string[];
    services: SalonService[];
};

export default function Index({ stylists, blocks, services }: Props) {
    const [editing, setEditing] = useState<SalonStylist | null>(null);
    const [creating, setCreating] = useState(false);
    const [hoursFor, setHoursFor] = useState<SalonStylist | null>(null);
    const [servicesFor, setServicesFor] = useState<number | null>(null);
    const confirmDelete = useConfirm('¿Eliminar a esta especialista?');
    const confirmBlock = useConfirm('¿Quitar este bloqueo?');

    const open = editing !== null || creating;

    function close() {
        setEditing(null);
        setCreating(false);
    }

    return (
        <AppLayout title="Especialistas">
            <PageHeader
                title="Especialistas"
                description="Quién atiende, qué porcentaje de comisión cobra, su horario de la semana y los días en que no está."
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
                            <UserPlus className="size-4" aria-hidden />
                            Nueva especialista
                        </Button>
                    )
                }
            />

            {open && <StylistForm stylist={editing} onDone={close} />}

            <div className={`space-y-4 ${open ? 'mt-6' : ''}`}>
                {stylists.length === 0 && (
                    <Card>
                        <EmptyState
                            title="Todavía no hay especialistas"
                            hint="Carga al menos una con su horario: sin horario la página no tiene turnos que ofrecer."
                        />
                    </Card>
                )}

                {stylists.map((stylist) => {
                    const chat = whatsapp(stylist.phone, `Hola ${stylist.name}, te escribo del salón.`);

                    return (
                        <Card key={stylist.id}>
                            <div className="flex flex-wrap items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <p className="flex items-center gap-2 font-display text-lg font-bold">
                                        <span
                                            aria-hidden
                                            className="size-3 shrink-0 rounded-full"
                                            style={{ backgroundColor: stylist.color }}
                                        />
                                        {stylist.name}
                                    </p>
                                    <p className="mt-0.5 text-sm text-ink-soft">
                                        {stylist.specialty ?? 'Sin especialidad anotada'} · Comisión{' '}
                                        {Number(stylist.commission_rate)} % ·{' '}
                                        {stylist.services?.length
                                            ? `${stylist.services.length} servicios anotados`
                                            : 'Hace todos los servicios'}
                                    </p>
                                    <div className="mt-2 flex flex-wrap gap-1.5">
                                        {stylist.active ? (
                                            <Badge tone="moss">Trabajando</Badge>
                                        ) : (
                                            <Badge tone="ink">Dada de baja</Badge>
                                        )}
                                        {stylist.accepts_online_booking ? (
                                            <Badge tone="denim">Toma reservas por internet</Badge>
                                        ) : (
                                            <Badge tone="ochre">Solo agenda interna</Badge>
                                        )}
                                    </div>
                                </div>

                                <div className="flex flex-wrap gap-2">
                                    {chat && (
                                        <Button size="sm" href={chat}>
                                            <MessageCircle className="size-4" aria-hidden />
                                            WhatsApp
                                        </Button>
                                    )}
                                    <Button
                                        size="sm"
                                        onClick={() => setHoursFor(hoursFor?.id === stylist.id ? null : stylist)}
                                    >
                                        <Clock className="size-4" aria-hidden />
                                        Horario
                                    </Button>
                                    <Button
                                        size="sm"
                                        onClick={() => setServicesFor(servicesFor === stylist.id ? null : stylist.id)}
                                    >
                                        <Scissors className="size-4" aria-hidden />
                                        Servicios
                                    </Button>
                                    <Button
                                        size="sm"
                                        variant="ghost"
                                        onClick={() => {
                                            setCreating(false);
                                            setEditing(stylist);
                                        }}
                                    >
                                        <Pencil className="size-4" aria-hidden />
                                        Editar
                                    </Button>
                                    <Form
                                        action={`/salon/stylists/${stylist.id}`}
                                        method="delete"
                                        onBefore={confirmDelete}
                                    >
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                                <Trash2 className="size-4" aria-hidden />
                                            </Button>
                                        )}
                                    </Form>
                                </div>
                            </div>

                            <WeekSummary hours={stylist.hours ?? []} />

                            {hoursFor?.id === stylist.id && (
                                <HoursForm stylist={stylist} onDone={() => setHoursFor(null)} />
                            )}

                            {servicesFor === stylist.id && (
                                <ServicesForm
                                    stylist={stylist}
                                    services={services}
                                    onDone={() => setServicesFor(null)}
                                />
                            )}
                        </Card>
                    );
                })}
            </div>

            <Card title="Días y ratos sin atención" className="mt-6">
                <p className="mb-4 text-sm text-ink-soft">
                    Un feriado, un viaje o una capacitación. Sin especialista cierra todo el salón; con especialista le
                    tapa solo a ella.
                </p>

                {blocks.length === 0 ? (
                    <p className="text-sm text-ink-soft">No hay bloqueos de hoy en adelante.</p>
                ) : (
                    <ul className="divide-y divide-ink/10 border-y border-ink/15">
                        {blocks.map((block) => (
                            <li key={block.id} className="flex items-start justify-between gap-3 py-3">
                                <div className="min-w-0">
                                    <p className="font-semibold">
                                        {salonDay(block.block_date)}
                                        {block.start_min !== null && block.end_min !== null
                                            ? ` · ${clock(block.start_min)}–${clock(block.end_min)}`
                                            : ' · todo el día'}
                                    </p>
                                    <p className="mt-0.5 text-sm text-ink-soft">
                                        {block.stylist ? block.stylist.name : 'Todo el salón'}
                                        {block.reason ? ` — ${block.reason}` : ''}
                                    </p>
                                </div>
                                <Form action={`/salon/blocks/${block.id}`} method="delete" onBefore={confirmBlock}>
                                    {({ processing }) => (
                                        <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                            <Trash2 className="size-4" aria-hidden />
                                        </Button>
                                    )}
                                </Form>
                            </li>
                        ))}
                    </ul>
                )}

                <BlockForm stylists={stylists} />
            </Card>
        </AppLayout>
    );
}

function WeekSummary({ hours }: { hours: SalonStylistHours[] }) {
    const byDay = new Map(hours.map((shift) => [shift.weekday, shift]));

    return (
        <div className="mt-4 grid grid-cols-2 gap-2 border-t border-ink/15 pt-4 sm:grid-cols-4 lg:grid-cols-7">
            {weekdays.map((name, weekday) => {
                const shift = byDay.get(weekday);

                return (
                    <div key={name} className="text-xs">
                        <span className="block font-semibold tracking-wider text-ink-soft uppercase">
                            {name.slice(0, 3)}
                        </span>
                        {shift && shift.active ? (
                            <>
                                <span className="block font-semibold tabular-nums">
                                    {clock(shift.start_min)}–{clock(shift.end_min)}
                                </span>
                                {shift.break_start_min !== null && shift.break_end_min !== null && (
                                    <span className="block text-ink-soft tabular-nums">
                                        corta {clock(shift.break_start_min)}–{clock(shift.break_end_min)}
                                    </span>
                                )}
                            </>
                        ) : (
                            <span className="block text-ink-soft">Libre</span>
                        )}
                    </div>
                );
            })}
        </div>
    );
}

function StylistForm({ stylist, onDone }: { stylist: SalonStylist | null; onDone: () => void }) {
    const editing = stylist !== null;

    return (
        <Card title={editing ? `Editar ${stylist.name}` : 'Nueva especialista'}>
            <Form
                action={editing ? `/salon/stylists/${stylist.id}` : '/salon/stylists'}
                method={editing ? 'patch' : 'post'}
                onSuccess={onDone}
            >
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <div className="grid gap-4 md:grid-cols-2">
                            <Field label="Nombre" error={errors.name}>
                                <Input name="name" defaultValue={stylist?.name ?? ''} required maxLength={120} />
                            </Field>
                            <Field label="Celular (8 dígitos)" error={errors.phone}>
                                <Input
                                    name="phone"
                                    inputMode="numeric"
                                    defaultValue={stylist?.phone ?? ''}
                                    placeholder="70712345"
                                />
                            </Field>
                        </div>

                        <div className="grid gap-4 md:grid-cols-3">
                            <Field label="Especialidad" error={errors.specialty}>
                                <Input
                                    name="specialty"
                                    defaultValue={stylist?.specialty ?? ''}
                                    maxLength={120}
                                    placeholder="Color y mechas"
                                />
                            </Field>
                            <Field
                                label="Comisión (%)"
                                error={errors.commission_rate}
                                hint="Lo que se lleva de cada servicio que hace."
                            >
                                <Input
                                    name="commission_rate"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    max="100"
                                    step="0.01"
                                    defaultValue={stylist?.commission_rate ?? '40'}
                                    required
                                />
                            </Field>
                            <Field label="Color en la agenda" error={errors.color}>
                                <Input
                                    name="color"
                                    type="color"
                                    defaultValue={stylist?.color ?? '#0f766e'}
                                    className="h-11 p-1"
                                />
                            </Field>
                        </div>

                        <div className="flex flex-wrap gap-5">
                            <label className="flex items-center gap-3 text-sm font-semibold">
                                <input
                                    type="checkbox"
                                    name="active"
                                    defaultChecked={stylist?.active ?? true}
                                    className="size-5 accent-thread"
                                />
                                Está trabajando
                            </label>
                            <label className="flex items-center gap-3 text-sm font-semibold">
                                <input
                                    type="checkbox"
                                    name="accepts_online_booking"
                                    defaultChecked={stylist?.accepts_online_booking ?? true}
                                    className="size-5 accent-thread"
                                />
                                Puede recibir reservas por internet
                            </label>
                        </div>

                        <Button type="submit" variant="primary" disabled={processing}>
                            {processing ? 'Guardando…' : editing ? 'Guardar cambios' : 'Agregar especialista'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

type Pay = 'usual' | 'rate' | 'amount';
type Choice = { on: boolean; pay: Pay; value: string };

function choiceOf(terms?: SalonStylistService): Choice {
    if (terms?.commission_amount != null) {
        return { on: true, pay: 'amount', value: String(Number(terms.commission_amount)) };
    }
    if (terms?.commission_rate != null) {
        return { on: true, pay: 'rate', value: String(Number(terms.commission_rate)) };
    }

    return { on: terms !== undefined, pay: 'usual', value: '' };
}

function ServicesForm({
    stylist,
    services,
    onDone,
}: {
    stylist: SalonStylist;
    services: SalonService[];
    onDone: () => void;
}) {
    const [choices, setChoices] = useState<Record<number, Choice>>(() =>
        Object.fromEntries(
            services.map((service) => [
                service.id,
                choiceOf(stylist.services?.find((terms) => terms.service_id === service.id)),
            ]),
        ),
    );
    const chosen = services.filter((service) => choices[service.id].on);

    function update(id: number, patch: Partial<Choice>) {
        setChoices((current) => ({ ...current, [id]: { ...current[id], ...patch } }));
    }

    return (
        <div className="mt-5 border-t border-ink/15 pt-5">
            <p className="font-display text-base font-semibold">Qué hace {stylist.name} y cuánto gana</p>
            <p className="mt-1 mb-3 text-sm text-ink-soft">
                Marca solo lo que sabe hacer. Sin ninguno marcado, hace todos. «Lo habitual» es lo que diga el servicio
                o, si no dice nada, su {Number(stylist.commission_rate)} %.
            </p>
            <Form
                action={`/salon/stylists/${stylist.id}/services`}
                method="patch"
                onSuccess={onDone}
                options={{ preserveScroll: true }}
            >
                {({ errors, processing }) => (
                    <div className="space-y-3">
                        {services.map((service) => {
                            const choice = choices[service.id];
                            const name = `services[${chosen.indexOf(service)}]`;

                            return (
                                <div
                                    key={service.id}
                                    className="grid grid-cols-2 items-center gap-2 border-b border-ink/10 pb-3 sm:grid-cols-[1fr_11rem_7rem]"
                                >
                                    <label className="col-span-2 flex min-h-11 items-center gap-3 text-sm font-semibold sm:col-span-1">
                                        <input
                                            type="checkbox"
                                            checked={choice.on}
                                            onChange={(event) => update(service.id, { on: event.target.checked })}
                                            className="size-5 accent-thread"
                                        />
                                        <span>
                                            {service.name}
                                            <span className="ml-2 font-normal text-ink-soft">
                                                {money(service.price)}
                                            </span>
                                        </span>
                                    </label>
                                    {choice.on && (
                                        <>
                                            <input type="hidden" name={`${name}[service_id]`} value={service.id} />
                                            <Select
                                                aria-label={`Cómo gana por ${service.name}`}
                                                value={choice.pay}
                                                onChange={(event) =>
                                                    update(service.id, { pay: event.target.value as Pay, value: '' })
                                                }
                                            >
                                                <option value="usual">Lo habitual</option>
                                                <option value="rate">Porcentaje (%)</option>
                                                <option value="amount">Monto fijo (Bs)</option>
                                            </Select>
                                            {choice.pay !== 'usual' && (
                                                <Input
                                                    aria-label={`Cuánto gana por ${service.name}`}
                                                    type="number"
                                                    inputMode="decimal"
                                                    min="0"
                                                    max={choice.pay === 'rate' ? '100' : service.price}
                                                    step="0.01"
                                                    required
                                                    name={`${name}[commission_${choice.pay}]`}
                                                    value={choice.value}
                                                    onChange={(event) =>
                                                        update(service.id, { value: event.target.value })
                                                    }
                                                />
                                            )}
                                        </>
                                    )}
                                </div>
                            );
                        })}
                        {errors.services && <p className="text-xs font-semibold text-thread-dark">{errors.services}</p>}
                        <Button type="submit" variant="primary" disabled={processing}>
                            {processing ? 'Guardando…' : 'Guardar servicios'}
                        </Button>
                    </div>
                )}
            </Form>
        </div>
    );
}

function HoursForm({ stylist, onDone }: { stylist: SalonStylist; onDone: () => void }) {
    const byDay = new Map((stylist.hours ?? []).map((shift) => [shift.weekday, shift]));
    const [active, setActive] = useState<boolean[]>(weekdays.map((_, weekday) => byDay.get(weekday)?.active ?? false));

    return (
        <div className="mt-5 border-t border-ink/15 pt-5">
            <p className="mb-3 font-display text-base font-semibold">Horario semanal de {stylist.name}</p>
            <Form action={`/salon/stylists/${stylist.id}/hours`} method="patch" onSuccess={onDone}>
                {({ errors, processing }) => (
                    <div className="space-y-3">
                        {weekdays.map((name, weekday) => {
                            const shift = byDay.get(weekday);
                            const on = active[weekday];

                            return (
                                <div
                                    key={name}
                                    className="grid items-end gap-3 border-b border-ink/10 pb-3 last:border-0 sm:grid-cols-[9rem_1fr_1fr_1fr_1fr]"
                                >
                                    <input type="hidden" name={`days[${weekday}][weekday]`} value={weekday} />
                                    <label className="flex items-center gap-3 text-sm font-semibold">
                                        <input
                                            type="checkbox"
                                            name={`days[${weekday}][active]`}
                                            checked={on}
                                            onChange={(event) =>
                                                setActive((current) =>
                                                    current.map((value, index) =>
                                                        index === weekday ? event.target.checked : value,
                                                    ),
                                                )
                                            }
                                            className="size-5 accent-thread"
                                        />
                                        {name}
                                    </label>

                                    <Field label="Entra" className={on ? '' : 'opacity-40'}>
                                        <Input
                                            type="time"
                                            step={900}
                                            name={`days[${weekday}][start_min]`}
                                            defaultValue={clock(shift?.start_min ?? 9 * 60)}
                                            disabled={!on}
                                        />
                                    </Field>
                                    <Field label="Sale" className={on ? '' : 'opacity-40'}>
                                        <Input
                                            type="time"
                                            step={900}
                                            name={`days[${weekday}][end_min]`}
                                            defaultValue={clock(shift?.end_min ?? 19 * 60)}
                                            disabled={!on}
                                        />
                                    </Field>
                                    <Field label="Corta desde" className={on ? '' : 'opacity-40'}>
                                        <Input
                                            type="time"
                                            step={900}
                                            name={`days[${weekday}][break_start_min]`}
                                            defaultValue={
                                                shift?.break_start_min !== null && shift?.break_start_min !== undefined
                                                    ? clock(shift.break_start_min)
                                                    : ''
                                            }
                                            disabled={!on}
                                        />
                                    </Field>
                                    <Field label="Vuelve" className={on ? '' : 'opacity-40'}>
                                        <Input
                                            type="time"
                                            step={900}
                                            name={`days[${weekday}][break_end_min]`}
                                            defaultValue={
                                                shift?.break_end_min !== null && shift?.break_end_min !== undefined
                                                    ? clock(shift.break_end_min)
                                                    : ''
                                            }
                                            disabled={!on}
                                        />
                                    </Field>
                                </div>
                            );
                        })}

                        {errors.days && <p className="text-xs font-semibold text-thread-dark">{errors.days}</p>}

                        <Button type="submit" variant="primary" disabled={processing}>
                            <Clock className="size-4" aria-hidden />
                            {processing ? 'Guardando…' : 'Guardar horario'}
                        </Button>
                    </div>
                )}
            </Form>
        </div>
    );
}

function BlockForm({ stylists }: { stylists: SalonStylist[] }) {
    const [wholeDay, setWholeDay] = useState(true);

    return (
        <Form action="/salon/blocks" method="post" className="mt-5 border-t border-ink/15 pt-5">
            {({ errors, processing }) => (
                <div className="space-y-3">
                    <p className="text-xs font-semibold tracking-wider text-ink-soft uppercase">Bloquear un rato</p>

                    <div className="grid gap-3 sm:grid-cols-2">
                        <Field label="Día" error={errors.block_date}>
                            <Input type="date" name="block_date" defaultValue={salonToday()} required />
                        </Field>
                        <Field label="¿A quién?" error={errors.stylist_id}>
                            <Select name="stylist_id" defaultValue="0">
                                <option value="0">Todo el salón</option>
                                {stylists.map((stylist) => (
                                    <option key={stylist.id} value={stylist.id}>
                                        {stylist.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                    </div>

                    <label className="flex items-center gap-3 text-sm font-semibold">
                        <input
                            type="checkbox"
                            name="whole_day"
                            checked={wholeDay}
                            onChange={(event) => setWholeDay(event.target.checked)}
                            className="size-5 accent-thread"
                        />
                        Todo el día
                    </label>

                    {!wholeDay && (
                        <div className="grid gap-3 sm:grid-cols-2">
                            <Field label="Desde" error={errors.start_min}>
                                <Input type="time" step={900} name="start_min" defaultValue="12:00" />
                            </Field>
                            <Field label="Hasta" error={errors.end_min}>
                                <Input type="time" step={900} name="end_min" defaultValue="14:00" />
                            </Field>
                        </div>
                    )}

                    <Field label="Motivo (opcional)" error={errors.reason}>
                        <Input name="reason" maxLength={200} placeholder="Feriado / capacitación / viaje" />
                    </Field>

                    <Button type="submit" size="sm" disabled={processing}>
                        <CalendarOff className="size-4" aria-hidden />
                        {processing ? 'Guardando…' : 'Bloquear'}
                    </Button>
                </div>
            )}
        </Form>
    );
}
