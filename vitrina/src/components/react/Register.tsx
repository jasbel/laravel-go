import { useRef, useState } from 'react';
import { ArrowRight, LoaderCircle } from 'lucide-react';
import { cities } from '../../lib/cities';
import { keepSession, register } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import Field from './Field';

/** Opens a customer's account, and signs this browser in with it. */
export default function Register({ email = '' }: { email?: string }) {
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    async function submit() {
        const data = new FormData(form.current ?? undefined);

        setSending(true);
        setProblem(noProblem);

        try {
            const session = await register({
                name: text(data, 'name'),
                last_name: text(data, 'last_name'),
                email: text(data, 'email'),
                phone: text(data, 'phone'),
                city: text(data, 'city'),
                ci: text(data, 'ci') || null,
                password: String(data.get('password') ?? ''),
                password_confirmation: String(data.get('password_confirmation') ?? ''),
            });

            keepSession(session);
            window.location.assign('/cuenta');
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos crear tu cuenta. Vuelve a intentar.'));
            setSending(false);
        }
    }

    return (
        <div className="mx-auto max-w-xl px-6 py-12">
            <h1 className="font-display text-4xl font-extrabold tracking-tight">Crea tu cuenta</h1>
            <p className="mt-2 text-ink-soft">
                Para seguir tus pedidos desde cualquier teléfono. Si ya tienes una,{' '}
                <a href="/cuenta/ingresar" className="font-semibold underline underline-offset-4 hover:text-thread-dark">
                    ingresa aquí
                </a>
                .
            </p>

            {problem.message && (
                <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem.message}
                </p>
            )}

            <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                <div className="grid gap-5 sm:grid-cols-2">
                    <Field label="Nombres" name="name" error={problem.fields.name} required autoComplete="given-name" placeholder="Ana" />
                    <Field label="Apellidos" name="last_name" error={problem.fields.last_name} required autoComplete="family-name" placeholder="Pérez" />
                </div>

                <Field
                    label="Correo"
                    name="email"
                    type="email"
                    defaultValue={email}
                    error={problem.fields.email}
                    required
                    autoComplete="email"
                    placeholder="ana@ejemplo.com"
                />

                <div className="grid gap-5 sm:grid-cols-2">
                    <Field
                        label="Teléfono"
                        name="phone"
                        type="tel"
                        error={problem.fields.phone}
                        required
                        autoComplete="tel"
                        placeholder="70712345"
                        hint="Te escribimos por aquí para coordinar la entrega."
                    />
                    <Field label="Ciudad" name="city" error={problem.fields.city}>
                        <select className="input" name="city" required defaultValue="">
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
                    error={problem.fields.ci}
                    autoComplete="off"
                    placeholder="1234567 LP"
                    hint="Lo pedimos para tu factura. Puedes completarlo después."
                />

                <div className="grid gap-5 sm:grid-cols-2">
                    <Field
                        label="Contraseña"
                        name="password"
                        type="password"
                        error={problem.fields.password}
                        required
                        autoComplete="new-password"
                        hint="Al menos 8 caracteres."
                    />
                    <Field
                        label="Repite la contraseña"
                        name="password_confirmation"
                        type="password"
                        error={problem.fields.password_confirmation}
                        required
                        autoComplete="new-password"
                    />
                </div>

                <button type="submit" disabled={sending} className="btn btn-primary w-full sm:w-auto">
                    {sending ? (
                        <>
                            <LoaderCircle className="size-4 animate-spin" aria-hidden />
                            Creando tu cuenta…
                        </>
                    ) : (
                        <>
                            Crear mi cuenta
                            <ArrowRight className="size-4" aria-hidden />
                        </>
                    )}
                </button>
            </form>
        </div>
    );
}
