import { useEffect, useMemo, useState } from 'react';
import { Check, ChevronLeft, Loader2 } from 'lucide-react';
import Field from './Field';
import { bookSalonAppointment, rememberAppointment, salonAvailability } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import { money } from '../../lib/format';
import type { SalonAvailability, SalonConfig, SalonSlot } from '../../lib/types';

/* De dónde llegó la visita. El anuncio de TikTok o Facebook trae su utm_source
   en la dirección, y la guardamos en la sesión porque la clienta pasa por cuatro
   pasos antes de confirmar: para entonces la dirección ya no lo lleva. */
const ORIGIN = 'hilo.salon.origen';

const KNOWN_SOURCES = ['tiktok', 'facebook', 'instagram', 'whatsapp', 'walkin', 'repeat', 'other'];

type Origin = { source: string; campaign: string | null };

function readOrigin(): Origin {
    const params = new URLSearchParams(window.location.search);
    const raw = (params.get('utm_source') ?? params.get('origen') ?? '').toLowerCase();
    const campaign = params.get('utm_campaign') ?? params.get('campana');

    if (raw || campaign) {
        const origin: Origin = {
            source: KNOWN_SOURCES.includes(raw) ? raw : raw ? 'other' : 'other',
            campaign: campaign?.slice(0, 100) ?? null,
        };
        window.sessionStorage.setItem(ORIGIN, JSON.stringify(origin));

        return origin;
    }

    try {
        const saved: unknown = JSON.parse(window.sessionStorage.getItem(ORIGIN) ?? 'null');
        if (saved && typeof saved === 'object' && 'source' in saved) {
            return saved as Origin;
        }
    } catch {
        // Una sesión con basura adentro se trata como una visita sin origen.
    }

    return { source: 'other', campaign: null };
}

/** Los días que la página ofrece, desde hoy en hora de Bolivia. */
function bookableDays(count: number): string[] {
    const today = new Date();
    const local = new Date(today.getTime() - today.getTimezoneOffset() * 60000);
    const days: string[] = [];

    for (let i = 0; i < count; i++) {
        const day = new Date(local);
        day.setUTCDate(day.getUTCDate() + i);
        days.push(day.toISOString().slice(0, 10));
    }

    return days;
}

function dayLabel(date: string): string {
    const [year, month, day] = date.split('-').map(Number);

    return new Intl.DateTimeFormat('es-BO', { weekday: 'short', day: 'numeric', month: 'short' }).format(
        new Date(year, month - 1, day),
    );
}

function durationLabel(minutes: number): string {
    const hours = Math.floor(minutes / 60);
    const rest = minutes % 60;
    if (hours === 0) {
        return `${rest} min`;
    }

    return rest === 0 ? `${hours} h` : `${hours} h ${rest} min`;
}

