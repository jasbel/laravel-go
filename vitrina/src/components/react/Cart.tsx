import { useEffect, useState } from 'react';
import { ArrowRight, ShoppingBag, Trash2 } from 'lucide-react';
import { cart, isEmpty, total, units, useCart } from '../../lib/cart';
import Thumbnail from './Thumbnail';
import { asset, money } from '../../lib/format';

/** The cart page. It waits for the browser's storage before showing anything. */
export default function Cart() {
    const contents = useCart();
    const { lines, packs } = contents;
    const [mounted, setMounted] = useState(false);
    const [confirmClear, setConfirmClear] = useState(false);

    useEffect(() => setMounted(true), []);

    if (!mounted) {
        return <p className="px-6 py-24 text-center text-ink-soft">Leyendo tu carrito…</p>;
    }

    if (isEmpty(contents)) {
        return (
            <div className="mx-auto max-w-xl px-6 py-24 text-center">
                <ShoppingBag className="mx-auto size-10 text-thread" aria-hidden />
                <h1 className="mt-4 font-display text-4xl font-extrabold tracking-tight">Tu carrito está vacío</h1>
                <p className="mt-3 text-ink-soft">Elige una camisa o una polera y vuelve aquí para pagarla con QR.</p>
                <a href="/productos" className="btn btn-primary mt-8 w-full sm:w-auto">
                    Ver la tienda
                </a>
            </div>
        );
    }

    return (
        <div className="mx-auto grid max-w-6xl gap-8 px-4 py-8 sm:px-6 sm:py-12 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:gap-10">
            <section className="min-w-0">
                <h1 className="font-display text-3xl font-extrabold tracking-tight sm:text-4xl">Tu carrito</h1>
                <ul className="mt-5 divide-y divide-ink/15 border-y border-ink/15 sm:mt-6">
                    {packs.map((pack) => (
                        <li key={pack.id} className="flex items-start gap-3.5 py-5 sm:gap-4">
                            <Thumbnail image={asset(pack.image)} name={pack.name} kind={pack.kind} className="aspect-[3/4] w-24 shrink-0 self-start" />
                            <div className="min-w-0 flex-1">
                                <div className="flex items-start justify-between gap-2">
                                    <a href={`/productos/${pack.slug}`} className="font-display text-lg leading-snug font-semibold underline-offset-4 hover:underline">
                                        {pack.name}
                                    </a>
                                    <p className="shrink-0 font-semibold whitespace-nowrap tabular-nums">{money(pack.price)}</p>
                                </div>
                                <p className="mt-1 text-sm font-semibold text-denim-deep">
                                    {pack.label} surtida · {pack.units} prendas
                                </p>
                                <p className="text-sm text-ink-soft">
                                    {pack.sizes.map((size) => `${size.quantity} de la ${size.size}`).join(' · ')}
                                </p>
                                <button type="button" onClick={() => cart.removePack(pack.id)} className="btn btn-ghost mt-3 min-h-11 px-2.5 py-1.5 text-sm">
                                    <Trash2 className="size-4" aria-hidden />
                                    Quitar
                                </button>
                            </div>
                        </li>
                    ))}
                    {lines.map((line) => {
                        const atMax = line.stock !== undefined && line.quantity >= line.stock;

                        return (
                            <li key={line.variantId} className="flex items-start gap-3.5 py-5 sm:gap-4">
                                <Thumbnail image={asset(line.image)} name={line.name} kind={line.kind} className="aspect-[3/4] w-24 shrink-0 self-start" />
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-start justify-between gap-2">
                                        <a href={`/productos/${line.slug}`} className="font-display text-lg leading-snug font-semibold underline-offset-4 hover:underline">
                                            {line.name}
                                        </a>
                                        <p className="shrink-0 font-semibold whitespace-nowrap tabular-nums">{money(Number(line.price) * line.quantity)}</p>
                                    </div>
                                    <p className="mt-0.5 text-sm text-ink-soft">Talla {line.size} · {money(line.price)} c/u</p>
                                    <div className="mt-3 flex flex-wrap items-center gap-2.5">
                                        <div className="flex h-12 items-center border border-ink/25" role="group" aria-label={`Cantidad de ${line.name} talla ${line.size}`}>
                                            <button
                                                type="button"
                                                className="h-full w-12 text-lg disabled:opacity-30"
                                                onClick={() => cart.setQuantity(line.variantId, line.quantity - 1)}
                                                disabled={line.quantity <= 1}
                                                aria-label="Una unidad menos"
                                            >
                                                −
                                            </button>
                                            <span className="w-8 text-center text-sm font-semibold tabular-nums">{line.quantity}</span>
                                            <button
                                                type="button"
                                                className="h-full w-12 text-lg disabled:opacity-30"
                                                onClick={() => cart.setQuantity(line.variantId, line.quantity + 1)}
                                                disabled={atMax}
                                                aria-label="Una unidad más"
                                            >
                                                +
                                            </button>
                                        </div>
                                        <button type="button" onClick={() => cart.remove(line.variantId)} className="btn btn-ghost min-h-11 px-2.5 py-1.5 text-sm">
                                            <Trash2 className="size-4" aria-hidden />
                                            Quitar
                                        </button>
                                    </div>
                                    {atMax && <p className="mt-1.5 text-xs text-ink-soft">Máximo disponible en talla {line.size}.</p>}
                                </div>
                            </li>
                        );
                    })}
                </ul>
                <div className="mt-4">
                    {confirmClear ? (
                        <div className="flex flex-wrap items-center gap-2 border border-thread/30 bg-thread/8 px-3.5 py-2.5">
                            <span className="text-sm font-semibold text-thread-dark">¿Vaciar todo el carrito?</span>
                            <button
                                type="button"
                                onClick={() => {
                                    cart.clear();
                                    setConfirmClear(false);
                                }}
                                className="btn btn-primary min-h-11 px-4 py-1.5 text-sm"
                            >
                                Sí, vaciar
                            </button>
                            <button
                                type="button"
                                onClick={() => setConfirmClear(false)}
                                className="btn btn-secondary min-h-11 px-4 py-1.5 text-sm"
                            >
                                Cancelar
                            </button>
                        </div>
                    ) : (
                        <button type="button" onClick={() => setConfirmClear(true)} className="btn btn-ghost min-h-11 px-2.5 text-sm">
                            Vaciar carrito
                        </button>
                    )}
                </div>
            </section>

            <aside className="seam self-start pt-6 lg:sticky lg:top-28">
                <h2 className="font-display text-2xl font-bold">Resumen</h2>
                <dl className="mt-4 space-y-2 text-sm">
                    <div className="flex justify-between">
                        <dt className="text-ink-soft">Artículos</dt>
                        <dd className="tabular-nums">{units(contents)}</dd>
                    </div>
                    <div className="flex items-baseline justify-between border-t border-ink/15 pt-3">
                        <dt className="font-display text-lg font-bold">Total</dt>
                        <dd className="font-display text-2xl font-extrabold tabular-nums">{money(total(contents))}</dd>
                    </div>
                </dl>
                <a href="/checkout" className="btn btn-primary mt-6 w-full">
                    Pagar con QR
                    <ArrowRight className="size-4" aria-hidden />
                </a>
                <a href="/productos" className="btn btn-secondary mt-2.5 w-full">
                    Seguir comprando
                </a>
            </aside>
        </div>
    );
}
