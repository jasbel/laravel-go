import { useEffect, useRef, useState } from 'react';
import { ArrowRight, LoaderCircle } from 'lucide-react';
import { cart, isEmpty, total, useCart } from '../../lib/cart';
import { account, placeOrder, rememberAccount, rememberOrder } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import { asset, money } from '../../lib/format';
import type { Account } from '../../lib/types';
import CityField from './CityField';
import Field from './Field';
import Thumbnail from './Thumbnail';

/** Takes who is buying and registers the order; the payment comes on the next page. */
export default function Checkout({ cities }: { cities: string[] }) {
    const contents = useCart();
    const { lines, packs } = contents;
    const [mounted, setMounted] = useState(false);
    const [customer, setCustomer] = useState<Account | null>(null);
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);
    const form = useRef<HTMLFormElement>(null);

    // The form waits for the API to say who is buying: the fields are filled
    // once, when they first draw, so a session that already ended must not
    // prefill somebody's old data into them.
    useEffect(() => {
        let wanted = true;

        account()
            .then((found) => {
                if (wanted) {
                    setCustomer(found);
                    rememberAccount(found);
                }
            })
            .catch(() => wanted && setCustomer(null))
            .finally(() => wanted && setMounted(true));

        return () => {
            wanted = false;
        };
    }, []);

    if (!mounted) {
        return <p className="px-6 py-24 text-center text-ink-soft">Preparando tu pedido…</p>;
    }

    if (isEmpty(contents)) {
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
            // The order joins the account on its own: the session travels with
            // every call, and the API reads the buyer from it.
            const placed = await placeOrder({
                customer: {
                    name: text(data, 'name'),
                    phone: text(data, 'phone'),
                    city: text(data, 'city'),
                    email: text(data, 'email') || undefined,
                },
                items: lines.map((line) => ({ variant_id: line.variantId, quantity: line.quantity })),
                packs: packs.map((pack) => ({
                    product_id: pack.productId,
                    units: pack.units,
                    sizes: pack.sizes.map((size) => ({ variant_id: size.variantId, quantity: size.quantity })),
                })),
                delivery_note: text(data, 'delivery_note') || undefined,
            });

            rememberOrder(placed.order, placed.token);
            cart.clear();
            window.location.assign(`/pago/${placed.order.id}?token=${encodeURIComponent(placed.token)}`);
        } catch (error) {
            const next = problemOf(error, 'No pudimos registrar tu pedido. Vuelve a intentar.', 'customer.');
            setProblem(next);
            setSending(false);

            const firstField = Object.keys(next.fields)[0];
            const target = firstField ? form.current?.querySelector<HTMLElement>(`[name="${firstField}"]`) : null;
            if (target) {
                target.focus({ preventScroll: false });
                target.scrollIntoView({ behavior: 'smooth', block: 'center' });
            } else {
                form.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
            }
        }
    }

    return (
        <div className="mx-auto grid max-w-6xl gap-10 px-6 py-12 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <section>
                <h1 className="font-display text-4xl font-extrabold tracking-tight">¿Para quién es?</h1>
                {customer ? (
                    <p className="mt-2 text-ink-soft">
                        Compras con tu cuenta, así que este pedido queda guardado en{' '}
                        <a href="/pedidos" className="font-semibold underline underline-offset-4 hover:text-thread-dark">
                            Mis pedidos
                        </a>
                        .
                    </p>
                ) : (
                    <p className="mt-2 text-ink-soft">
                        No necesitas cuenta. Con tu nombre y tu número basta: con ellos encuentras tu pedido cuando quieras. Si ya tienes cuenta,{' '}
                        <a href="/cuenta/ingresar?seguir=/checkout" className="font-semibold underline underline-offset-4 hover:text-thread-dark">
                            ingresa
                        </a>{' '}
                        y lo guardamos ahí.
                    </p>
                )}

                {problem.message && (
                    <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                        {problem.message}
                    </p>
                )}

                <form ref={form} onSubmit={(event) => void (event.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                    <Field
                        label="¿Cómo te llamas?"
                        name="name"
                        defaultValue={customer ? [customer.name, customer.last_name].filter(Boolean).join(' ') : ''}
                        error={problem.fields.name}
                        required
                        autoComplete="name"
                        placeholder="Ana Pérez"
                    />
                    <Field
                        label="¿A qué WhatsApp te escribimos?"
                        name="phone"
                        type="tel"
                        inputMode="numeric"
                        maxLength={16}
                        defaultValue={customer?.phone ?? ''}
                        error={problem.fields.phone}
                        hint="Ocho dígitos, el número de tu WhatsApp."
                        required
                        autoComplete="tel"
                        placeholder="70712345"
                    />
                    <CityField cities={cities} error={problem.fields.city} value={customer?.city ?? ''} />
                    <p className="-mt-2 text-xs text-ink-soft">Ahí te entregamos tu pedido. Te escribimos por WhatsApp para acordar el lugar.</p>
                    <Field
                        label="Zona o referencia de entrega"
                        name="delivery_note"
                        optional
                        error={problem.fields.delivery_note}
                        hint="Por ejemplo, tu zona, una plaza cercana o en qué horario puedes recibir."
                    >
                        <textarea
                            className="input min-h-24 resize-y"
                            name="delivery_note"
                            rows={2}
                            maxLength={500}
                            placeholder="Ej: Zona Sur, cerca de la plaza o disponible por la tarde"
                        />
                    </Field>
                    <Field
                        label="Correo"
                        name="email"
                        type="email"
                        optional
                        defaultValue={customer?.email ?? ''}
                        error={problem.fields.email}
                        hint="Si no tienes correo, no hay problema."
                        autoComplete="email"
                        placeholder="ana@ejemplo.com"
                    />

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
                    {packs.map((pack) => (
                        <li key={pack.id} className="flex items-center gap-3 py-3">
                            <Thumbnail image={asset(pack.image)} name={pack.name} kind={pack.kind} className="aspect-[3/4] w-12 shrink-0" />
                            <div className="min-w-0 flex-1">
                                <p className="truncate font-semibold">{pack.name}</p>
                                <p className="text-xs text-ink-soft">
                                    {pack.label} surtida · {pack.sizes.map((size) => `${size.quantity} de la ${size.size}`).join(' · ')}
                                </p>
                            </div>
                            <p className="text-sm font-semibold tabular-nums">{money(pack.price)}</p>
                        </li>
                    ))}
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
                    <span className="font-display text-2xl font-extrabold tabular-nums">{money(total(contents))}</span>
                </p>
            </aside>
        </div>
    );
}
