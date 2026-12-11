import { useEffect, useRef, useState } from 'react';
import { Check, Package, ShoppingBag } from 'lucide-react';
import { cart, useCart, type Contents } from '../../lib/cart';
import { packs as askPacks } from '../../lib/client';
import { money } from '../../lib/format';
import type { Pack, Product } from '../../lib/types';

/** Picks a size and how many, then adds them to the cart. */
export default function AddToCart({ product }: { product: Product }) {
    const contents = useCart();
    const [options, setOptions] = useState<Pack[]>(product.packs);
    const [byPack, setByPack] = useState(false);
    const [size, setSize] = useState(() => product.variants.find((variant) => variant.stock > 0)?.size ?? '');
    const [quantity, setQuantity] = useState(1);
    const [units, setUnits] = useState(0);
    const [split, setSplit] = useState<Record<number, number>>({});
    const [added, setAdded] = useState('');
    const reset = useRef<number | undefined>(undefined);

    useEffect(() => () => window.clearTimeout(reset.current), []);

    // El mayoreo depende de quién mira: la cuenta viaja en una cookie que esta
    // página no puede leer, así que el navegador pregunta sus paquetes aparte.
    useEffect(() => {
        let wanted = true;

        askPacks(product.slug)
            .then((found) => wanted && setOptions(found.packs))
            .catch(() => undefined);

        return () => {
            wanted = false;
        };
    }, [product.slug]);

    const wholesale = options.length > 0;
    const pack = options.find((option) => option.units === units) ?? options[options.length - 1] ?? null;

    const variant = product.variants.find((item) => item.size === size);
    const available = variant ? left(contents, variant.id, variant.stock) : 0;
    const wanted = Math.min(quantity, Math.max(available, 1));

    const chosen = Object.values(split).reduce((sum, count) => sum + count, 0);
    const missing = (pack?.units ?? 0) - chosen;

    function announce(message: string) {
        setAdded(message);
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
                kind: product.category.slug,
                size: variant.size,
                price: product.price,
                image: product.images[0]?.url ?? null,
            },
            wanted,
        );

        announce('Agregado');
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
            sizes: product.variants
                .filter((item) => (split[item.id] ?? 0) > 0)
                .map((item) => ({ variantId: item.id, size: item.size, quantity: split[item.id] })),
        });

        setSplit({});
        announce(`${pack.label} agregada`);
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

            for (const item of product.variants) {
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
                        className={`flex-1 px-3 py-2.5 text-sm font-semibold ${byPack ? 'text-ink-soft' : 'bg-denim text-paper'}`}
                    >
                        Por unidad
                    </button>
                    <button
                        type="button"
                        onClick={() => setByPack(true)}
                        aria-pressed={byPack}
                        className={`flex flex-1 items-center justify-center gap-1.5 px-3 py-2.5 text-sm font-semibold ${byPack ? 'bg-denim text-paper' : 'text-ink-soft'}`}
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
                                        className={`border px-3 py-2.5 text-left text-sm font-semibold ${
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
                        <button type="button" onClick={spread} className="btn btn-secondary mt-2 h-10 px-3 text-xs">
                            Repartir parejo
                        </button>
                        <ul className="mt-3 divide-y divide-ink/10 border-y border-ink/10">
                            {product.variants.map((item) => {
                                const stock = left(contents, item.id, item.stock);
                                const count = split[item.id] ?? 0;

                                return (
                                    <li key={item.id} className="flex items-center gap-3 py-2.5">
                                        <span className="w-14 shrink-0 font-semibold">{item.size}</span>
                                        <span className="flex-1 text-xs text-ink-soft">
                                            {stock === 0 ? 'agotada' : `${stock} disponibles`}
                                        </span>
                                        <div className="flex h-10 items-center border border-ink/25" role="group" aria-label={`Cuántas de la talla ${item.size}`}>
                                            <button
                                                type="button"
                                                className="h-full w-9 disabled:opacity-30"
                                                onClick={() => setSplit({ ...split, [item.id]: count - 1 })}
                                                disabled={count === 0}
                                                aria-label={`Una menos de la talla ${item.size}`}
                                            >
                                                −
                                            </button>
                                            <span className="w-8 text-center text-sm font-semibold tabular-nums">{count}</span>
                                            <button
                                                type="button"
                                                className="h-full w-9 disabled:opacity-30"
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

                    <button type="button" onClick={addPack} disabled={missing !== 0} className="btn btn-primary h-12 w-full px-8">
                        {added ? (
                            <>
                                <Check className="size-4" aria-hidden />
                                {added}
                            </>
                        ) : (
                            <>
                                <Package className="size-4" aria-hidden />
                                Agregar {pack.label.toLocaleLowerCase()} · {money(pack.price)}
                            </>
                        )}
                    </button>

                    <p className="text-sm text-ink-soft">
                        {missing === 0
                            ? `Llevas ${pack.units} prendas surtidas por ${money(pack.price)}.`
                            : `Elige ${pack.units} prendas entre las tallas para cerrar ${pack.label.toLocaleLowerCase()}.`}
                    </p>
                </>
            ) : (
                <>
                    <fieldset>
                        <legend className="text-sm font-semibold">
                            Talla{' '}
                            {size && (
                                <span className="font-normal text-ink-soft">
                                    · {available > 0 ? `${available} disponible${available === 1 ? '' : 's'}` : 'agotada'}
                                </span>
                            )}
                        </legend>
                        <div className="mt-2 flex flex-wrap gap-2">
                            {product.variants.map((item) => {
                                const stock = left(contents, item.id, item.stock);
                                const selected = item.size === size;

                                return (
                                    <button
                                        key={item.id}
                                        type="button"
                                        onClick={() => {
                                            setSize(item.size);
                                            setQuantity(1);
                                        }}
                                        disabled={stock === 0}
                                        aria-pressed={selected}
                                        className={`flex h-12 min-w-12 items-center justify-center border px-3 text-sm font-semibold transition-colors disabled:cursor-not-allowed disabled:text-ink-soft/40 disabled:line-through ${
                                            selected ? 'border-denim bg-denim text-paper' : 'border-ink/25 hover:border-ink'
                                        }`}
                                    >
                                        {item.size}
                                    </button>
                                );
                            })}
                        </div>
                    </fieldset>

                    <div className="flex flex-wrap items-center gap-3">
                        <div className="flex h-12 items-center border border-ink/25" role="group" aria-label="Cantidad">
                            <button
                                type="button"
                                className="h-full w-11 text-lg disabled:opacity-30"
                                onClick={() => setQuantity((count) => Math.max(1, count - 1))}
                                disabled={quantity <= 1}
                                aria-label="Una unidad menos"
                            >
                                −
                            </button>
                            <span className="w-10 text-center font-semibold tabular-nums" aria-live="polite">
                                {quantity}
                            </span>
                            <button
                                type="button"
                                className="h-full w-11 text-lg disabled:opacity-30"
                                onClick={() => setQuantity((count) => Math.min(Math.max(available, count), count + 1))}
                                disabled={available > 0 && quantity >= available}
                                aria-label="Una unidad más"
                            >
                                +
                            </button>
                        </div>

                        <button type="button" onClick={add} disabled={!variant || available === 0} className="btn btn-primary h-12 flex-1 px-8">
                            {added ? (
                                <>
                                    <Check className="size-4" aria-hidden />
                                    {added}
                                </>
                            ) : (
                                <>
                                    <ShoppingBag className="size-4" aria-hidden />
                                    Agregar al carrito
                                </>
                            )}
                        </button>
                    </div>

                    <p className="text-sm text-ink-soft">
                        {variant
                            ? available > 0
                                ? `Llevas ${money(product.price)} por unidad talla ${variant.size}.`
                                : `Ya tienes en el carrito todo el stock de la talla ${variant.size}.`
                            : 'Elige una talla para continuar.'}
                    </p>
                </>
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
