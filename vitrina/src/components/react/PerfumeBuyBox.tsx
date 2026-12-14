import { useEffect, useRef, useState } from 'react';
import { ArrowRight, BadgePercent, Check, LoaderCircle, MapPin, MessageCircle, ShoppingBag } from 'lucide-react';
import { cart, useCart, type Contents } from '../../lib/cart';
import { knownAccount, submitPerfumeOffer } from '../../lib/client';
import { noProblem, problemOf, type Problem } from '../../lib/form';
import { money, whatsappTo } from '../../lib/format';
import type { AgreementView, Perfume, PerfumeConfig } from '../../lib/types';

type Props = {
    product: Perfume;
    config: PerfumeConfig;
};

/** Caja de compra para perfumes: agrega al carrito único, permite proponer rebaja y consulta al WhatsApp de perfumería. */
export default function PerfumeBuyBox({ product, config }: Props) {
    const contents = useCart();
    const variants = product.variants;
    const [variantId, setVariantId] = useState<number>(variants[0]?.id ?? product.default_variant_id ?? 0);
    const [quantity, setQuantity] = useState(1);
    const [added, setAdded] = useState('');
    const [addedBanner, setAddedBanner] = useState('');
    const [here, setHere] = useState('');

    const [showOffer, setShowOffer] = useState(false);
    const [offerPrice, setOfferPrice] = useState('');
    const [offerName, setOfferName] = useState('');
    const [offerPhone, setOfferPhone] = useState('');
    const [offerNote, setOfferNote] = useState('');
    const [sendingOffer, setSendingOffer] = useState(false);
    const [offerProblem, setOfferProblem] = useState<Problem>(noProblem);
    const [offerResult, setOfferResult] = useState<AgreementView | null>(null);

    const reset = useRef<number | undefined>(undefined);
    useEffect(() => () => window.clearTimeout(reset.current), []);
    useEffect(() => {
        setHere(window.location.href);
        const cached = knownAccount();
        if (cached) {
            setOfferName([cached.name, cached.last_name].filter(Boolean).join(' '));
            setOfferPhone(cached.phone ?? '');
        }
    }, []);

    const variant = variants.find((v) => v.id === variantId) ?? variants[0] ?? null;
    const available = variant ? left(contents, variant.id, variant.stock) : 0;
    const isOnOrderOnly = Boolean(variant && variant.stock === 0 && product.on_order);
    const wanted = isOnOrderOnly ? Math.max(1, quantity) : Math.min(quantity, Math.max(available, 1));
    const regularSubtotal = Number(product.price) * wanted;
    const linkSuffix = here ? ` (${here})` : '';

    const waConsult = whatsappTo(
        config.whatsapp,
        isOnOrderOnly
            ? `Hola, quiero encargar el perfume «${product.name}» (${product.brand ?? 'Perfumería'}, ${product.volume}, ${wanted} u., ${money(product.price)} c/u) en Cochabamba. ¿Cuándo llega el próximo pedido?${linkSuffix}`
            : `Hola, me interesa el perfume «${product.name}» (${product.brand ?? 'Perfumería'}, ${product.volume}, ${money(product.price)}) con entrega personal en Cochabamba.${linkSuffix}`,
    );

    function add() {
        if (!variant || available === 0) return;

        cart.add(
            {
                variantId: variant.id,
                productId: product.id,
                slug: product.slug,
                name: product.name,
                section: 'perfumes',
                brand: product.brand,
                kind: product.category.slug,
                size: variant.size,
                price: product.price,
                image: product.images[0]?.url ?? null,
                stock: variant.stock,
            },
            wanted,
        );

        const unitsText = wanted === 1 ? '1 unidad' : `${wanted} unidades`;
        setAdded('Agregado');
        setAddedBanner(`Agregaste ${unitsText} de ${product.name} a tu carrito.`);
        window.clearTimeout(reset.current);
        reset.current = window.setTimeout(() => setAdded(''), 2500);
    }

    async function sendOffer(event: { preventDefault(): void }) {
        event.preventDefault();
        setSendingOffer(true);
        setOfferProblem(noProblem);

        try {
            const created = await submitPerfumeOffer({
                product_id: product.id,
                variant_id: variant?.id,
                quantity: wanted,
                proposed_total: offerPrice.trim(),
                customer_name: offerName.trim(),
                customer_phone: offerPhone.trim(),
                note: offerNote.trim() || undefined,
            });
            setOfferResult(created);
        } catch (error) {
            setOfferProblem(problemOf(error, 'No pudimos enviar tu propuesta. Revisa los datos e intenta de nuevo.'));
        } finally {
            setSendingOffer(false);
        }
    }

    const offerPendingWa = offerResult
        ? whatsappTo(
              config.whatsapp,
              `Hola, soy ${offerName || 'cliente'}. Envié la propuesta de rebaja ${offerResult.code} por ${wanted}× «${product.name}» ofreciendo ${money(offerResult.proposed_total ?? offerPrice)} (entrega en Cochabamba). ¿Podemos acordar el precio?`,
          )
        : null;

    return (
        <div className="space-y-5">
            {variants.length > 1 && (
                <fieldset>
                    <legend className="text-sm font-semibold">Presentación</legend>
                    <div className="mt-2 flex flex-wrap gap-2">
                        {variants.map((item) => {
                            const selected = item.id === variant?.id;
                            return (
                                <button
                                    key={item.id}
                                    type="button"
                                    onClick={() => {
                                        setVariantId(item.id);
                                        setQuantity(1);
                                    }}
                                    aria-pressed={selected}
                                    className={`min-h-11 border px-3.5 text-sm font-semibold transition-colors ${
                                        selected ? 'border-denim bg-denim text-paper' : 'border-ink/25 hover:border-ink'
                                    }`}
                                >
                                    {item.size}
                                </button>
                            );
                        })}
                    </div>
                </fieldset>
            )}

            <div className="flex items-start gap-2 border border-ink/15 bg-linen/50 px-3.5 py-2.5 text-xs text-ink-soft">
                <MapPin className="mt-0.5 size-4 shrink-0 text-thread" aria-hidden />
                <span>
                    Entrega personal en <strong className="text-ink">{config.allowed_cities.join(', ')}</strong>.
                    {config.allow_on_delivery
                        ? ' Puedes pagar contra entrega (efectivo o QR al recibir) o por QR previo.'
                        : ' Pagas con QR o transferencia.'}
                </span>
            </div>

            {isOnOrderOnly ? (
                <div className="space-y-3">
                    {waConsult && (
                        <a href={waConsult} target="_blank" rel="noreferrer" className="btn btn-whatsapp min-h-12 w-full">
                            <MessageCircle className="size-5 shrink-0" aria-hidden />
                            Pedir para próxima campaña por WhatsApp
                        </a>
                    )}
                    <p className="text-sm text-ink-soft">
                        Este perfume se trae bajo pedido ({money(product.price)}). Escríbenos por WhatsApp para coordinar fecha de llegada en Cochabamba.
                    </p>
                </div>
            ) : (
                <div className="space-y-3">
                    <div className="flex flex-wrap items-stretch gap-2.5 sm:gap-3">
                        <div className="flex h-12 items-center border border-ink/25" role="group" aria-label="Cantidad">
                            <button
                                type="button"
                                className="h-full w-12 text-lg disabled:opacity-30"
                                onClick={() => setQuantity((count) => Math.max(1, count - 1))}
                                disabled={quantity <= 1 || available === 0}
                                aria-label="Una unidad menos"
                            >
                                −
                            </button>
                            <span className="w-9 text-center font-semibold tabular-nums" aria-live="polite">
                                {wanted}
                            </span>
                            <button
                                type="button"
                                className="h-full w-12 text-lg disabled:opacity-30"
                                onClick={() => setQuantity((count) => Math.min(Math.max(available, count), count + 1))}
                                disabled={available === 0 || quantity >= available}
                                aria-label="Una unidad más"
                            >
                                +
                            </button>
                        </div>

                        <button
                            type="button"
                            onClick={add}
                            disabled={!variant || available === 0}
                            className="btn btn-primary min-h-12 min-w-44 flex-1 px-4 sm:px-8"
                        >
                            {added ? (
                                <>
                                    <Check className="size-4 shrink-0" aria-hidden />
                                    {added}
                                </>
                            ) : (
                                <>
                                    <ShoppingBag className="size-4 shrink-0" aria-hidden />
                                    Agregar al carrito
                                </>
                            )}
                        </button>
                    </div>

                    <p className="text-xs text-ink-soft">
                        {available > 0
                            ? `${available} ${available === 1 ? 'unidad disponible' : 'unidades disponibles'} para entrega inmediata en ${config.allowed_cities[0] ?? 'Cochabamba'}.`
                            : 'Ya tienes todo el stock disponible de este perfume en tu carrito.'}
                    </p>
                </div>
            )}

            <div className="grid gap-2.5 sm:grid-cols-2">
                {product.can_negotiate && (
                    <button
                        type="button"
                        onClick={() => {
                            setShowOffer((open) => !open);
                            setOfferResult(null);
                            setOfferProblem(noProblem);
                        }}
                        className="btn btn-secondary min-h-12 w-full"
                    >
                        <BadgePercent className="size-4 shrink-0 text-thread" aria-hidden />
                        {showOffer ? 'Ocultar oferta' : 'Proponer otro precio'}
                    </button>
                )}

                {waConsult && !isOnOrderOnly && (
                    <a href={waConsult} target="_blank" rel="noreferrer" className="btn btn-secondary min-h-12 w-full">
                        <MessageCircle className="size-5 shrink-0 text-moss" aria-hidden />
                        Consultar por WhatsApp
                    </a>
                )}
            </div>

            {showOffer && (
                <div className="border border-thread/35 bg-linen/50 p-4 sm:p-5">
                    {offerResult ? (
                        offerResult.redeemable && offerResult.token ? (
                            <div className="space-y-3">
                                <p className="flex items-center gap-2 text-sm font-bold text-moss">
                                    <Check className="size-5 shrink-0" aria-hidden />
                                    ¡Oferta aceptada automáticamente!
                                </p>
                                <p className="text-sm text-ink-soft">
                                    Código <strong className="font-mono text-ink">{offerResult.code}</strong>: te reservamos{' '}
                                    {wanted}× {product.name} por{' '}
                                    <strong className="text-ink">{money(offerResult.agreed_total)}</strong> (en vez de{' '}
                                    <span className="line-through">{money(offerResult.original_total)}</span>).
                                </p>
                                <a
                                    href={`/perfumes/acuerdo/${encodeURIComponent(offerResult.token)}`}
                                    className="btn btn-primary w-full"
                                >
                                    Confirmar pedido a {money(offerResult.agreed_total)}
                                    <ArrowRight className="size-4" aria-hidden />
                                </a>
                            </div>
                        ) : (
                            <div className="space-y-3">
                                <p className="font-display text-lg font-bold text-ink">
                                    Propuesta enviada ({offerResult.code})
                                </p>
                                <p className="text-sm text-ink-soft">
                                    Recibimos tu propuesta de <strong className="text-ink">{money(offerResult.proposed_total)}</strong>. Como es una rebaja especial, la revisaremos personalmente para aprobarla o enviarte una contraoferta.
                                </p>
                                {offerPendingWa && (
                                    <a href={offerPendingWa} target="_blank" rel="noreferrer" className="btn btn-whatsapp w-full">
                                        <MessageCircle className="size-5 shrink-0" aria-hidden />
                                        Avisar por WhatsApp para agilizar
                                    </a>
                                )}
                            </div>
                        )
                    ) : (
                        <form onSubmit={(e) => void sendOffer(e)} className="space-y-3">
                            <div>
                                <p className="font-display text-lg font-bold">Proponer precio / pedir rebaja</p>
                                <p className="mt-0.5 text-xs text-ink-soft">
                                    Precio actual por {wanted} {wanted === 1 ? 'unidad' : 'unidades'}: {money(regularSubtotal)}. Si tu propuesta entra en el margen, se aprueba al instante; si buscas una rebaja mayor, llegamos a un acuerdo contigo.
                                </p>
                            </div>

                            {offerProblem.message && (
                                <p role="alert" className="bg-thread/10 px-3 py-2 text-xs font-semibold text-thread-dark">
                                    {offerProblem.message}
                                </p>
                            )}

                            <div className="grid gap-3 sm:grid-cols-2">
                                <label className="block">
                                    <span className="mb-1 block text-xs font-semibold">Tu precio propuesto total (Bs)</span>
                                    <input
                                        type="text"
                                        inputMode="decimal"
                                        className="input"
                                        required
                                        value={offerPrice}
                                        onChange={(e) => setOfferPrice(e.target.value)}
                                        placeholder={String(Math.max(1, Math.round(regularSubtotal * 0.85)))}
                                    />
                                    {offerProblem.fields.proposed_total && (
                                        <span className="mt-1 block text-xs font-semibold text-thread-dark">
                                            {offerProblem.fields.proposed_total}
                                        </span>
                                    )}
                                </label>
                                <label className="block">
                                    <span className="mb-1 block text-xs font-semibold">Tu WhatsApp (8 dígitos)</span>
                                    <input
                                        type="tel"
                                        inputMode="numeric"
                                        className="input"
                                        required
                                        value={offerPhone}
                                        onChange={(e) => setOfferPhone(e.target.value)}
                                        placeholder="70712345"
                                    />
                                    {offerProblem.fields.customer_phone && (
                                        <span className="mt-1 block text-xs font-semibold text-thread-dark">
                                            {offerProblem.fields.customer_phone}
                                        </span>
                                    )}
                                </label>
                            </div>

                            <label className="block">
                                <span className="mb-1 block text-xs font-semibold">Tu nombre</span>
                                <input
                                    type="text"
                                    className="input"
                                    required
                                    value={offerName}
                                    onChange={(e) => setOfferName(e.target.value)}
                                    placeholder="Ana Pérez"
                                />
                                {offerProblem.fields.customer_name && (
                                    <span className="mt-1 block text-xs font-semibold text-thread-dark">
                                        {offerProblem.fields.customer_name}
                                    </span>
                                )}
                            </label>

                            <label className="block">
                                <span className="mb-1 block text-xs font-semibold">Nota opcional</span>
                                <input
                                    type="text"
                                    className="input"
                                    maxLength={400}
                                    value={offerNote}
                                    onChange={(e) => setOfferNote(e.target.value)}
                                    placeholder="Ej: Pago en efectivo hoy en El Prado"
                                />
                            </label>

                            <button type="submit" disabled={sendingOffer} className="btn btn-denim w-full">
                                {sendingOffer ? (
                                    <>
                                        <LoaderCircle className="size-4 animate-spin" aria-hidden />
                                        Evaluando propuesta…
                                    </>
                                ) : (
                                    'Enviar propuesta'
                                )}
                            </button>
                        </form>
                    )}
                </div>
            )}

            <div aria-live="polite" role="status">
                {addedBanner && (
                    <div className="border border-moss/40 bg-moss/10 p-4">
                        <p className="flex items-center gap-2 text-sm font-semibold text-moss">
                            <Check className="size-4 shrink-0" aria-hidden />
                            {addedBanner}
                        </p>
                        <a href="/carrito" className="btn btn-denim mt-3 w-full">
                            Ir al carrito
                            <ArrowRight className="size-4 shrink-0" aria-hidden />
                        </a>
                    </div>
                )}
            </div>
        </div>
    );
}

function left(contents: Contents, variantId: number, stock: number): number {
    const inLines = contents.lines
        .filter((line) => line.variantId === variantId)
        .reduce((sum, line) => sum + line.quantity, 0);

    return Math.max(0, stock - inLines);
}