export default function SalonBooking({ config }: { config: SalonConfig }) {
    const [step, setStep] = useState(1);
    const [chosen, setChosen] = useState<number[]>([]);
    const [stylistId, setStylistId] = useState(0);
    const [date, setDate] = useState('');
    const [slot, setSlot] = useState<SalonSlot | null>(null);
    const [available, setAvailable] = useState<SalonAvailability | null>(null);
    const [loading, setLoading] = useState(false);
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);

    const days = useMemo(() => bookableDays(config.booking_days), [config.booking_days]);
    const services = config.services.filter((service) => chosen.includes(service.id));
    const minutes = services.reduce((sum, service) => sum + service.duration_minutes, 0);
    const total = services.reduce((sum, service) => sum + Number(service.price), 0);
    const able = config.stylists.filter(
        (stylist) => !stylist.service_ids?.length || chosen.every((id) => stylist.service_ids?.includes(id)),
    );
    // Toda reserva pide anticipo: la seña de cada servicio, nunca menos que el
    // mínimo del salón y nunca más que la cuenta. Es la misma regla del servidor.
    const deposit = Math.min(
        Math.max(
            services.reduce((sum, service) => sum + Number(service.deposit_amount), 0),
            Number(config.min_deposit ?? 0),
        ),
        total,
    );

    // Cada vez que cambia el día, la especialista o los servicios, los horarios
    // libres que se mostraban dejan de valer.
    useEffect(() => {
        if (step !== 3 || !date || chosen.length === 0) {
            return;
        }

        let current = true;
        setLoading(true);
        setSlot(null);

        salonAvailability(date, chosen, stylistId)
            .then((result) => current && setAvailable(result))
            .catch((error: unknown) => current && setProblem(problemOf(error, 'No pudimos cargar los horarios.')))
            .finally(() => current && setLoading(false));

        return () => {
            current = false;
        };
    }, [step, date, stylistId, chosen]);

    function toggle(id: number) {
        // La elegida puede no hacer lo que se suma: se vuelve a «cualquiera».
        setStylistId(0);
        setChosen((current) => (current.includes(id) ? current.filter((value) => value !== id) : [...current, id]));
    }

    async function confirm(data: FormData) {
        if (!slot) {
            return;
        }

        const origin = readOrigin();

        setSending(true);
        setProblem(noProblem);

        try {
            const placed = await bookSalonAppointment({
                services: chosen,
                stylist_id: slot.stylist_id,
                date,
                start: slot.start,
                name: text(data, 'name'),
                phone: text(data, 'phone'),
                notes: text(data, 'notes') || null,
                source: origin.source,
                campaign: origin.campaign,
            });

            rememberAppointment(placed.appointment.code, placed.token);
            window.location.href = `/salon/cita/${placed.appointment.code}?token=${encodeURIComponent(placed.token)}`;
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos reservar tu hora. Intenta de nuevo.'));
            setSending(false);
        }
    }

    return (
        <div>
            <Steps step={step} />

            {problem.message && (
                <p role="alert" className="mb-4 border border-thread/40 bg-thread/5 px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem.message}
                </p>
            )}

            {step === 1 && (
                <section>
                    <h2 className="font-display text-xl font-bold">¿Qué te quieres hacer?</h2>
                    <p className="mt-1 text-sm text-ink-soft">Puedes elegir más de uno.</p>

                    <ul className="mt-4 space-y-2">
                        {config.services.map((service) => {
                            const active = chosen.includes(service.id);

                            return (
                                <li key={service.id}>
                                    <button
                                        type="button"
                                        onClick={() => toggle(service.id)}
                                        aria-pressed={active}
                                        className={`flex min-h-16 w-full items-center justify-between gap-3 border px-4 py-3 text-left transition-colors ${
                                            active ? 'border-denim bg-denim/5' : 'border-ink/15 hover:border-ink/40'
                                        }`}
                                    >
                                        <span className="min-w-0">
                                            <span className="block font-semibold">{service.name}</span>
                                            <span className="mt-0.5 block text-xs text-ink-soft">
                                                {durationLabel(service.duration_minutes)}
                                                {Number(service.deposit_amount) > 0 &&
                                                    ` · seña ${money(service.deposit_amount)}`}
                                            </span>
                                        </span>
                                        <span className="flex shrink-0 items-center gap-2">
                                            <span className="font-display text-lg font-bold tabular-nums">
                                                {money(service.price)}
                                            </span>
                                            {active && <Check className="size-5 text-denim" aria-hidden />}
                                        </span>
                                    </button>
                                </li>
                            );
                        })}
                    </ul>

                    <Footer
                        summary={chosen.length > 0 ? `${durationLabel(minutes)} · ${money(total)}` : ''}
                        onNext={() => setStep(2)}
                        disabled={chosen.length === 0}
                        label="Elegir especialista"
                    />
                </section>
            )}

            {step === 2 && (
                <section>
                    <Back onClick={() => setStep(1)} />
                    <h2 className="font-display text-xl font-bold">¿Con quién?</h2>
                    <p className="mt-1 text-sm text-ink-soft">Si te da igual, elegimos a la que esté libre.</p>

                    <ul className="mt-4 space-y-2">
                        <li>
                            <button
                                type="button"
                                onClick={() => setStylistId(0)}
                                aria-pressed={stylistId === 0}
                                className={`flex min-h-16 w-full items-center justify-between gap-3 border px-4 py-3 text-left transition-colors ${
                                    stylistId === 0 ? 'border-denim bg-denim/5' : 'border-ink/15 hover:border-ink/40'
                                }`}
                            >
                                <span>
                                    <span className="block font-semibold">Cualquiera disponible</span>
                                    <span className="mt-0.5 block text-xs text-ink-soft">Más horarios para elegir</span>
                                </span>
                                {stylistId === 0 && <Check className="size-5 shrink-0 text-denim" aria-hidden />}
                            </button>
                        </li>

                        {able.map((stylist) => (
                            <li key={stylist.id}>
                                <button
                                    type="button"
                                    onClick={() => setStylistId(stylist.id)}
                                    aria-pressed={stylistId === stylist.id}
                                    className={`flex min-h-16 w-full items-center justify-between gap-3 border px-4 py-3 text-left transition-colors ${
                                        stylistId === stylist.id
                                            ? 'border-denim bg-denim/5'
                                            : 'border-ink/15 hover:border-ink/40'
                                    }`}
                                >
                                    <span className="flex min-w-0 items-center gap-3">
                                        <span
                                            aria-hidden
                                            className="size-3 shrink-0 rounded-full"
                                            style={{ backgroundColor: stylist.color }}
                                        />
                                        <span className="min-w-0">
                                            <span className="block font-semibold">{stylist.name}</span>
                                            {stylist.specialty && (
                                                <span className="mt-0.5 block text-xs text-ink-soft">
                                                    {stylist.specialty}
                                                </span>
                                            )}
                                        </span>
                                    </span>
                                    {stylistId === stylist.id && (
                                        <Check className="size-5 shrink-0 text-denim" aria-hidden />
                                    )}
                                </button>
                            </li>
                        ))}
                    </ul>

                    <Footer
                        onNext={() => {
                            setDate(days[0]);
                            setStep(3);
                        }}
                        label="Elegir día y hora"
                    />
                </section>
            )}

            {step === 3 && (
                <section>
                    <Back onClick={() => setStep(2)} />
                    <h2 className="font-display text-xl font-bold">¿Qué día y a qué hora?</h2>

                    <div className="no-scrollbar -mx-5 mt-4 flex gap-2 overflow-x-auto px-5">
                        {days.map((day) => (
                            <button
                                key={day}
                                type="button"
                                onClick={() => setDate(day)}
                                aria-pressed={date === day}
                                className={`min-h-11 shrink-0 border px-3 text-xs font-semibold whitespace-nowrap transition-colors ${
                                    date === day
                                        ? 'border-denim bg-denim text-paper'
                                        : 'border-ink/15 text-ink-soft hover:border-ink hover:text-ink'
                                }`}
                            >
                                {dayLabel(day)}
                            </button>
                        ))}
                    </div>

                    <div className="mt-5">
                        {loading ? (
                            <p className="flex items-center gap-2 py-6 text-sm text-ink-soft">
                                <Loader2 className="size-4 animate-spin" aria-hidden />
                                Buscando horarios libres…
                            </p>
                        ) : available && available.slots.length > 0 ? (
                            <div className="grid grid-cols-3 gap-2 sm:grid-cols-4">
                                {available.slots.map((option) => (
                                    <button
                                        key={`${option.start_min}-${option.stylist_id}`}
                                        type="button"
                                        onClick={() => setSlot(option)}
                                        aria-pressed={slot?.start_min === option.start_min}
                                        className={`min-h-11 border text-sm font-semibold tabular-nums transition-colors ${
                                            slot?.start_min === option.start_min
                                                ? 'border-denim bg-denim text-paper'
                                                : 'border-ink/15 hover:border-ink'
                                        }`}
                                    >
                                        {option.start}
                                    </button>
                                ))}
                            </div>
                        ) : (
                            <p className="border border-ink/15 bg-linen/50 px-4 py-6 text-sm text-ink-soft">
                                Ese día ya no tiene horarios libres para lo que elegiste. Prueba con otro día o con otra
                                especialista.
                            </p>
                        )}
                    </div>

                    <Footer
                        summary={slot ? `${dayLabel(date)} a las ${slot.start}` : ''}
                        onNext={() => setStep(4)}
                        disabled={!slot}
                        label="Poner mis datos"
                    />
                </section>
            )}

            {step === 4 && slot && (
                <section>
                    <Back onClick={() => setStep(3)} />
                    <h2 className="font-display text-xl font-bold">¿A nombre de quién?</h2>

                    <div className="mt-4 border border-ink/15 bg-linen/50 px-4 py-3 text-sm">
                        <p className="font-semibold">
                            {dayLabel(date)} a las {slot.start}
                        </p>
                        <p className="mt-1 text-ink-soft">
                            {services.map((service) => service.name).join(', ')} · {durationLabel(minutes)} ·{' '}
                            {money(total)}
                        </p>
                        {deposit > 0 && (
                            <p className="mt-1 font-semibold text-thread-dark">
                                Para dejar tu hora reservada se paga una seña de {money(deposit)} por QR.
                            </p>
                        )}
                    </div>

                    <form
                        onSubmit={(event) => void (event.preventDefault(), confirm(new FormData(event.currentTarget)))}
                        className="mt-5 space-y-4"
                        noValidate
                    >
                        <Field
                            label="Tu nombre"
                            name="name"
                            required
                            maxLength={150}
                            autoComplete="name"
                            error={problem.fields.name}
                        />
                        <Field
                            label="Tu WhatsApp"
                            name="phone"
                            required
                            inputMode="numeric"
                            placeholder="70712345"
                            autoComplete="tel"
                            hint="Ocho dígitos. Por ahí te confirmamos la cita."
                            error={problem.fields.phone}
                        />
                        <Field label="Algo que debamos saber" name="notes" optional error={problem.fields.notes}>
                            <textarea name="notes" rows={2} maxLength={400} className="input resize-y" />
                        </Field>

                        <button type="submit" disabled={sending} className="btn btn-primary w-full">
                            {sending ? (
                                <>
                                    <Loader2 className="size-4 animate-spin" aria-hidden />
                                    Reservando…
                                </>
                            ) : deposit > 0 ? (
                                'Reservar y pagar la seña'
                            ) : (
                                'Reservar mi hora'
                            )}
                        </button>
                    </form>
                </section>
            )}
        </div>
    );
}

