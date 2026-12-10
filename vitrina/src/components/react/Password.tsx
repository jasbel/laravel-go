import { useRef, useState } from 'react';
import { ArrowRight, LoaderCircle, MailCheck } from 'lucide-react';
import { rememberAccount, requestReset, resetPassword } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import Field from './Field';

type Props = {
    /** The reset token of the link the customer clicked, when they came from the email. */
    token?: string;
    email?: string;
};

/**
 * Recovers a password: asks for the link when there is no token, and sets the
 * new password when the customer arrives from the email with one.
 */
export default function Password({ token, email = '' }: Props) {
    const [sending, setSending] = useState(false);
    const [sent, setSent] = useState('');
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    async function submit() {
        const data = new FormData(form.current ?? undefined);

        setSending(true);
        setProblem(noProblem);

        try {
            if (!token) {
                const asked = await requestReset(text(data, 'email'));
                setSent(asked.message);
                setSending(false);

                return;
            }

            const account = await resetPassword({
                email: text(data, 'email'),
                token,
                password: String(data.get('password') ?? ''),
                password_confirmation: String(data.get('password_confirmation') ?? ''),
            });

            rememberAccount(account);
            window.location.assign('/cuenta');
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos cambiar tu contraseña. Vuelve a intentar.'));
            setSending(false);
        }
    }

    if (sent) {
        return (
            <div className="mx-auto max-w-md px-6 py-24 text-center">
                <MailCheck className="mx-auto size-10 text-thread" aria-hidden />
                <h1 className="mt-4 font-display text-3xl font-extrabold tracking-tight">Revisa tu correo</h1>
                <p className="mt-3 text-ink-soft">{sent}</p>
                <a href="/cuenta/ingresar" className="btn btn-secondary mt-8">
                    Volver a ingresar
                </a>
            </div>
        );
    }

    return (
        <div className="mx-auto max-w-md px-6 py-12">
            <h1 className="font-display text-4xl font-extrabold tracking-tight">{token ? 'Elige una contraseña' : 'Recupera tu cuenta'}</h1>
            <p className="mt-2 text-ink-soft">
                {token
                    ? 'Esta contraseña cierra tu sesión en los otros dispositivos.'
                    : 'Te enviamos un enlace al correo con el que compras.'}
            </p>

            {problem.message && (
                <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem.message}
                </p>
            )}

            <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                <Field
                    label="Correo"
                    name="email"
                    type="email"
                    defaultValue={email}
                    readOnly={Boolean(token && email)}
                    error={problem.fields.email}
                    required
                    autoComplete="username"
                    placeholder="ana@ejemplo.com"
                />

                {token && (
                    <>
                        <Field
                            label="Contraseña nueva"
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
                    </>
                )}

                <button type="submit" disabled={sending} className="btn btn-primary w-full">
                    {sending ? (
                        <>
                            <LoaderCircle className="size-4 animate-spin" aria-hidden />
                            {token ? 'Guardando…' : 'Enviando…'}
                        </>
                    ) : (
                        <>
                            {token ? 'Guardar y entrar' : 'Enviarme el enlace'}
                            <ArrowRight className="size-4" aria-hidden />
                        </>
                    )}
                </button>
            </form>
        </div>
    );
}
