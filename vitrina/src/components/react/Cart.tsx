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
                <a href="/productos" className="btn btn-primary mt-8">
                    Ver la tienda
                </a>
            </div>
        );
    }

    return (
        <div className="mx-auto grid max-w-6xl gap-10 px-6 py-12 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
            <section>
                <h1 className="font-display text-4xl font-extrabold tracking-tight">Tu carrito</h1>
                <ul className="mt-6 divide-y divide-ink/15 border-y border-ink/15">
                    {packs.map((pack) => (
                        <li key={pack.id} className="flex gap-4 py-5">
                            <Thumbnail image={asset(pack.image)} name={pack.name} kind={pack.kind} className="aspect-[3/4] w-24 shrink-0" />
                            <div className="min-w-0 flex-1">
                                <a href={`/productos/${pack.slug}`} className="font-display text-lg font-semibold underline-offset-4 hover:underline">
                                    {pack.name}
                                </a>
                                <p className="text-sm font-semibold text-denim-deep">
                                    {pack.label} surtida · {pack.units} prendas
                                </p>
                                <p className="text-sm text-ink-soft">
                                    {pack.sizes.map((size) => `${size.quantity} de la ${size.size}`).join(' · ')}
                                </p>
                                <button type="button" onClick={() => cart.removePack(pack.id)} className="btn btn-ghost mt-3 px-2 py-1.5 text-xs">
                                    <Trash2 className="size-4" aria-hidden />
                                    Quitar
                                </button>
                            </div>
                            <p className="shrink-0 font-semibold tabular-nums">{money(pack.price)}</p>
                        </li>
                    ))}
                    {lines.map((line) => (
                        <li key={line.variantId} className="flex gap-4 py-5">
                            <Thumbnail image={asset(line.image)} name={line.name} kind={line.kind} className="aspect-[3/4] w-24 shrink-0" />
                            <div className="min-w-0 flex-1">
                                <a href={`/productos/${line.slug}`} className="font-display text-lg font-semibold underline-offset-4 hover:underline">
                                    {line.name}
                                </a>
                                <p className="text-sm text-ink-soft">Talla {line.size} · {money(line.price)} c/u</p>
                                <div className="mt-3 flex flex-wrap items-center gap-3">
                                    <div className="flex h-10 items-center border border-ink/25" role="group" aria-label={`Cantidad de ${line.name} talla ${line.size}`}>
                                        <button type="button" className="h-full w-9 disabled:opacity-30" onClick={() => cart.setQuantity(line.variantId, line.quantity - 1)} disabled={line.quantity <= 1} aria-label="Una unidad menos">
                                            −
                                        </button>
                                        <span className="w-8 text-center text-sm font-semibold tabular-nums">{line.quantity}</span>
                                        <button type="button" className="h-full w-9 disabled:opacity-30" onClick={() => cart.setQuantity(line.variantId, line.quantity + 1)} aria-label="Una unidad más">
                                            +
                                        </button>
                                    </div>
                                    <button type="button" onClick={() => cart.remove(line.variantId)} className="btn btn-ghost px-2 py-1.5 text-xs">
                                        <Trash2 className="size-4" aria-hidden />
                                        Quitar
                                    </button>
                                </div>
                            </div>
                            <p className="shrink-0 font-semibold tabular-nums">{money(Number(line.price) * line.quantity)}</p>
                        </li>
                    ))}
                </ul>
                <button type="button" onClick={() => cart.clear()} className="btn btn-ghost mt-4 px-2 text-xs">
                    Vaciar carrito
                </button>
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
                <a href="/productos" className="btn btn-secondary mt-2 w-full">
                    Seguir comprando
                </a>
            </aside>
        </div>
    );
}