function Steps({ step }: { step: number }) {
    const names = ['Servicios', 'Especialista', 'Horario', 'Tus datos'];

    return (
        <ol className="mb-6 flex items-center gap-1.5" aria-label="Pasos de la reserva">
            {names.map((name, index) => {
                const number = index + 1;

                return (
                    <li key={name} className="flex-1" aria-current={number === step ? 'step' : undefined}>
                        <span className={`block h-1 ${number <= step ? 'bg-denim' : 'bg-ink/15'}`} aria-hidden />
                        <span
                            className={`mt-1.5 block text-[11px] font-semibold ${
                                number <= step ? 'text-ink' : 'text-ink-soft'
                            }`}
                        >
                            {name}
                        </span>
                    </li>
                );
            })}
        </ol>
    );
}

function Back({ onClick }: { onClick: () => void }) {
    return (
        <button
            type="button"
            onClick={onClick}
            className="mb-3 inline-flex min-h-11 items-center gap-1 text-sm font-semibold text-ink-soft hover:text-ink"
        >
            <ChevronLeft className="size-4" aria-hidden />
            Atrás
        </button>
    );
}

function Footer({
    summary,
    onNext,
    disabled,
    label,
}: {
    summary?: string;
    onNext: () => void;
    disabled?: boolean;
    label: string;
}) {
    return (
        <div className="mt-6 border-t border-ink/15 pt-4">
            {summary && <p className="mb-3 text-sm font-semibold">{summary}</p>}
            <button type="button" onClick={onNext} disabled={disabled} className="btn btn-primary w-full">
                {label}
            </button>
        </div>
    );
}
