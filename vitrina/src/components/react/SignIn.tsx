import { useRef, useState } from 'react';
import { ArrowRight, LoaderCircle } from 'lucide-react';
import { rememberAccount, signIn } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import Field from './Field';

/**
 * inside keeps the page after signing in within the storefront: `next` comes
 * from the query string, and an absolute URL there would send the customer, and
 * their freshly typed password, to another site.
 */
function inside(next: string): string {
    return next.startsWith('/') && !next.startsWith('//') ? next : '/cuenta';
}

/** Signs this browser in to a customer's account. */
export default function SignIn({ next = '/cuenta' }: { next?: string }) {
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    async function submit() {
        const data = new FormData(form.current ?? undefined);

        setSending(true);
        setProblem(noProblem);

        try {
            rememberAccount(await signIn(text(data, 'email'), String(data.get('password') ?? '')));
            window.location.assign(inside(next));
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos entrar a tu cuenta. Vuelve a intentar.'));
            setSending(false);
        }
    }

    return (
        <div className="mx-auto max-w-md px-6 py-12">
            <h1 className="font-display text-4xl font-extrabold tracking-tight">Ingresa</h1>
            <p className="mt-2 text-ink-soft">
                ¿Todavía no tienes cuenta?{' '}
                <a href="/cuenta/registro" className="font-semibold underline underline-offset-4 hover:text-thread-dark">
                    Crea una
                </a>
                .
            </p>

            {problem.message && (
                <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem.message}
                </p>
            )}

            <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                <Field label="Correo" name="email" type="email" error={problem.fields.email} required autoComplete="email" placeholder="ana@ejemplo.com" />
                <Field label="Contraseña" name="password" type="password" error={problem.fields.password} required autoComplete="current-password" />

                <button type="submit" disabled={sending} className="btn btn-primary w-full">
                    {sending ? (
                        <>
                            <LoaderCircle className="size-4 animate-spin" aria-hidden />
                            Entrando…
                        </>
                    ) : (
                        <>
                            Entrar
                            <ArrowRight className="size-4" aria-hidden />
                        </>
                    )}
                </button>

                <a href="/cuenta/clave" className="inline-flex min-h-11 w-full items-center justify-center text-sm font-semibold underline underline-offset-4 hover:text-thread-dark">
                    Olvidé mi contraseña
                </a>
            </form>
        </div>
    );
}
