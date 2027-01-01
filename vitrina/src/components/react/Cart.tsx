import { useEffect, useState } from 'react';
import { ArrowRight, MapPin, ShoppingBag, Sparkles, Tag, Trash2 } from 'lucide-react';
import {
    apparelLines,
    apparelTotal,
    apparelUnits,
    cart,
    isEmpty,
    perfumeLines,
    perfumeTotal,
    perfumeUnits,
    useCart,
} from '../../lib/cart';
import Thumbnail from './Thumbnail';
import { asset, lineDetail, money, productPath } from '../../lib/format';

/** Un solo carrito para toda la tienda, agrupado por sección cuando hay prendas y perfumes. */
export default function Cart({ perfumesOnly = false, brand = false }: { perfumesOnly?: boolean; brand?: boolean }) {
    const contents = useCart();
    const { packs } = contents;
    const clothing = apparelLines(contents);
    const perfumes = perfumeLines(contents);
    const hasClothing = clothing.length > 0 || packs.length > 0;
    const hasPerfumes = perfumes.length > 0;
    // La ropa, los juguetes y Bazar USA van juntos al mismo checkout; solo cambia cómo se les nombra.
    const hasToys = clothing.some((line) => line.section === 'toys');
    const hasBazar = clothing.some((line) => line.section === 'bazar');
    const hasApparel = clothing.some((line) => (line.section ?? 'apparel') === 'apparel') || packs.length > 0;
    const sectionCount = Number(hasApparel) + Number(hasToys) + Number(hasBazar);
    const storeLabel =
        sectionCount > 1 ? 'tienda' : hasBazar ? 'Bazar USA' : hasToys ? 'juguetes' : 'prendas';
    const continueHref = hasApparel ? '/productos' : hasBazar ? '/bazar' : '/juguetes';

    const [mounted, setMounted] = useState(false);
    const [confirmClear, setConfirmClear] = useState(false);
    const [agreementCode, setAgreementCode] = useState('');

    useEffect(() => setMounted(true), []);

    if (!mounted) {
        return <p className="px-6 py-24 text-center text-ink-soft">Leyendo tu carrito…</p>;
    }

    if (isEmpty(contents)) {
        return (
            <div className="mx-auto max-w-xl px-6 py-24 text-center">
                <ShoppingBag className="mx-auto size-10 text-thread" aria-hidden />
                <h1 className="mt-4 font-display text-4xl font-extrabold tracking-tight">Tu carrito está vacío</h1>
                <p className="mt-3 text-ink-soft">Elige {perfumesOnly ? 'tus perfumes' : brand ? 'tus prendas' : 'prendas o perfumes'} y vuelve aquí para confirmar tu pedido.</p>
                <div className="mt-8 flex flex-wrap justify-center gap-3">
                    {!perfumesOnly && (
                        <a href="/productos" className="btn btn-primary w-full sm:w-auto">
                            Ver prendas
                        </a>
                    )}
                    {!brand && (
                        <a href="/perfumes" className="btn btn-secondary w-full sm:w-auto">
                            <Sparkles className="size-4 text-thread" aria-hidden />
                            Ver perfumes
                        </a>
                    )}
                </div>
            </div>
        );
    }

    const perfumeCheckoutHref = agreementCode.trim()
        ? `/checkout?seccion=perfumes&acuerdo=${encodeURIComponent(agreementCode.trim().toUpperCase())}`
        : '/checkout?seccion=perfumes';

    return (
        <div className="mx-auto max-w-6xl space-y-12 px-4 py-8 sm:px-6 sm:py-12">
            <div>
                <h1 className="font-display text-3xl font-extrabold tracking-tight sm:text-4xl">Tu carrito</h1>
                {hasClothing && hasPerfumes && (
                    <p className="mt-2 max-w-2xl text-sm text-ink-soft">
                        Tienes productos de secciones distintas: ropa, juguetes y Bazar USA se envían a todo el país, y los perfumes se entregan en persona en Cochabamba. Confirmas cada sección por separado sin perder la otra.
                    </p>
                )}
            </div>

            {hasPerfumes && (
                <div className="grid gap-8 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:gap-10">
                    <section className="min-w-0">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="flex items-center gap-2 font-display text-2xl font-bold">
                                <Sparkles className="size-5 text-thread" aria-hidden />
                                Perfumes
                            </h2>
                            <span className="inline-flex items-center gap-1 text-xs font-semibold text-ink-soft">
                                <MapPin className="size-3.5 text-thread" aria-hidden />
                                Entrega personal en Cochabamba
                            </span>
                        </div>
                        <ul className="mt-4 divide-y divide-ink/15 border-y border-ink/15">
                            {perfumes.map((line) => {
                                const atMax = line.stock !== undefined && line.quantity >= line.stock;

                                return (
                                    <li key={line.variantId} className="flex items-start gap-3.5 py-5 sm:gap-4">
                                        <Thumbnail
                                            image={asset(line.image)}
                                            name={line.name}
                                            kind={line.kind}
                                            section="perfumes"
                                            className="aspect-[3/4] w-24 shrink-0 self-start"
                                        />
                                        <div className="min-w-0 flex-1">
                                            <div className="flex items-start justify-between gap-2">
                                                <a
                                                    href={`/perfumes/${line.slug}`}
                                                    className="font-display text-lg leading-snug font-semibold underline-offset-4 hover:underline"
                                                >
                                                    {line.name}
                                                </a>
                                                <p className="shrink-0 font-semibold whitespace-nowrap tabular-nums">
                                                    {money(Number(line.price) * line.quantity)}
                                                </p>
                                            </div>
                                            <p className="mt-0.5 text-sm text-ink-soft">
                                                {[line.brand, line.size].filter(Boolean).join(' · ')} · {money(line.price)} c/u
                                            </p>
                                            <div className="mt-3 flex flex-wrap items-center gap-2.5">
                                                <div
                                                    className="flex h-12 items-center border border-ink/25"
                                                    role="group"
                                                    aria-label={`Cantidad de ${line.name}`}
                                                >
                                                    <button
                                                        type="button"
                                                        className="h-full w-12 text-lg disabled:opacity-30"
                                                        onClick={() => cart.setQuantity(line.variantId, line.quantity - 1)}
                                                        disabled={line.quantity <= 1}
                                                        aria-label="Una unidad menos"
                                                    >
                                                        −
                                                    </button>
                                                    <span className="w-8 text-center text-sm font-semibold tabular-nums">
                                                        {line.quantity}
                                                    </span>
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
                                                <button
                                                    type="button"
                                                    onClick={() => cart.remove(line.variantId)}
                                                    className="btn btn-ghost min-h-11 px-2.5 py-1.5 text-sm"
                                                >
                                                    <Trash2 className="size-4" aria-hidden />
                                                    Quitar
                                                </button>
                                            </div>
                                            {atMax && (
                                                <p className="mt-1.5 text-xs text-ink-soft">
                                                    Máximo disponible en stock inmediato.
                                                </p>
                                            )}
                                        </div>
                                    </li>
                                );
                            })}
                        </ul>
                    </section>

                    <aside className="seam self-start pt-6 lg:sticky lg:top-28">
                        <h3 className="font-display text-2xl font-bold">Resumen perfumes</h3>
                        <dl className="mt-4 space-y-2 text-sm">
                            <div className="flex justify-between">
                                <dt className="text-ink-soft">Artículos</dt>
                                <dd className="tabular-nums">{perfumeUnits(contents)}</dd>
                            </div>
                            <div className="flex items-baseline justify-between border-t border-ink/15 pt-3">
                                <dt className="font-display text-lg font-bold">Total</dt>
                                <dd className="font-display text-2xl font-extrabold tabular-nums">
                                    {money(perfumeTotal(contents))}
                                </dd>
                            </div>
                        </dl>

                        <label className="mt-5 block">
                            <span className="mb-1.5 flex items-center gap-1.5 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                <Tag className="size-3.5 text-thread" aria-hidden />
                                ¿Tienes código de rebaja acordada?
                            </span>
                            <input
                                type="text"
                                className="input font-mono uppercase"
                                value={agreementCode}
                                onChange={(e) => setAgreementCode(e.target.value)}
                                placeholder="Ej: AC-7K4M9P"
                                maxLength={24}
                            />
                        </label>

                        <a href={perfumeCheckoutHref} className="btn btn-primary mt-5 w-full">
                            Confirmar perfumes (Cbba)
                            <ArrowRight className="size-4" aria-hidden />
                        </a>
                        <a href="/perfumes" className="btn btn-secondary mt-2.5 w-full">
                            Seguir viendo perfumes
                        </a>
                        <p className="mt-3 text-xs text-ink-soft">
                            Entrega personal en Cochabamba. Puedes pagar contra entrega o con QR.
                        </p>
                    </aside>
                </div>
            )}

            {hasClothing && (
                <div className="grid gap-8 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] lg:gap-10">
                    <section className="min-w-0">
                        {hasPerfumes && (
                            <h2 className="font-display text-2xl font-bold">
                                {storeLabel === 'tienda'
                                    ? 'Tienda principal'
                                    : storeLabel === 'Bazar USA'
                                      ? 'Bazar USA'
                                      : storeLabel === 'juguetes'
                                        ? 'Juguetes'
                                        : 'Prendas'}{' '}
                                · Hilo
                            </h2>
                        )}
                        <ul className="mt-4 divide-y divide-ink/15 border-y border-ink/15">
                            {packs.map((pack) => (
                                <li key={pack.id} className="flex items-start gap-3.5 py-5 sm:gap-4">
                                    <Thumbnail
                                        image={asset(pack.image)}
                                        name={pack.name}
                                        kind={pack.kind}
                                        className="aspect-[3/4] w-24 shrink-0 self-start"
                                    />
                                    <div className="min-w-0 flex-1">
                                        <div className="flex items-start justify-between gap-2">
                                            <a
                                                href={`/productos/${pack.slug}`}
                                                className="font-display text-lg leading-snug font-semibold underline-offset-4 hover:underline"
                                            >
                                                {pack.name}
                                            </a>
                                            <p className="shrink-0 font-semibold whitespace-nowrap tabular-nums">
                                                {money(pack.price)}
                                            </p>
                                        </div>
                                        <p className="mt-1 text-sm font-semibold text-denim-deep">
                                            {pack.label} surtida · {pack.units} prendas
                                        </p>
                                        <p className="text-sm text-ink-soft">
                                            {pack.sizes.map((size) => `${size.quantity} de la ${size.size}`).join(' · ')}
                                        </p>
                                        <button
                                            type="button"
                                            onClick={() => cart.removePack(pack.id)}
                                            className="btn btn-ghost mt-3 min-h-11 px-2.5 py-1.5 text-sm"
                                        >
                                            <Trash2 className="size-4" aria-hidden />
                                            Quitar
                                        </button>
                                    </div>
                                </li>
                            ))}
                            {clothing.map((line) => {
                                const atMax = line.stock !== undefined && line.quantity >= line.stock;

                                return (
                                    <li key={line.variantId} className="flex items-start gap-3.5 py-5 sm:gap-4">
                                        <Thumbnail
                                            image={asset(line.image)}
                                            name={line.name}
                                            kind={line.kind}
                                            section={line.section}
                                            className="aspect-[3/4] w-24 shrink-0 self-start"
                                        />
                                        <div className="min-w-0 flex-1">
                                            <div className="flex items-start justify-between gap-2">
                                                <a
                                                    href={productPath(line.slug, line.section)}
                                                    className="font-display text-lg leading-snug font-semibold underline-offset-4 hover:underline"
                                                >
                                                    {line.name}
                                                </a>
                                                <p className="shrink-0 font-semibold whitespace-nowrap tabular-nums">
                                                    {money(Number(line.price) * line.quantity)}
                                                </p>
                                            </div>
                                            <p className="mt-0.5 text-sm text-ink-soft">
                                                {lineDetail(line.size, line.section)} · {money(line.price)} c/u
                                            </p>
                                            <div className="mt-3 flex flex-wrap items-center gap-2.5">
                                                <div
                                                    className="flex h-12 items-center border border-ink/25"
                                                    role="group"
                                                    aria-label={`Cantidad de ${line.name}${line.size === 'Único' ? '' : ` talla ${line.size}`}`}
                                                >
                                                    <button
                                                        type="button"
                                                        className="h-full w-12 text-lg disabled:opacity-30"
                                                        onClick={() => cart.setQuantity(line.variantId, line.quantity - 1)}
                                                        disabled={line.quantity <= 1}
                                                        aria-label="Una unidad menos"
                                                    >
                                                        −
                                                    </button>
                                                    <span className="w-8 text-center text-sm font-semibold tabular-nums">
                                                        {line.quantity}
                                                    </span>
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
                                                <button
                                                    type="button"
                                                    onClick={() => cart.remove(line.variantId)}
                                                    className="btn btn-ghost min-h-11 px-2.5 py-1.5 text-sm"
                                                >
                                                    <Trash2 className="size-4" aria-hidden />
                                                    Quitar
                                                </button>
                                            </div>
                                            {atMax && (
                                                <p className="mt-1.5 text-xs text-ink-soft">
                                                    {line.size === 'Único'
                                                        ? 'Máximo disponible en stock.'
                                                        : `Máximo disponible en talla ${line.size}.`}
                                                </p>
                                            )}
                                        </div>
                                    </li>
                                );
                            })}
                        </ul>
                    </section>

                    <aside className="seam self-start pt-6 lg:sticky lg:top-28">
                        <h3 className="font-display text-2xl font-bold">
                            {hasPerfumes ? `Resumen ${storeLabel}` : 'Resumen'}
                        </h3>
                        <dl className="mt-4 space-y-2 text-sm">
                            <div className="flex justify-between">
                                <dt className="text-ink-soft">Artículos</dt>
                                <dd className="tabular-nums">{apparelUnits(contents)}</dd>
                            </div>
                            <div className="flex items-baseline justify-between border-t border-ink/15 pt-3">
                                <dt className="font-display text-lg font-bold">Total</dt>
                                <dd className="font-display text-2xl font-extrabold tabular-nums">
                                    {money(apparelTotal(contents))}
                                </dd>
                            </div>
                        </dl>
                        <a href="/checkout" className="btn btn-primary mt-6 w-full">
                            {storeLabel === 'tienda' ? 'Pagar con QR' : `Pagar ${storeLabel} con QR`}
                            <ArrowRight className="size-4" aria-hidden />
                        </a>
                        <a href={continueHref} className="btn btn-secondary mt-2.5 w-full">
                            Seguir comprando
                        </a>
                    </aside>
                </div>
            )}

            <div className="border-t border-ink/15 pt-4">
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
                    <button
                        type="button"
                        onClick={() => setConfirmClear(true)}
                        className="btn btn-ghost min-h-11 px-2.5 text-sm"
                    >
                        Vaciar carrito
                    </button>
                )}
            </div>
        </div>
    );
}
