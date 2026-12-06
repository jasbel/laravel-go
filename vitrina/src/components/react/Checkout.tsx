import { useEffect, useRef, useState } from 'react';
import { ArrowRight, LoaderCircle } from 'lucide-react';
import { cart, total, useCart } from '../../lib/cart';
import { placeOrder, rememberOrder } from '../../lib/client';
import { ApiError } from '../../lib/errors';
import { asset, money } from '../../lib/format';
import Thumbnail from './Thumbnail';

type Problem = { message: string; fields: Record<string, string> };

const noProblem: Problem = { message: '', fields: {} };

/** Takes who is buying and registers the order; the payment comes on the next page. */
export default function Checkout() {
    const lines = useCart();
    const [mounted, setMounted] = useState(false);
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    useEffect(() => setMounted(true), []);

    if (!mounted) {
        return <p className="px-6 py-24 text-center text-ink-soft">Preparando tu pedido…</p>;
    }

    if (lines.length === 0) {
        return (
            <div className="mx-auto max-w-xl px-6 py-24 text-center">
                <h1 className="font-display text-4xl font-extrabold tracking-tight">No hay nada para pagar</h1>
                <p className="mt-3 text-ink-soft">Tu carrito está vacío.</p>
                <a href="/productos" className="btn btn-primary mt-8">
                    Ver la tienda
                </a>
            </div>
        );
    }

    async function submit() {
        const data = new FormData(form.current ?? undefined);

        setSending(true);
        setProblem(noProblem);

        try {
            const placed = await placeOrder({
                customer: {
                    name: String(data.get('name') ?? '').trim(),
                    email: String(data.get('email') ?? '').trim(),
                    phone: String(data.get('phone') ?? '').trim() || undefined,
                },
                items: lines.map((line) => ({ variant_id: line.variantId, quantity: line.quantity })),
            });

            rememberOrder(placed.order, placed.token);
            cart.clear();
            window.location.assign(`/pago/${placed.order.id}?token=${encodeURIComponent(placed.token)}`);
        } catch (error) {
            if (error instanceof ApiError) {
                const fields: Record<string, string> = {};
                const stock: string[] = [];

                for (const [key, messages] of Object.entries(error.errors)) {
                    if (key.startsWith('customer.')) {
                        fields[key.slice('customer.'.length)] = messages[0];
                    } else {
                        stock.push(messages[0]);
                    }
                }

                setProblem({ message: stock.length > 0 ? stock.join(' ') : error.message, fields });
            } else {
                setProblem({ ...noProblem, message: 'No pudimos registrar tu pedido. Vuelve a intentar.' });
            }
        }

        setSending(false);
    }

    return (
        <div className="mx-auto grid max-w-6xl gap-10 px-6 py-12 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <section>
                <h1 className="font-display text-4xl font-extrabold tracking-tight">¿Para quién es?</h1>
                <p className="mt-2 text-ink-soft">No necesitas cuenta. Te llegará el estado del pago a tu correo.</p>

                {problem.message && (
                    <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                        {problem.message}
                    </p>
                )}

                <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                    <label className="block">
                        <span className="mb-1.5 block text-sm font-semibold">Nombre y apellido</span>
                        <input className="input" name="name" required autoComplete="name" placeholder="Ana Pérez" />
                        {problem.fields.name && <span className="mt-1 block text-xs font-semibold text-thread-dark">{problem.fields.name}</span>}
                    </label>
                    <label className="block">
                        <span className="mb-1.5 block text-sm font-semibold">Correo</span>
                        <input className="input" name="email" type="email" required autoComplete="email" placeholder="ana@ejemplo.com" />
                        {problem.fields.email && <span className="mt-1 block text-xs font-semibold text-thread-dark">{problem.fields.email}</span>}
                    </label>
                    <label className="block">
                        <span className="mb-1.5 block text-sm font-semibold">
                            Teléfono <span className="font-normal text-ink-soft">(opcional)</span>
                        </span>
                        <input className="input" name="phone" type="tel" autoComplete="tel" placeholder="70712345" />
                        {problem.fields.phone && <span className="mt-1 block text-xs font-semibold text-thread-dark">{problem.fields.phone}</span>}
                    </label>

                    <button type="submit" disabled={sending} className="btn btn-primary w-full sm:w-auto">
                        {sending ? (
                            <>
                                <LoaderCircle className="size-4 animate-spin" aria-hidden />
                                Registrando pedido…
                            </>
                        ) : (
                            <>
                                Continuar al pago
                                <ArrowRight className="size-4" aria-hidden />
                            </>
                        )}
                    </button>
                </form>
            </section>

            <aside className="seam self-start pt-6 lg:sticky lg:top-28">
                <h2 className="font-display text-2xl font-bold">Tu pedido</h2>
                <ul className="mt-4 divide-y divide-ink/10">
                    {lines.map((line) => (
                        <li key={line.variantId} className="flex items-center gap-3 py-3">
                            <Thumbnail image={asset(line.image)} name={line.name} kind={line.kind} className="aspect-[3/4] w-12 shrink-0" />
                            <div className="min-w-0 flex-1">
                                <p className="truncate font-semibold">{line.name}</p>
                                <p className="text-xs text-ink-soft">
                                    Talla {line.size} · {line.quantity} × {money(line.price)}
                                </p>
                            </div>
                            <p className="text-sm font-semibold tabular-nums">{money(Number(line.price) * line.quantity)}</p>
                        </li>
                    ))}
                </ul>
                <p className="mt-4 flex items-baseline justify-between border-t border-ink/15 pt-4">
                    <span className="font-display text-lg font-bold">Total</span>
                    <span className="font-display text-2xl font-extrabold tabular-nums">{money(total(lines))}</span>
                </p>
            </aside>
        </div>
    );
}
