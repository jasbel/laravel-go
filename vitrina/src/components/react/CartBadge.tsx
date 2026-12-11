import { units, useCart } from '../../lib/cart';

/** The number of units in the cart, as a small bubble on the cart link. */
export default function CartBadge() {
    const count = units(useCart());

    if (count === 0) {
        return <span className="hidden sm:inline">Carrito</span>;
    }

    return (
        <>
            <span className="hidden sm:inline">Carrito</span>
            <span className="flex size-5 items-center justify-center rounded-full bg-thread font-display text-xs font-bold text-paper tabular-nums">
                {count}
            </span>
        </>
    );
}
