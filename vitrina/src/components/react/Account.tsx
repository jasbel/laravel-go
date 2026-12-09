import { useEffect, useRef, useState } from 'react';
import { ArrowRight, Check, LoaderCircle, MailWarning } from 'lucide-react';
import { account, resendVerification, saveProfile, session, signOut } from '../../lib/client';
import { cities } from '../../lib/cities';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import type { Account as Customer } from '../../lib/types';
import Field from './Field';

/** The customer's own page: their data, and what is still pending on it. */
export default function Account({ verified = false }: { verified?: boolean }) {
    const [customer, setCustomer] = useState<Customer | null>(null);
    const [saving, setSaving] = useState(false);
    const [saved, setSaved] = useState(false);
    const [asked, setAsked] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    useEffect(() => {
        if (!session()) {
            window.location.replace('/cuenta/ingresar');

            return;
        }

        let wanted = true;
        account()
            .then((found) => wanted && setCustomer(found))
            .catch(() => wanted && window.location.replace('/cuenta/ingresar'));

        return () => {
            wanted = false;
        };
    }, []);

    async function submit() {
        const data = new FormData(form.current ?? undefined);

        setSaving(true);
        setSaved(false);
        setProblem(noProblem);

        try {
            setCustomer(
                await saveProfile({
                    name: text(data, 'name'),
                    last_name: text(data, 'last_name'),
                    phone: text(data, 'phone'),
                    city: text(data, 'city'),
                    ci: text(data, 'ci') || null,
                }),
            );
            setSaved(true);
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos guardar tus datos. Vuelve a intentar.'));
        }

        setSaving(false);
    }

    async function resend() {
        setAsked(true);
        try {
            await resendVerification();
        } catch {
            setAsked(false);
        }
    }

    if (!customer) {
        return <p className="px-6 py-24 text-center text-ink-soft">Abriendo tu cuenta…</p>;
    }

    return (
        <div className="mx-auto max-w-2xl px-6 py-12">
            <div className="flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h1 className="font-display text-4xl font-extrabold tracking-tight">Mi cuenta</h1>
                    <p className="mt-2 text-ink-soft">{customer.email}</p>
                </div>
                <button type="button" onClick={() => void signOut().then(() => window.location.assign('/'))} className="btn btn-secondary px-4 py-2">
                    Cerrar sesión
                </button>
            </div>

            {verified && customer.verified && (
                <p className="seam mt-6 flex items-center gap-2 bg-denim/8 px-4 py-3 text-sm font-semibold text-denim">
                    <Check className="size-4 shrink-0" aria-hidden />
                    Tu correo quedó confirmado. Los pedidos que hiciste con él ya están aquí.
                </p>
            )}

            {!customer.verified && (
                <div className="seam mt-6 bg-thread/8 px-4 py-3">
                    <p className="flex items-center gap-2 text-sm font-semibold text-thread-dark">
                        <MailWarning className="size-4 shrink-0" aria-hidden />
                        Confirma tu correo para ver aquí los pedidos que hiciste sin cuenta.
                    </p>
                    <button type="button" onClick={() => void resend()} disabled={asked} className="mt-2 text-sm font-semibold underline underline-offset-4">
                        {asked ? 'Te enviamos el correo' : 'Enviarme el correo otra vez'}
                    </button>
                </div>
            )}

            {problem.message && (
                <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem.message}
                </p>
            )}

            <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-8 space-y-5">
                <div className="grid gap-5 sm:grid-cols-2">
                    <Field label="Nombres" name="name" defaultValue={customer.name} error={problem.fields.name} required autoComplete="given-name" />
                    <Field
                        label="Apellidos"
                        name="last_name"
                        defaultValue={customer.last_name ?? ''}
                        error={problem.fields.last_name}
                        required
                        autoComplete="family-name"
                    />
                </div>

                <div className="grid gap-5 sm:grid-cols-2">
                    <Field label="Teléfono" name="phone" type="tel" defaultValue={customer.phone ?? ''} error={problem.fields.phone} required autoComplete="tel" />
                    <Field label="Ciudad" name="city" error={problem.fields.city}>
                        <select className="input" name="city" required defaultValue={customer.city ?? ''}>
                            <option value="" disabled>
                                Elige tu ciudad
                            </option>
                            {cities.map((city) => (
                                <option key={city} value={city}>
                                    {city}
                                </option>
                            ))}
                        </select>
                    </Field>
                </div>

                <Field
                    label="Carnet de identidad"
                    name="ci"
                    optional
                    defaultValue={customer.ci ?? ''}
                    error={problem.fields.ci}
                    autoComplete="off"
                    placeholder="1234567 LP"
                    hint="Lo usamos para tu factura."
                />

                <div className="flex flex-wrap items-center gap-4">
                    <button type="submit" disabled={saving} className="btn btn-primary">
                        {saving ? (
                            <>
                                <LoaderCircle className="size-4 animate-spin" aria-hidden />
                                Guardando…
                            </>
                        ) : (
                            'Guardar mis datos'
                        )}
                    </button>
                    {saved && <span className="text-sm font-semibold text-denim">Listo, guardamos tus datos.</span>}
                </div>
            </form>

            <a href="/pedidos" className="btn btn-secondary mt-10">
                Ver mis pedidos
                <ArrowRight className="size-4" aria-hidden />
            </a>
        </div>
    );
}
