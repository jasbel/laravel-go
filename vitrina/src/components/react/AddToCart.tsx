import { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { ArrowRight, Check, MessageCircle, Package, ShoppingBag } from 'lucide-react';
import { cart, useCart, type Contents } from '../../lib/cart';
import { packs as askPacks } from '../../lib/client';
import { compareSizes, money, whatsappLink } from '../../lib/format';
import type { Pack, Product } from '../../lib/types';

/** Picks a size and how many, adds them to the cart, or opens WhatsApp with the chosen garment details. */
export default function AddToCart({ product }: { product: Product }) {
    const contents = useCart();
    const variants = useMemo(() => [...product.variants].sort((a, b) => compareSizes(a.size, b.size)), [product.variants]);
    const isToy = product.section === 'toys';
    const isBazar = product.section === 'bazar';
    const isUnit = isToy || isBazar;
    // Un producto de unidad única se compra directo: no hay talla ni modelo que elegir.
    const single = isUnit && variants.length === 1 && variants[0].size === 'Único';
    // El vocabulario cambia con la sección: una prenda tiene tallas, un juguete o artículo de bazar tiene variantes/modelos.
    const word = {
        size: isUnit ? 'modelo' : 'talla',
        noun: isToy ? 'juguete' : isBazar ? 'producto' : 'prenda',
    };
    const [options, setOptions] = useState<Pack[]>(product.packs);
    const [byPack, setByPack] = useState(false);
    const [size, setSize] = useState(
        () => variants.find((variant) => variant.stock > 0)?.size ?? (product.on_order ? (variants[0]?.size ?? '') : ''),
    );
    const [quantity, setQuantity] = useState(1);
    const [units, setUnits] = useState(0);
    const [split, setSplit] = useState<Record<number, number>>({});
    const [added, setAdded] = useState('');
    const [addedBanner, setAddedBanner] = useState('');
    const [here, setHere] = useState('');
    const reset = useRef<number | undefined>(undefined);
    const actions = useRef<HTMLDivElement>(null);
    const [barShown, setBarShown] = useState(false);

    useEffect(() => () => window.clearTimeout(reset.current), []);
    useEffect(() => setHere(window.location.href), []);

    // El mayoreo depende de quién mira: la cuenta viaja en una cookie que esta
    // página no puede leer, así que el navegador pregunta sus paquetes aparte.
    // Los juguetes y Bazar USA no se venden por docena, así que ahí ni se pregunta.
    useEffect(() => {
        if (isUnit) {
            return;
        }
        let wanted = true;

        askPacks(product.slug)
            .then((found) => wanted && setOptions(found.packs))
            .catch(() => undefined);

        return () => {
            wanted = false;
        };
    }, [product.slug, isUnit]);

    // La barra fija sale solo mientras el botón de compra y el pie no se ven.
    useEffect(() => {
        const seen = new Map<Element, boolean>();
        const targets = [actions.current, document.querySelector('footer')].filter((item) => item !== null);
        const observer = new IntersectionObserver((entries) => {
            entries.forEach((entry) => seen.set(entry.target, entry.isIntersecting));
            setBarShown(![...seen.values()].some(Boolean));
        });

        targets.forEach((target) => observer.observe(target));

        return () => observer.disconnect();
    }, [byPack, size]);

    const wholesale = options.length > 0;
    const pack = options.find((option) => option.units === units) ?? options[options.length - 1] ?? null;

    const variant = variants.find((item) => item.size === size);
    const available = variant ? left(contents, variant.id, variant.stock) : 0;
    const isVariantOnOrder = Boolean(variant && variant.stock === 0 && product.on_order);
    const allInCart = Boolean(variant && variant.stock > 0 && available === 0);
    const wanted = isVariantOnOrder ? Math.max(1, quantity) : Math.min(quantity, Math.max(available, 1));

    const chosen = Object.values(split).reduce((sum, count) => sum + count, 0);
    const missing = (pack?.units ?? 0) - chosen;

    const linkSuffix = here ? ` (${here})` : '';
    /** Cómo se nombra la variante elegida en un mensaje: nada cuando es única. */
    const sizeText = variant && !single ? ` ${word.size} ${variant.size}` : '';

    const unitWhatsapp = (() => {
        if (isVariantOnOrder && variant) {
            const countText = `${wanted} ${wanted === 1 ? 'unidad' : 'unidades'}`;
            return whatsappLink(
                `Hola, quiero encargar «${product.name}»${sizeText} (${countText}, ${money(product.price)} c/u). ¿Para cuándo estaría listo?${linkSuffix}`,
            );
        }
        if (variant && available > 0) {
            const countText = `${wanted} ${wanted === 1 ? 'unidad' : 'unidades'}`;
            return whatsappLink(
                `Hola, quiero consultar por «${product.name}»${sizeText} (${countText}, ${money(product.price)} c/u).${linkSuffix}`,
            );
        }
        if (!product.in_stock && product.on_order) {
            return whatsappLink(
                isUnit
                    ? `Hola, quiero encargar «${product.name}» (${money(product.price)}). ¿Cuándo estaría disponible?${linkSuffix}`
                    : `Hola, quiero encargar «${product.name}» (${money(product.price)}). ¿Qué tallas se pueden confeccionar y en cuánto tiempo?${linkSuffix}`,
            );
        }
        if (!product.in_stock) {
            return whatsappLink(
                `Hola, vi que «${product.name}» está ${isUnit ? 'agotado' : 'agotada'}. ¿Volverá a estar disponible?${linkSuffix}`,
            );
        }

        return whatsappLink(`Hola, tengo una consulta sobre «${product.name}» (${money(product.price)}).${linkSuffix}`);
    })();

    const packWhatsapp = (() => {
        if (!pack) {
            return null;
        }
        const pickedSizes = variants
            .filter((item) => (split[item.id] ?? 0) > 0)
            .map((item) => `${split[item.id]} de ${item.size}`);
        const detail = pickedSizes.length > 0 ? ` — tallas: ${pickedSizes.join(', ')}` : '';

        return whatsappLink(
            `Hola, quiero consultar por «${product.name}» al por mayor: ${pack.label} (${pack.units} prendas, ${money(pack.price)})${detail}.${linkSuffix}`,
        );
    })();

    function announce(buttonMessage: string, detailMessage: string) {
        setAdded(buttonMessage);
        setAddedBanner(detailMessage);
        window.clearTimeout(reset.current);
        reset.current = window.setTimeout(() => setAdded(''), 2500);
    }

    function add() {
        if (!variant || available === 0) {
            return;
        }

        cart.add(
            {
                variantId: variant.id,
                productId: product.id,
                slug: product.slug,
                name: product.name,
                section: product.section,
                kind: product.category.slug,
                size: single ? '' : variant.size,
                price: product.price,
                image: product.images[0]?.url ?? null,
                stock: variant.stock,
            },
            wanted,
        );

        const unitsText = wanted === 1 ? '1 unidad' : `${wanted} unidades`;
        announce(
            'Agregado',
            single ? `Agregaste ${unitsText} al carrito.` : `Agregaste ${unitsText} ${word.size} ${variant.size} al carrito.`,
        );
    }

    function addPack() {
        if (pack === null || missing !== 0) {
            return;
        }

        cart.addPack({
            productId: product.id,
            slug: product.slug,
            name: product.name,
            kind: product.category.slug,
            image: product.images[0]?.url ?? null,
            units: pack.units,
            label: pack.label,
            price: pack.price,
            sizes: variants
                .filter((item) => (split[item.id] ?? 0) > 0)
                .map((item) => ({ variantId: item.id, size: item.size, quantity: split[item.id] })),
        });

        setSplit({});
        announce(`${pack.label} agregada`, `Agregaste ${pack.label.toLocaleLowerCase()} (${pack.units} prendas) al carrito.`);
    }

    /** Reparte las unidades del paquete entre las tallas que tienen stock, de a una. */
    function spread() {
        if (pack === null) {
            return;
        }

        const even: Record<number, number> = {};
        let placed = 0;

        while (placed < pack.units) {
            const before = placed;

            for (const item of variants) {
                if (placed === pack.units) {
                    break;
                }
                if ((even[item.id] ?? 0) < left(contents, item.id, item.stock)) {
                    even[item.id] = (even[item.id] ?? 0) + 1;
                    placed += 1;
                }
            }

            if (placed === before) {
                break;
            }
        }

        setSplit(even);
    }

    return (
        <div className="space-y-5">
            {wholesale && (
                <div className="flex border border-ink/25" role="group" aria-label="Cómo comprar">
                    <button
                        type="button"
                        onClick={() => setByPack(false)}
                        aria-pressed={!byPack}
                        className={`min-h-12 flex-1 px-3 py-2.5 text-sm font-semibold ${byPack ? 'text-ink-soft' : 'bg-denim text-paper'}`}
                    >
                        Por unidad
                    </button>
                    <button
                        type="button"
                        onClick={() => setByPack(true)}
                        aria-pressed={byPack}
                        className={`flex min-h-12 flex-1 items-center justify-center gap-1.5 px-3 py-2.5 text-sm font-semibold ${byPack ? 'bg-denim text-paper' : 'text-ink-soft'}`}
                    >
                        <Package className="size-4" aria-hidden />
                        Por docena
                    </button>
                </div>
            )}

            {byPack && pack !== null ? (
                <>
                    <fieldset>
                        <legend className="text-sm font-semibold">¿Cuánto llevas?</legend>
                        <div className="mt-2 grid gap-2 sm:grid-cols-3">
                            {options.map((option) => {
                                const selected = option.units === pack?.units;

                                return (
                                    <button
                                        key={option.units}
                                        type="button"
                                        onClick={() => {
                                            setUnits(option.units);
                                            setSplit({});
                                        }}
                                        aria-pressed={selected}
                                        className={`min-h-14 border px-3 py-2.5 text-left text-sm font-semibold ${
                                            selected ? 'border-denim bg-denim text-paper' : 'border-ink/25 hover:border-ink'
                                        }`}
                                    >
                                        {option.label}
                                        <span className={`block text-xs font-normal ${selected ? 'text-paper/80' : 'text-ink-soft'}`}>
                                            {option.units} prendas · {money(option.price)}
                                        </span>
                                    </button>
                                );
                            })}
                        </div>
                    </fieldset>

                    <fieldset>
                        <legend className="text-sm font-semibold">
                            Reparte las tallas{' '}
                            <span className="font-normal text-ink-soft">
                                ·{' '}
                                {missing > 0
                                    ? `faltan ${missing}`
                                    : missing < 0
                                      ? `sobran ${-missing}`
                                      : `${pack.units} de ${pack.units}, listo`}
                            </span>
                        </legend>
                        <button type="button" onClick={spread} className="btn btn-secondary mt-2 min-h-11 px-4 text-sm">
                            Repartir parejo
                        </button>
                        <ul className="mt-3 divide-y divide-ink/10 border-y border-ink/10">
                            {variants.map((item) => {
                                const stock = left(contents, item.id, item.stock);
                                const count = split[item.id] ?? 0;

                                return (
                                    <li key={item.id} className="flex items-center gap-3 py-2.5">
                                        <span className="w-12 shrink-0 font-semibold">{item.size}</span>
                                        <span className="flex-1 text-xs text-ink-soft">
                                            {stock === 0 ? (product.on_order ? 'por encargo' : 'agotada') : `${stock} disponibles`}
                                        </span>
                                        <div className="flex h-12 items-center border border-ink/25" role="group" aria-label={`Cuántas de la talla ${item.size}`}>
                                            <button
                                                type="button"
                                                className="h-full w-12 text-lg disabled:opacity-30"
                                                onClick={() => setSplit({ ...split, [item.id]: count - 1 })}
                                                disabled={count === 0}
                                                aria-label={`Una menos de la talla ${item.size}`}
                                            >
                                                −
                                            </button>
                                            <span className="w-8 text-center text-sm font-semibold tabular-nums">{count}</span>
                                            <button
                                                type="button"
                                                className="h-full w-12 text-lg disabled:opacity-30"
                                                onClick={() => setSplit({ ...split, [item.id]: count + 1 })}
                                                disabled={count >= stock || chosen >= pack.units}
                                                aria-label={`Una más de la talla ${item.size}`}
                                            >
                                                +
                                            </button>
                                        </div>
                                    </li>
                                );
                            })}
                        </ul>
                    </fieldset>

                    <div className="space-y-3">
                        <button type="button" onClick={addPack} disabled={missing !== 0} className="btn btn-primary min-h-12 w-full px-6">
                            {added ? (
                                <>
                                    <Check className="size-4 shrink-0" aria-hidden />
                                    {added}
                                </>
                            ) : (
                                <>
                                    <Package className="size-4 shrink-0" aria-hidden />
                                    Agregar {pack.label.toLocaleLowerCase()} · {money(pack.price)}
                                </>
                            )}
                        </button>

                        {packWhatsapp && (
                            <a href={packWhatsapp} target="_blank" rel="noreferrer" className="btn btn-secondary min-h-12 w-full">
                                <MessageCircle className="size-5 shrink-0 text-moss" aria-hidden />
                                Consultar {pack.label.toLocaleLowerCase()} por WhatsApp
                            </a>
                        )}
                    </div>

                    <p className="text-sm text-ink-soft">
                        {missing === 0
                            ? `Llevas ${pack.units} prendas surtidas por ${money(pack.price)}.`
                            : `Elige ${pack.units} prendas entre las tallas para cerrar ${pack.label.toLocaleLowerCase()}.`}
                    </p>
                </>
            ) : (
                <>
                    {!single && (
                        <fieldset>
                            <legend className="text-sm font-semibold">
                                {isUnit ? 'Modelo' : 'Talla'}{' '}
                                {size && (
                                    <span className="font-normal text-ink-soft">
                                        ·{' '}
                                        {available > 0
                                            ? `${available} disponible${available === 1 ? '' : 's'}`
                                            : isVariantOnOrder
                                              ? 'por encargo'
                                              : 'agotada'}
                                    </span>
                                )}
                            </legend>
                            <div className="mt-2 flex flex-wrap gap-2">
                                {variants.map((item) => {
                                    const stock = left(contents, item.id, item.stock);
                                    const orderable = stock === 0 && item.stock === 0 && product.on_order;
                                    const selected = item.size === size;

                                    return (
                                        <button
                                            key={item.id}
                                            type="button"
                                            onClick={() => {
                                                setSize(item.size);
                                                setQuantity(1);
                                            }}
                                            disabled={stock === 0 && !orderable}
                                            aria-pressed={selected}
                                            className={`flex h-12 min-w-12 items-center justify-center border px-3 text-sm font-semibold transition-colors disabled:cursor-not-allowed disabled:text-ink-soft/45 disabled:line-through ${
                                                selected
                                                    ? orderable
                                                        ? 'border-ochre bg-ochre text-paper'
                                                        : 'border-denim bg-denim text-paper'
                                                    : orderable
                                                      ? 'border-dashed border-ochre/70 text-ink hover:border-ochre hover:bg-ochre/10'
                                                      : 'border-ink/25 hover:border-ink'
                                            }`}
                                        >
                                            {item.size}
                                        </button>
                                    );
                                })}
                            </div>
                            {product.in_stock && product.on_order && variants.some((v) => v.stock === 0) && (
                                <p className="mt-2 text-xs text-ink-soft">
                                    {isUnit
                                        ? 'Los modelos con borde punteado se consiguen por encargo.'
                                        : 'Las tallas con borde punteado se confeccionan por encargo.'}
                                </p>
                            )}
                        </fieldset>
                    )}

                    {isVariantOnOrder ? (
                        <div className="space-y-3">
                            <div className="flex flex-wrap items-center gap-3">
                                <div className="flex h-12 items-center border border-ink/25" role="group" aria-label="Cantidad a encargar">
                                    <button
                                        type="button"
                                        className="h-full w-12 text-lg disabled:opacity-30"
                                        onClick={() => setQuantity((count) => Math.max(1, count - 1))}
                                        disabled={quantity <= 1}
                                        aria-label="Una unidad menos"
                                    >
                                        −
                                    </button>
                                    <span className="w-10 text-center font-semibold tabular-nums" aria-live="polite">
                                        {wanted}
                                    </span>
                                    <button
                                        type="button"
                                        className="h-full w-12 text-lg disabled:opacity-30"
                                        onClick={() => setQuantity((count) => Math.min(99, count + 1))}
                                        disabled={quantity >= 99}
                                        aria-label="Una unidad más"
                                    >
                                        +
                                    </button>
                                </div>

                                {unitWhatsapp ? (
                                    <a href={unitWhatsapp} target="_blank" rel="noreferrer" className="btn btn-whatsapp min-h-12 flex-1 px-4 sm:px-6">
                                        <MessageCircle className="size-5 shrink-0" aria-hidden />
                                        Encargar por WhatsApp
                                    </a>
                                ) : (
                                    <span className="btn btn-secondary min-h-12 flex-1 cursor-default px-4 opacity-75 sm:px-6">
                                        Disponible por encargo
                                    </span>
                                )}
                            </div>
                            <p className="text-sm text-ink-soft">
                                {single ? (
                                    <>
                                        Lo conseguimos por encargo ({money(product.price)} c/u). Escríbenos por WhatsApp y
                                        te confirmamos el tiempo de entrega.
                                    </>
                                ) : (
                                    <>
                                        {isUnit ? 'Conseguimos el modelo' : 'Confeccionamos la talla'}{' '}
                                        <strong className="text-ink">{variant?.size}</strong> a pedido ({money(product.price)} c/u).
                                        Escríbenos por WhatsApp y te confirmamos el tiempo de entrega.
                                    </>
                                )}
                            </p>
                        </div>
                    ) : (
                        <>
                            <div ref={actions} className="flex flex-wrap items-stretch gap-2.5 sm:gap-3">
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

                            {unitWhatsapp && (
                                <a
                                    href={unitWhatsapp}
                                    target="_blank"
                                    rel="noreferrer"
                                    className={`btn min-h-12 w-full ${!product.in_stock ? 'btn-whatsapp' : 'btn-secondary'}`}
                                >
                                    <MessageCircle className={`size-5 shrink-0 ${!product.in_stock ? '' : 'text-moss'}`} aria-hidden />
                                    {!product.in_stock ? 'Consultar disponibilidad por WhatsApp' : 'Consultar por WhatsApp'}
                                </a>
                            )}

                            <p className="text-sm text-ink-soft">
                                {variant ? (
                                    available > 0 ? (
                                        single ? (
                                            `Llevas ${money(product.price)} por unidad.`
                                        ) : (
                                            `Llevas ${money(product.price)} por unidad ${word.size} ${variant.size}.`
                                        )
                                    ) : allInCart ? (
                                        <>
                                            {single
                                                ? 'Ya tienes en el carrito todo el stock disponible. '
                                                : `Ya tienes en el carrito todo el stock de ${isUnit ? 'este modelo' : 'la talla'} ${variant.size}. `}
                                            <a href="/carrito" className="inline-flex min-h-11 items-center font-semibold text-thread-dark underline underline-offset-4">
                                                Ver carrito
                                            </a>
                                        </>
                                    ) : (
                                        single
                                            ? 'Está agotado por el momento.'
                                            : isUnit
                                              ? 'Este modelo está agotado por el momento.'
                                              : 'Esta talla está agotada por el momento.'
                                    )
                                ) : !product.in_stock ? (
                                    `Este ${word.noun} está ${isUnit ? 'agotado' : 'agotada'} por el momento.`
                                ) : (
                                    `Elige ${isUnit ? 'un modelo' : 'una talla'} para continuar.`
                                )}
                            </p>
                        </>
                    )}
                </>
            )}

            <div aria-live="polite" role="status">
                {addedBanner && (
                    <div className="border border-moss/40 bg-moss/10 p-4">
                        <p className="flex items-center gap-2 text-sm font-semibold text-moss">
                            <Check className="size-4 shrink-0" aria-hidden />
                            {addedBanner}
                        </p>
                        <a href="/carrito" className="btn btn-denim mt-3 w-full">
                            Ir al carrito y pagar
                            <ArrowRight className="size-4 shrink-0" aria-hidden />
                        </a>
                    </div>
                )}
            </div>

            {barShown &&
                !byPack &&
                !isVariantOnOrder &&
                (available > 0 || added) &&
                createPortal(
                    <div className="fixed inset-x-0 bottom-[calc(3.5rem+1px+env(safe-area-inset-bottom))] z-30 flex items-center gap-3 border-t border-ink/15 bg-paper px-4 py-2 md:hidden">
                        <p className="shrink-0 leading-tight">
                            <span className="block font-display text-lg font-bold tabular-nums">{money(product.price)}</span>
                            {!single && (
                                <span className="block text-xs text-ink-soft">
                                    {isUnit ? 'Modelo' : 'Talla'} {size}
                                </span>
                            )}
                        </p>
                        {addedBanner && (
                            <a href="/carrito" className="btn btn-secondary min-h-12 shrink-0 px-3 text-sm">
                                Ver carrito
                            </a>
                        )}
                        <button type="button" onClick={add} disabled={available === 0} className="btn btn-primary min-h-12 flex-1 px-3">
                            {added ? <Check className="size-4 shrink-0" aria-hidden /> : <ShoppingBag className="size-4 shrink-0" aria-hidden />}
                            {added || 'Agregar al carrito'}
                        </button>
                    </div>,
                    document.body,
                )}
        </div>
    );
}

/** Lo que queda de una talla descontando lo que ya está en el carrito, suelto o en paquetes. */
function left(contents: Contents, variantId: number, stock: number): number {
    const inLines = contents.lines
        .filter((line) => line.variantId === variantId)
        .reduce((sum, line) => sum + line.quantity, 0);
    const inPacks = contents.packs
        .flatMap((pack) => pack.sizes)
        .filter((size) => size.variantId === variantId)
        .reduce((sum, size) => sum + size.quantity, 0);

    return Math.max(0, stock - inLines - inPacks);
}
