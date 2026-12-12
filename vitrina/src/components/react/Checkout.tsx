import { useEffect, useMemo, useRef, useState } from 'react';
import { ArrowRight, LoaderCircle, MapPin } from 'lucide-react';
import { cart, isEmpty, total, useCart } from '../../lib/cart';
import { account, deliveryOptions as fetchDeliveryOptions, placeOrder, rememberAccount, rememberOrder } from '../../lib/client';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import { asset, money } from '../../lib/format';
import type { Account, DeliveryOption } from '../../lib/types';
import CityField from './CityField';
import Field from './Field';
import Thumbnail from './Thumbnail';

type Props = {
    cities: string[];
    deliveryOptions: DeliveryOption[];
};

/** Takes who is buying and registers the order; the payment comes on the next page. */
export default function Checkout({ cities, deliveryOptions: initialOptions }: Props) {
    const contents = useCart();
    const { lines, packs } = contents;
    const [mounted, setMounted] = useState(false);
    const [customer, setCustomer] = useState<Account | null>(null);
    const [options, setOptions] = useState<DeliveryOption[]>(initialOptions);
    const [city, setCity] = useState('');
    const [selectedOptionId, setSelectedOptionId] = useState<number | null>(null);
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
                    if (found.city) {
                        setCity(found.city);
                    }
                }
            })
            .catch(() => wanted && setCustomer(null))
            .finally(() => wanted && setMounted(true));

        return () => {
            wanted = false;
        };
    }, []);

    // Si SSR no pudo leer las opciones de entrega, las pedimos desde el navegador.
    useEffect(() => {
        if (initialOptions.length > 0) {
            return;
        }
        let wanted = true;

        void fetchDeliveryOptions()
            .then((answer) => wanted && setOptions(answer.options))
            .catch(() => {});

        return () => {
            wanted = false;
        };
    }, [initialOptions.length]);

    const cityOptions = useMemo(
        () => (city ? options.filter((opt) => opt.city === null || opt.city === city) : []),
        [city, options],
    );

    // Al cambiar de ciudad, conservamos la selección solo si sigue aplicando;
    // si la ciudad tiene una sola opción fija, la marcamos para ahorrar un toque.
    useEffect(() => {
        setSelectedOptionId((current) => {
            if (current !== null && cityOptions.some((opt) => opt.id === current)) {
                return current;
            }
            if (cityOptions.length === 1) {
                return cityOptions[0].id;
            }

            return null;
        });
    }, [cityOptions]);

    if (!mounted) {
        return <p className="px-6 py-24 text-center text-ink-soft">Preparando tu pedido…</p>;
    }

    if (isEmpty(contents)) {
        return (
            <div className="mx-auto max-w-xl px-6 py-24 text-center">
                <h1 className="font-display text-3xl font-extrabold tracking-tight sm:text-4xl">No hay nada para pagar</h1>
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
                    city: city || text(data, 'city'),
                    email: text(data, 'email') || undefined,
                },
                items: lines.map((line) => ({ variant_id: line.variantId, quantity: line.quantity })),
                packs: packs.map((pack) => ({
                    product_id: pack.productId,
                    units: pack.units,
                    sizes: pack.sizes.map((size) => ({ variant_id: size.variantId, quantity: size.quantity })),
                })),
                delivery_option_id: selectedOptionId ?? undefined,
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
            const target = firstField
                ? (form.current?.querySelector<HTMLElement>(`[name="${firstField}"]`) ??
                      (firstField === 'delivery_option_id' ? form.current?.querySelector<HTMLElement>('#delivery-options') : null))
                : null;
            if (target) {
                target.focus({ preventScroll: false });
                target.scrollIntoView({ behavior: 'smooth', block: 'center' });
            } else {
                form.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
            }
        }
    }

    return (
        <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-8 px-4 py-8 sm:px-6 sm:py-12 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:gap-10">
            <section className="min-w-0">
                <h1 className="font-display text-3xl font-extrabold tracking-tight sm:text-4xl">¿Para quién es?</h1>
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
                    <p role="alert" className="seam mt-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark break-words">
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
                    <CityField cities={cities} error={problem.fields.city} value={city} onChange={setCity} />

                    <fieldset id="delivery-options" tabIndex={-1} className="min-w-0 space-y-2.5 outline-none">
                        <legend className="text-sm font-semibold text-ink">¿Cómo prefieres recibir tu pedido?</legend>
                        {!city ? (
                            <p className="border border-dashed border-ink/25 bg-linen/40 px-4 py-3 text-sm text-ink-soft">
                                Elige primero tu ciudad para ver los puntos y opciones de entrega disponibles.
                            </p>
                        ) : cityOptions.length > 0 ? (
                            <div className="space-y-2.5">
                                {cityOptions.map((option) => {
                                    const checked = selectedOptionId === option.id;

                                    return (
                                        <label
                                            key={option.id}
                                            className={`flex min-h-14 cursor-pointer items-start gap-3 border p-3.5 transition-colors ${
                                                checked
                                                    ? 'border-thread bg-thread/8 ring-1 ring-thread'
                                                    : 'border-ink/20 bg-paper hover:border-ink/45 hover:bg-linen/50'
                                            }`}
                                        >
                                            <input
                                                type="radio"
                                                name="delivery_option_id"
                                                value={option.id}
                                                checked={checked}
                                                onChange={() => setSelectedOptionId(option.id)}
                                                className="mt-0.5 size-5 shrink-0 accent-thread"
                                            />
                                            <span className="min-w-0 flex-1">
                                                <span className="flex items-center gap-1.5 text-sm font-semibold text-ink sm:text-base">
                                                    <MapPin className="size-4 shrink-0 text-thread" aria-hidden />
                                                    <span className="break-words">{option.name}</span>
                                                </span>
                                                {option.description && (
                                                    <span className="mt-1 block text-xs text-ink-soft break-words sm:text-sm">{option.description}</span>
                                                )}
                                            </span>
                                        </label>
                                    );
                                })}
                            </div>
                        ) : (
                            <p className="border border-ink/15 bg-linen/40 px-4 py-3 text-sm text-ink-soft">
                                Coordinamos tu entrega en <strong className="text-ink">{city}</strong> por WhatsApp al confirmar el pago.
                            </p>
                        )}
                        {problem.fields.delivery_option_id && (
                            <span className="block text-xs font-semibold text-thread-dark">{problem.fields.delivery_option_id}</span>
                        )}
                    </fieldset>

                    <Field
                        label="Horario o aclaración de entrega"
                        name="delivery_note"
                        optional
                        error={problem.fields.delivery_note}
                        hint="Solo si quieres avisar un horario preferido o algún dato adicional."
                    >
                        <textarea
                            className="input min-h-20 resize-y"
                            name="delivery_note"
                            rows={2}
                            maxLength={500}
                            placeholder="Ej: Puedo pasar por la tarde, o avisar antes por WhatsApp"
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
                                <LoaderCircle className="size-4 shrink-0 animate-spin" aria-hidden />
                                Registrando pedido…
                            </>
                        ) : (
                            <>
                                Continuar al pago
                                <ArrowRight className="size-4 shrink-0" aria-hidden />
                            </>
                        )}
                    </button>
                </form>
            </section>

            <aside className="seam min-w-0 self-start pt-6 lg:sticky lg:top-28">
                <h2 className="font-display text-2xl font-bold">Tu pedido</h2>
                <ul className="mt-4 divide-y divide-ink/10">
                    {packs.map((pack) => (
                        <li key={pack.id} className="flex items-center gap-3 py-3">
                            <Thumbnail image={asset(pack.image)} name={pack.name} kind={pack.kind} className="aspect-[3/4] w-12 shrink-0" />
                            <div className="min-w-0 flex-1">
                                <p className="truncate font-semibold">{pack.name}</p>
                                <p className="text-xs text-ink-soft break-words">
                                    {pack.label} surtida · {pack.sizes.map((size) => `${size.quantity} de la ${size.size}`).join(' · ')}
                                </p>
                            </div>
                            <p className="shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums">{money(pack.price)}</p>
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
                            <p className="shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums">{money(Number(line.price) * line.quantity)}</p>
                        </li>
                    ))}
                </ul>
                <p className="mt-4 flex items-baseline justify-between gap-4 border-t border-ink/15 pt-4">
                    <span className="font-display text-lg font-bold">Total</span>
                    <span className="font-display text-2xl font-extrabold whitespace-nowrap tabular-nums">{money(total(contents))}</span>
                </p>
            </aside>
        </div>
    );
}
