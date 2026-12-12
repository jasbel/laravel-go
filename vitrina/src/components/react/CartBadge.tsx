import { units, useCart } from '../../lib/cart';

type Props = {
    variant?: 'header' | 'mobile';
};

/** The number of units in the cart, as a small bubble on the cart link. */
export default function CartBadge({ variant = 'header' }: Props) {
    const count = units(useCart());

    if (variant === 'mobile') {
        if (count === 0) {
            return null;
        }

        return (
            <span className="absolute -top-1.5 -right-2.5 flex min-w-4.5 items-center justify-center rounded-full bg-thread px-1 font-display text-[10px] leading-4 font-bold text-paper tabular-nums">
                {count > 99 ? '99+' : count}
            </span>
        );
    }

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
