import { useEffect, useMemo, useRef, useState } from 'react';
import { ArrowRight, Banknote, Check, LoaderCircle, MapPin, QrCode, Sparkles, Tag } from 'lucide-react';
import { cart, perfumeLines, perfumeTotal, useCart } from '../../lib/cart';
import {
    account,
    fetchPerfumeConfig,
    knownAccount,
    lookupAgreement,
    placePerfumeOrder,
    rememberAccount,
    rememberOrder,
} from '../../lib/client';
import { ApiError } from '../../lib/errors';
import { noProblem, problemOf, text, type Problem } from '../../lib/form';
import { asset, money } from '../../lib/format';
import type { Account, AgreementView, PaymentMode, PerfumeConfig } from '../../lib/types';
import Field from './Field';
import Thumbnail from './Thumbnail';

type Props = {
    config: PerfumeConfig;
    /** Acuerdo cargado directamente desde un enlace /perfumes/acuerdo/[token]. */
    fixedAgreement?: AgreementView | null;
    /** Código de acuerdo que vino desde el carrito (?acuerdo=AC-XXXX). */
    initialAgreementCode?: string;
};

/** Checkout exclusivo de perfumería: entrega personal en Cochabamba, rebaja acordada y pago contra entrega o QR. */
export default function PerfumeCheckout({ config: initialConfig, fixedAgreement = null, initialAgreementCode = '' }: Props) {
    const contents = useCart();
    const lines = perfumeLines(contents);

    const [mounted, setMounted] = useState(false);
    const [config, setConfig] = useState<PerfumeConfig>(initialConfig);
    const [customer, setCustomer] = useState<Account | null>(null);
    const [name, setName] = useState(fixedAgreement?.customer_name ?? '');
    const [phone, setPhone] = useState('');
    const [email, setEmail] = useState('');
    const [city, setCity] = useState(initialConfig.allowed_cities[0] ?? 'Cochabamba');
    const [selectedOptionId, setSelectedOptionId] = useState<number | null>(null);
    const [paymentMode, setPaymentMode] = useState<PaymentMode>(
        initialConfig.allow_on_delivery ? 'on_delivery' : 'prepaid',
    );
    const [agreementInput, setAgreementInput] = useState(initialAgreementCode);
    const [appliedAgreement, setAppliedAgreement] = useState<AgreementView | null>(fixedAgreement);
    const [agreementError, setAgreementError] = useState('');
    const [checkingCode, setCheckingCode] = useState(false);
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState<Problem>(noProblem);

    const form = useRef<HTMLFormElement>(null);
    const touched = useRef({ name: Boolean(fixedAgreement?.customer_name), phone: false, email: false });

    useEffect(() => {
        let wanted = true;
        const cached = knownAccount();
        if (cached) {
            setCustomer(cached);
            if (!touched.current.name) {
                setName([cached.name, cached.last_name].filter(Boolean).join(' '));
            }
            setPhone(cached.phone ?? '');
            setEmail(cached.email ?? '');
        }
        setMounted(true);

        account()
            .then((found) => {
                if (!wanted) return;
                setCustomer(found);
                rememberAccount(found);
                if (!touched.current.name) {
                    setName([found.name, found.last_name].filter(Boolean).join(' '));
                }
                if (!touched.current.phone && found.phone) setPhone(found.phone);
                if (!touched.current.email && found.email) setEmail(found.email);
            })
            .catch(() => undefined);

        return () => {
            wanted = false;
        };
    }, []);

    useEffect(() => {
        if (initialConfig.delivery_options.length > 0) return;
        let wanted = true;
        fetchPerfumeConfig()
            .then((fresh) => {
                if (!wanted) return;
                setConfig(fresh);
                if (fresh.allowed_cities.length > 0) {
                    setCity(fresh.allowed_cities[0]);
                }
                if (!fresh.allow_on_delivery) {
                    setPaymentMode('prepaid');
                }
            })
            .catch(() => undefined);
        return () => {
            wanted = false;
        };
    }, [initialConfig.delivery_options.length]);

    useEffect(() => {
        if (fixedAgreement || !initialAgreementCode.trim()) return;
        void verifyCode(initialAgreementCode);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const cityOptions = useMemo(
        () => config.delivery_options.filter((opt) => opt.city === city),
        [city, config.delivery_options],
    );

    useEffect(() => {
        setSelectedOptionId((current) => {
            if (current !== null && cityOptions.some((opt) => opt.id === current)) {
                return current;
            }
            return cityOptions.length > 0 ? cityOptions[0].id : null;
        });
    }, [cityOptions]);

    async function verifyCode(rawCode: string) {
        const clean = rawCode.trim();
        if (!clean) {
            setAppliedAgreement(null);
            setAgreementError('');
            return;
        }
        setCheckingCode(true);
        setAgreementError('');
        try {
            const found = await lookupAgreement(clean);
            if (!found.redeemable) {
                setAppliedAgreement(null);
                setAgreementError('Ese código ya fue utilizado, venció o todavía espera aprobación.');
            } else {
                setAppliedAgreement(found);
            }
        } catch (error) {
            setAppliedAgreement(null);
            setAgreementError(error instanceof ApiError ? error.message : 'No encontramos ese código de acuerdo.');
        } finally {
            setCheckingCode(false);
        }
    }

    if (!mounted && !fixedAgreement) {
        return <div className="mx-auto min-h-[60vh] w-full max-w-6xl px-4 py-8 sm:px-6 sm:py-12" aria-busy="true" />;
    }

    const fromAgreement = fixedAgreement !== null;
    if (!fromAgreement && lines.length === 0) {
        return (
            <div className="mx-auto max-w-xl px-6 py-24 text-center">
                <Sparkles className="mx-auto size-10 text-thread" aria-hidden />
                <h1 className="mt-4 font-display text-3xl font-extrabold tracking-tight sm:text-4xl">
                    No hay perfumes en tu carrito
                </h1>
                <p className="mt-3 text-ink-soft">Elige tus perfumes y vuelve aquí para coordinar tu entrega personal en Cochabamba.</p>
                <a href="/perfumes" className="btn btn-primary mt-8 w-full sm:w-auto">
                    Ver perfumes
                </a>
            </div>
        );
    }

    const regularSum = appliedAgreement
        ? Number(appliedAgreement.original_total)
        : perfumeTotal(contents);
    const finalSum = appliedAgreement?.agreed_total
        ? Number(appliedAgreement.agreed_total)
        : perfumeTotal(contents);
    const discount = Math.max(0, regularSum - finalSum);

    async function submit() {
        const data = new FormData(form.current ?? undefined);
        const cleanName = name.trim() || text(data, 'name');
        const cleanPhone = phone.trim() || text(data, 'phone');
        const cleanEmail = email.trim() || text(data, 'email');

        const localErrors: Record<string, string> = {};
        if (!cleanName) localErrors.name = 'Escribe tu nombre para coordinar la entrega.';
        if (cleanPhone.replace(/\D/g, '').length < 7) localErrors.phone = 'Escribe un número de WhatsApp válido (8 dígitos).';
        if (cityOptions.length > 0 && selectedOptionId === null) {
            localErrors.delivery_option_id = 'Elige el punto de entrega personal.';
        }

        if (Object.keys(localErrors).length > 0) {
            setProblem({ message: 'Revisa los campos marcados antes de continuar.', fields: localErrors });
            return;
        }

        setSending(true);
        setProblem(noProblem);

        try {
            const agreementKey = fixedAgreement
                ? fixedAgreement.token || fixedAgreement.code
                : appliedAgreement
                  ? appliedAgreement.token || appliedAgreement.code
                  : undefined;

            const placed = await placePerfumeOrder({
                customer: {
                    name: cleanName,
                    phone: cleanPhone,
                    city,
                    email: cleanEmail || undefined,
                },
                items: fromAgreement
                    ? []
                    : lines.map((line) => ({ variant_id: line.variantId, quantity: line.quantity })),
                agreement: agreementKey,
                payment_mode: paymentMode,
                delivery_option_id: selectedOptionId ?? undefined,
                delivery_note: text(data, 'delivery_note') || undefined,
            });

            rememberOrder(placed.order, placed.token);
            if (!fromAgreement) {
                cart.clearSection('perfumes');
            }
            window.location.assign(`/pago/${placed.order.id}?token=${encodeURIComponent(placed.token)}`);
        } catch (error) {
            setProblem(problemOf(error, 'No pudimos registrar tu pedido de perfumes. Vuelve a intentar.', 'customer.'));
            setSending(false);
        }
    }

    const summaryItems = appliedAgreement
        ? appliedAgreement.items.map((item, idx) => (
              <li key={idx} className="flex items-center gap-3 py-3">
                  <Thumbnail image={asset(item.image)} name={item.product_name} kind="perfumes" section="perfumes" className="aspect-[3/4] w-12 shrink-0" />
                  <div className="min-w-0 flex-1">
                      <p className="truncate font-semibold">{item.product_name}</p>
                      <p className="text-xs text-ink-soft">
                          {item.presentation} · {item.quantity} ×{' '}
                          <span className="line-through">{money(item.regular_unit_price)}</span>{' '}
                          <strong className="text-ink">{money(item.agreed_unit_price)}</strong>
                      </p>
                  </div>
                  <p className="shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums">{money(item.subtotal)}</p>
              </li>
          ))
        : lines.map((line) => (
              <li key={line.variantId} className="flex items-center gap-3 py-3">
                  <Thumbnail image={asset(line.image)} name={line.name} kind={line.kind} section="perfumes" className="aspect-[3/4] w-12 shrink-0" />
                  <div className="min-w-0 flex-1">
                      <p className="truncate font-semibold">{line.name}</p>
                      <p className="text-xs text-ink-soft">
                          {[line.brand, line.size].filter(Boolean).join(' · ')} · {line.quantity} × {money(line.price)}
                      </p>
                  </div>
                  <p className="shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums">
                      {money(Number(line.price) * line.quantity)}
                  </p>
              </li>
          ));

    return (
        <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-8 px-4 py-6 sm:px-6 sm:py-12 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:gap-10">
            <section className="min-w-0">
                <p className="tag text-thread-dark">Perfumería · Entrega personal</p>
                <h1 className="mt-2 font-display text-3xl font-extrabold tracking-tight sm:text-4xl">
                    {fromAgreement ? 'Confirmar precio acordado' : 'Confirmar pedido de perfumes'}
                </h1>
                <p className="mt-2 text-sm text-ink-soft">
                    Por el momento entregamos perfumes en persona únicamente en{' '}
                    <strong className="text-ink">{config.allowed_cities.join(', ')}</strong>.
                    {customer && ' Este pedido quedará guardado en Mis pedidos.'}
                </p>

                {problem.message && (
                    <p role="alert" className="seam mt-5 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark break-words">
                        {problem.message}
                        {problem.fields.agreement && <span className="mt-1 block">{problem.fields.agreement}</span>}
                    </p>
                )}

                {!fromAgreement && (
                    <div className="mt-5 border border-ink/15 bg-linen/50 p-4">
                        <p className="flex items-center gap-1.5 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                            <Tag className="size-3.5 text-thread" aria-hidden />
                            Código de rebaja acordada (opcional)
                        </p>
                        <div className="mt-2 flex gap-2">
                            <input
                                type="text"
                                className="input flex-1 font-mono uppercase"
                                value={agreementInput}
                                onChange={(e) => setAgreementInput(e.target.value)}
                                placeholder="Ej: AC-7K4M9P"
                            />
                            <button
                                type="button"
                                onClick={() => void verifyCode(agreementInput)}
                                disabled={checkingCode}
                                className="btn btn-secondary shrink-0 px-4"
                            >
                                {checkingCode ? 'Buscando…' : 'Aplicar'}
                            </button>
                        </div>
                        {appliedAgreement && (
                            <p className="mt-2 flex items-center gap-1.5 text-xs font-semibold text-moss">
                                <Check className="size-4" aria-hidden />
                                Acuerdo {appliedAgreement.code} aplicado: ahorras {money(discount)}.
                            </p>
                        )}
                        {agreementError && (
                            <p role="alert" className="mt-2 text-xs font-semibold text-thread-dark">
                                {agreementError}
                            </p>
                        )}
                    </div>
                )}

                <form ref={form} onSubmit={(e) => void (e.preventDefault(), submit())} noValidate className="mt-6 space-y-5">
                    <Field
                        label="¿Cómo te llamas?"
                        name="name"
                        value={name}
                        onChange={(e) => {
                            touched.current.name = true;
                            setName(e.target.value);
                        }}
                        error={problem.fields.name}
                        required
                        placeholder="Ana Pérez"
                    />
                    <Field
                        label="¿A qué WhatsApp coordinamos tu entrega?"
                        name="phone"
                        type="tel"
                        inputMode="numeric"
                        maxLength={16}
                        value={phone}
                        onChange={(e) => {
                            touched.current.phone = true;
                            setPhone(e.target.value);
                        }}
                        error={problem.fields.phone}
                        hint="Ocho dígitos, para coordinar día y hora de la entrega personal."
                        required
                        placeholder="70712345"
                    />

                    <div>
                        <span className="mb-1.5 block text-sm font-semibold text-ink">Ciudad de entrega</span>
                        {config.allowed_cities.length > 1 ? (
                            <select className="input" name="city" value={city} onChange={(e) => setCity(e.target.value)}>
                                {config.allowed_cities.map((c) => (
                                    <option key={c} value={c}>
                                        {c}
                                    </option>
                                ))}
                            </select>
                        ) : (
                            <div className="flex items-center gap-2 border border-ink/20 bg-linen/60 px-3.5 py-2.5 text-sm font-semibold text-ink">
                                <MapPin className="size-4 shrink-0 text-thread" aria-hidden />
                                {city} — entrega personal únicamente
                            </div>
                        )}
                        {problem.fields.city && (
                            <span role="alert" className="mt-1 block text-xs font-semibold text-thread-dark">
                                {problem.fields.city}
                            </span>
                        )}
                    </div>

                    <fieldset className="min-w-0 space-y-2.5">
                        <legend className="text-sm font-semibold text-ink">Punto de entrega personal en {city}</legend>
                        {cityOptions.length > 0 ? (
                            <div className="space-y-2.5">
                                {cityOptions.map((option) => {
                                    const checked = selectedOptionId === option.id;
                                    return (
                                        <label
                                            key={option.id}
                                            className={`flex min-h-14 cursor-pointer items-start gap-3 border p-3.5 transition-colors ${
                                                checked
                                                    ? 'border-thread bg-thread/8 ring-1 ring-thread'
                                                    : 'border-ink/20 bg-paper hover:border-ink/45'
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
                                                <span className="flex items-start gap-1.5 text-sm font-semibold text-ink">
                                                    <MapPin className="mt-0.5 size-4 shrink-0 text-thread" aria-hidden />
                                                    <span>{option.name}</span>
                                                </span>
                                                {option.description && (
                                                    <span className="mt-1 block text-xs text-ink-soft">{option.description}</span>
                                                )}
                                            </span>
                                        </label>
                                    );
                                })}
                            </div>
                        ) : (
                            <p className="border border-ink/15 bg-linen/40 px-4 py-3 text-sm text-ink-soft">
                                Coordinaremos el punto y horario de entrega personal en {city} por WhatsApp.
                            </p>
                        )}
                        {problem.fields.delivery_option_id && (
                            <span role="alert" className="block text-xs font-semibold text-thread-dark">
                                {problem.fields.delivery_option_id}
                            </span>
                        )}
                    </fieldset>

                    <fieldset className="min-w-0 space-y-2.5">
                        <legend className="text-sm font-semibold text-ink">¿Cómo prefieres pagar?</legend>
                        <div className="grid gap-2.5 sm:grid-cols-2">
                            {config.allow_on_delivery && (
                                <label
                                    className={`flex cursor-pointer items-start gap-3 border p-3.5 transition-colors ${
                                        paymentMode === 'on_delivery'
                                            ? 'border-moss bg-moss/10 ring-1 ring-moss'
                                            : 'border-ink/20 bg-paper hover:border-ink/45'
                                    }`}
                                >
                                    <input
                                        type="radio"
                                        name="payment_mode"
                                        value="on_delivery"
                                        checked={paymentMode === 'on_delivery'}
                                        onChange={() => setPaymentMode('on_delivery')}
                                        className="mt-0.5 size-5 shrink-0 accent-moss"
                                    />
                                    <span>
                                        <span className="flex items-center gap-1.5 text-sm font-semibold text-ink">
                                            <Banknote className="size-4 text-moss" aria-hidden />
                                            Pago contra entrega
                                        </span>
                                        <span className="mt-1 block text-xs text-ink-soft">
                                            Pagas en efectivo o por QR al recibir tu perfume en Cochabamba.
                                        </span>
                                    </span>
                                </label>
                            )}
                            <label
                                className={`flex cursor-pointer items-start gap-3 border p-3.5 transition-colors ${
                                    paymentMode === 'prepaid'
                                        ? 'border-denim bg-denim/8 ring-1 ring-denim'
                                        : 'border-ink/20 bg-paper hover:border-ink/45'
                                }`}
                            >
                                <input
                                    type="radio"
                                    name="payment_mode"
                                    value="prepaid"
                                    checked={paymentMode === 'prepaid'}
                                    onChange={() => setPaymentMode('prepaid')}
                                    className="mt-0.5 size-5 shrink-0 accent-denim"
                                />
                                <span>
                                    <span className="flex items-center gap-1.5 text-sm font-semibold text-ink">
                                        <QrCode className="size-4 text-denim" aria-hidden />
                                        Pagar ahora con QR
                                    </span>
                                    <span className="mt-1 block text-xs text-ink-soft">
                                        Pagas por QR o transferencia antes de coordinar la entrega.
                                    </span>
                                </span>
                            </label>
                        </div>
                    </fieldset>

                    <Field
                        label="Horario o aclaración para la entrega"
                        name="delivery_note"
                        optional
                        error={problem.fields.delivery_note}
                    >
                        <textarea
                            className="input min-h-20 resize-y"
                            name="delivery_note"
                            rows={2}
                            maxLength={500}
                            placeholder="Ej: Puedo pasar hoy a las 17:00 por El Prado."
                        />
                    </Field>

                    <Field
                        label="Correo"
                        name="email"
                        type="email"
                        optional
                        value={email}
                        onChange={(e) => {
                            touched.current.email = true;
                            setEmail(e.target.value);
                        }}
                        error={problem.fields.email}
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
                                {paymentMode === 'on_delivery'
                                    ? `Confirmar contra entrega · ${money(finalSum)}`
                                    : `Continuar al pago · ${money(finalSum)}`}
                                <ArrowRight className="size-4 shrink-0" aria-hidden />
                            </>
                        )}
                    </button>
                </form>
            </section>

            <aside className="seam min-w-0 self-start pt-6 lg:sticky lg:top-28">
                <h2 className="font-display text-2xl font-bold">Tu pedido de perfumes</h2>
                <ul className="mt-4 divide-y divide-ink/10">{summaryItems}</ul>
                <dl className="mt-4 space-y-2 border-t border-ink/15 pt-4 text-sm">
                    {discount > 0 && (
                        <>
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Precio normal</dt>
                                <dd className="tabular-nums line-through">{money(regularSum)}</dd>
                            </div>
                            <div className="flex justify-between gap-4 font-semibold text-moss">
                                <dt>Rebaja acordada</dt>
                                <dd className="tabular-nums">− {money(discount)}</dd>
                            </div>
                        </>
                    )}
                    <div className="flex items-baseline justify-between gap-4">
                        <dt className="font-display text-lg font-bold">Total</dt>
                        <dd className="font-display text-2xl font-extrabold tabular-nums">{money(finalSum)}</dd>
                    </div>
                </dl>
            </aside>
        </div>
    );
}
