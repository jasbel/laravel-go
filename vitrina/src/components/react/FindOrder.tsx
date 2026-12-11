import { useRef, useState } from 'react';
import { ArrowRight, LoaderCircle, MessageCircle } from 'lucide-react';
import { findOrder, rememberOrder } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import { whatsappLink } from '../../lib/format';
import Field from './Field';

/**
 * Finds an order again for the customer who bought without an account and
 * without an email: their number and the code of the order are what they have.
 */
export default function FindOrder() {
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    const help = whatsappLink('Hola, no encuentro mi pedido.');

    async function submit() {
        const data = new FormData(form.current ?? undefined);

        setSending(true);
        setProblem(noProblem);

        try {
            const found = await findOrder(text(data, 'phone'), text(data, 'code'));

            rememberOrder({ id: found.id, code: text(data, 'code') }, found.token);
            window.location.assign(`/pago/${found.id}?token=${encodeURIComponent(found.token)}`);
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos buscar tu pedido. Vuelve a intentar.'));
            setSending(false);
        }
    }

    return (
        <div className="mx-auto max-w-md px-6 py-12">
            <h1 className="font-display text-4xl font-extrabold tracking-tight">Buscar mi pedido</h1>
            <p className="mt-2 text-ink-soft">Escribe el número con el que compraste y el código del pedido, que empieza con PED.</p>

            {problem.message && (
                <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem.message}
                </p>
            )}

            <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                <Field
                    label="Tu número de WhatsApp"
                    name="phone"
                    type="tel"
                    inputMode="numeric"
                    maxLength={16}
                    error={problem.fields.phone}
                    hint="El mismo con el que hiciste el pedido."
                    required
                    autoComplete="tel"
                    placeholder="70712345"
                />
                <Field
                    label="Código del pedido"
                    name="code"
                    error={problem.fields.code}
                    hint="Está en la página de tu pedido, como PED-000123."
                    required
                    maxLength={20}
                    placeholder="PED-000123"
                />

                <button type="submit" disabled={sending} className="btn btn-primary w-full">
                    {sending ? (
                        <>
                            <LoaderCircle className="size-4 animate-spin" aria-hidden />
                            Buscando…
                        </>
                    ) : (
                        <>
                            Buscar mi pedido
                            <ArrowRight className="size-4" aria-hidden />
                        </>
                    )}
                </button>
            </form>

            {help && (
                <a href={help} target="_blank" rel="noreferrer" className="btn btn-secondary mt-5 w-full">
                    <MessageCircle className="size-5" aria-hidden />
                    No tengo el código: escríbenos
                </a>
            )}
        </div>
    );
}
