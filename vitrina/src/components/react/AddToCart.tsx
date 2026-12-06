import { useEffect, useRef, useState } from 'react';
import { Check, ShoppingBag } from 'lucide-react';
import { cart, useCart } from '../../lib/cart';
import { money } from '../../lib/format';
import type { Product } from '../../lib/types';

/** Picks a size and how many, then adds them to the cart. */
export default function AddToCart({ product }: { product: Product }) {
    const lines = useCart();
    const [size, setSize] = useState(() => product.variants.find((variant) => variant.stock > 0)?.size ?? '');
    const [quantity, setQuantity] = useState(1);
    const [added, setAdded] = useState(false);
    const reset = useRef<number | undefined>(undefined);

    useEffect(() => () => window.clearTimeout(reset.current), []);

    const variant = product.variants.find((item) => item.size === size);
    const inCart = lines.filter((line) => line.variantId === variant?.id).reduce((sum, line) => sum + line.quantity, 0);
    const available = variant ? Math.max(0, variant.stock - inCart) : 0;
    const wanted = Math.min(quantity, Math.max(available, 1));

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

        setAdded(true);
        window.clearTimeout(reset.current);
        reset.current = window.setTimeout(() => setAdded(false), 2000);
    }

    return (
        <div className="space-y-5">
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
                        const taken = lines.filter((line) => line.variantId === item.id).reduce((sum, line) => sum + line.quantity, 0);
                        const left = item.stock - taken;
                        const selected = item.size === size;

                        return (
                            <button
                                key={item.id}
                                type="button"
                                onClick={() => {
                                    setSize(item.size);
                                    setQuantity(1);
                                }}
                                disabled={left === 0}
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
                            Agregado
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
        </div>
    );
}
