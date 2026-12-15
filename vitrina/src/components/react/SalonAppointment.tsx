import { useEffect, useState } from 'react';
import { Clock, Loader2, MessageCircle } from 'lucide-react';
import { appointmentToken, salonAppointment, uploadSalonVoucher } from '../../lib/client';
import { noProblem, problemOf, type Problem } from '../../lib/form';
import { money } from '../../lib/format';
import type { SalonAppointment } from '../../lib/types';

/** Cuánto falta para que venza la seña, en el idioma de una persona apurada. */
function remaining(until: string): string {
    const left = new Date(until).getTime() - Date.now();
    if (left <= 0) {
        return 'se acabó el tiempo';
    }

    const minutes = Math.floor(left / 60000);
    if (minutes < 60) {
        return `quedan ${minutes} min`;
    }

    return `queda ${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}

function dayLabel(date: string): string {
    const [year, month, day] = date.split('-').map(Number);

    return new Intl.DateTimeFormat('es-BO', { weekday: 'long', day: 'numeric', month: 'long' }).format(
        new Date(year, month - 1, day),
    );
}

export default function SalonAppointmentPage({ code }: { code: string }) {
    const [appointment, setAppointment] = useState<SalonAppointment | null>(null);
    const [loading, setLoading] = useState(true);
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const [preview, setPreview] = useState<string | null>(null);
    const [, tick] = useState(0);

    const token = typeof window === 'undefined' ? '' : appointmentToken(code);

    useEffect(() => {
        if (!token) {
            setLoading(false);
            setProblem({ message: 'Este enlace no es válido. Pide el tuyo de nuevo por WhatsApp.', fields: {} });

            return;
        }

        let current = true;
        salonAppointment(code, token)
            .then((found) => current && setAppointment(found))
            .catch((error: unknown) => current && setProblem(problemOf(error, 'No pudimos abrir tu cita.')))
            .finally(() => current && setLoading(false));

        return () => {
            current = false;
        };
    }, [code, token]);

    // Mientras la seña esté corriendo, el reloj de la pantalla tiene que avanzar.
    useEffect(() => {
        if (!appointment?.deposit_expires_at || !appointment.needs_deposit) {
            return;
        }

        const timer = window.setInterval(() => tick((value) => value + 1), 30000);

        return () => window.clearInterval(timer);
    }, [appointment?.deposit_expires_at, appointment?.needs_deposit]);

    async function sendVoucher(data: FormData) {
        setSending(true);
        setProblem(noProblem);

        try {
            const updated = await uploadSalonVoucher(code, token, data);
            setAppointment(updated);
            setPreview(null);
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos recibir tu comprobante. Intenta de nuevo.'));
        } finally {
            setSending(false);
        }
    }

    if (loading) {
        return (
            <p className="flex items-center gap-2 py-10 text-sm text-ink-soft">
                <Loader2 className="size-4 animate-spin" aria-hidden />
                Abriendo tu cita…
            </p>
        );
    }

    if (!appointment) {
        return (
            <div className="py-10">
                <h1 className="font-display text-2xl font-bold">No encontramos esta cita</h1>
                <p className="mt-2 text-ink-soft">{problem.message}</p>
                <a href="/salon" className="btn btn-primary mt-5">
                    Reservar una hora
                </a>
            </div>
        );
    }

    return (
        <div>
            <p className="tag text-ink-soft">{appointment.code}</p>
            <h1 className="mt-2 font-display text-3xl font-extrabold tracking-tight">{appointment.status_label}</h1>

            <div className="mt-5 border border-ink/15 bg-linen/40 px-4 py-4">
                <p className="font-display text-xl font-bold">
                    {dayLabel(appointment.date)} · {appointment.start}
                </p>
                <p className="mt-1 text-sm text-ink-soft">
                    Con {appointment.stylist_name} · termina {appointment.end}
                </p>
                {appointment.salon_address && (
                    <p className="mt-2 text-sm text-ink-soft">{appointment.salon_address}</p>
                )}
            </div>

            <ul className="mt-5 divide-y divide-ink/10 border-y border-ink/15">
                {appointment.items.map((item) => (
                    <li key={item.name} className="flex items-center justify-between gap-3 py-3">
                        <span className="min-w-0 font-semibold">{item.name}</span>
                        <span className="shrink-0 tabular-nums">{money(item.price)}</span>
                    </li>
                ))}
                <li className="flex items-center justify-between gap-3 py-3">
                    <span className="font-semibold">Total</span>
                    <span className="font-display text-xl font-bold tabular-nums">{money(appointment.total)}</span>
                </li>
            </ul>

            {problem.message && (
                <p
                    role="alert"
                    className="mt-5 border border-thread/40 bg-thread/5 px-4 py-3 text-sm font-semibold text-thread-dark"
                >
                    {problem.message}
                </p>
            )}

            {appointment.rejection_reason && (
                <p className="mt-5 border border-ochre/40 bg-ochre/5 px-4 py-3 text-sm font-semibold text-ochre">
                    No pudimos dar por buena tu captura anterior: {appointment.rejection_reason}. Manda la correcta,
                    por favor.
                </p>
            )}

            {appointment.deposit_in_review && (
                <p className="mt-5 border border-denim/30 bg-denim/5 px-4 py-3 text-sm font-semibold text-denim">
                    Recibimos tu comprobante. Lo estamos revisando y te confirmamos por WhatsApp. Tu horario queda
                    reservado mientras tanto.
                </p>
            )}

            {appointment.needs_deposit && appointment.qr && (
                <section className="mt-6 border border-ink/15 px-4 py-5">
                    <h2 className="font-display text-xl font-bold">Paga tu seña para reservar</h2>
                    <p className="mt-1 text-sm text-ink-soft">
                        Escanea el QR desde la app de tu banco y paga{' '}
                        <strong className="text-ink">{money(appointment.deposit_required)}</strong>. Después sube la
                        captura aquí.
                    </p>

                    {appointment.deposit_expires_at && (
                        <p className="mt-3 inline-flex items-center gap-1.5 bg-ochre/10 px-3 py-1.5 text-xs font-semibold text-ochre">
                            <Clock className="size-3.5" aria-hidden />
                            Tu horario está guardado: {remaining(appointment.deposit_expires_at)}
                        </p>
                    )}

                    {appointment.qr.image && (
                        <img
                            src={appointment.qr.image}
                            alt="QR del salón para pagar la seña"
                            className="mx-auto mt-4 max-h-80 w-auto border border-ink/10 bg-paper object-contain p-2"
                        />
                    )}

                    <dl className="mt-4 space-y-1 text-sm">
                        {appointment.qr.bank && (
                            <div className="flex justify-between gap-3">
                                <dt className="text-ink-soft">Banco</dt>
                                <dd className="font-semibold">{appointment.qr.bank}</dd>
                            </div>
                        )}
                        {appointment.qr.holder && (
                            <div className="flex justify-between gap-3">
                                <dt className="text-ink-soft">A nombre de</dt>
                                <dd className="font-semibold">{appointment.qr.holder}</dd>
                            </div>
                        )}
                    </dl>

                    {appointment.qr.note && <p className="mt-2 text-xs text-ink-soft">{appointment.qr.note}</p>}

                    <form
                        onSubmit={(event) =>
                            void (event.preventDefault(), sendVoucher(new FormData(event.currentTarget)))
                        }
                        className="mt-5 space-y-4"
                    >
                        <label className="block min-w-0">
                            <span className="mb-1.5 block text-sm font-semibold">Captura del comprobante</span>
                            {/* Sin «capture»: casi todas suben una captura de la app del
                                banco desde su galería, no una foto tomada al momento. */}
                            <input
                                className="input overflow-hidden text-base file:mr-3 file:border-0 file:bg-linen file:px-3 file:py-1.5 file:text-sm file:font-semibold"
                                type="file"
                                name="voucher"
                                accept="image/*"
                                required
                                onChange={(event) => {
                                    const file = event.target.files?.[0];
                                    setPreview((previous) => {
                                        if (previous) {
                                            URL.revokeObjectURL(previous);
                                        }

                                        return file ? URL.createObjectURL(file) : null;
                                    });
                                }}
                            />
                            {problem.fields.voucher && (
                                <span role="alert" className="mt-1 block text-xs font-semibold text-thread-dark">
                                    {problem.fields.voucher}
                                </span>
                            )}
                        </label>

                        {preview && (
                            <div className="border border-ink/15 bg-linen/40 p-2">
                                <img src={preview} alt="Vista previa de tu comprobante" className="mx-auto max-h-72" />
                            </div>
                        )}

                        <label className="block">
                            <span className="mb-1.5 block text-sm font-semibold">
                                Número de operación <span className="font-normal text-ink-soft">(opcional)</span>
                            </span>
                            <input className="input" name="note" maxLength={200} />
                        </label>

                        <button type="submit" disabled={sending} className="btn btn-primary w-full">
                            {sending ? (
                                <>
                                    <Loader2 className="size-4 animate-spin" aria-hidden />
                                    Enviando…
                                </>
                            ) : (
                                'Enviar mi comprobante'
                            )}
                        </button>
                    </form>
                </section>
            )}

            {appointment.whatsapp && (
                <a href={appointment.whatsapp} target="_blank" rel="noreferrer" className="btn btn-whatsapp mt-6 w-full">
                    <MessageCircle className="size-4" aria-hidden />
                    Escribir al salón
                </a>
            )}
        </div>
    );
}
