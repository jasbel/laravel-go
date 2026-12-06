import { useCallback, useEffect, useRef, useState } from 'react';
import { ArrowRight, BadgeCheck, Clock3, FileText, LoaderCircle, QrCode, ShieldCheck, XCircle } from 'lucide-react';
import QRCode from 'qrcode';
import { orderStatus, requestQr, uploadVoucher } from '../../lib/client';
import { ApiError } from '../../lib/errors';
import { asset, money } from '../../lib/format';
import Thumbnail from './Thumbnail';
import type { Order } from '../../lib/types';

const BLANK = 'data:image/gif;base64,R0lGODlhAQABAAAAACH5BAEKAAEALAAAAAABAAEAAAICTAEAOw==';

/** The page a customer keeps open while paying: the QR, the wait, and the receipt. */
export default function Payment({ order: initial, token }: { order: Order; token: string }) {
    const [order, setOrder] = useState(initial);
    const [clock, setClock] = useState<number | null>(null);
    const [qr, setQr] = useState(BLANK);
    const [busy, setBusy] = useState<'qr' | 'voucher' | null>(null);
    const [problem, setProblem] = useState('');
    const [showVoucher, setShowVoucher] = useState(false);
    const voucherForm = useRef<HTMLFormElement>(null);

    const payment = order.payment;
    const waiting = order.status === 'pending' && payment?.status === 'pending';
    const payload = waiting ? (payment?.qr_payload ?? null) : null;

    const refresh = useCallback(async () => {
        try {
            setOrder(await orderStatus(initial.id, token));
        } catch {
            // The bank or the store may be busy; the next check tries again.
        }
    }, [initial.id, token]);

    // While the order waits for the bank, this page asks about it every few seconds.
    useEffect(() => {
        if (order.status !== 'pending') {
            return;
        }

        void refresh();
        const timer = window.setInterval(() => void refresh(), 3000);

        return () => window.clearInterval(timer);
    }, [order.status, refresh]);

    useEffect(() => {
        if (!waiting) {
            return;
        }

        setClock(Date.now());
        const timer = window.setInterval(() => setClock(Date.now()), 1000);

        return () => window.clearInterval(timer);
    }, [waiting]);

    useEffect(() => {
        if (!payload) {
            setQr(BLANK);

            return;
        }

        let wanted = true;
        QRCode.toDataURL(payload, {
            width: 420,
            margin: 1,
            errorCorrectionLevel: 'M',
            color: { dark: '#1f1b17', light: '#f4eee4' },
        })
            .then((url) => wanted && setQr(url))
            .catch(() => wanted && setProblem('No pudimos dibujar el QR. Pide otro.'));

        return () => {
            wanted = false;
        };
    }, [payload]);

    async function askQr() {
        setBusy('qr');
        setProblem('');

        try {
            setOrder({ ...order, payment: await requestQr(order.id, token) });
        } catch (error) {
            setProblem(error instanceof ApiError ? error.message : 'No pudimos generar el QR.');
        }

        setBusy(null);
    }

    async function sendVoucher() {
        setBusy('voucher');
        setProblem('');

        try {
            setOrder({ ...order, payment: await uploadVoucher(order.id, token, new FormData(voucherForm.current ?? undefined)) });
            setShowVoucher(false);
        } catch (error) {
            setProblem(error instanceof ApiError ? error.message : 'No pudimos recibir tu comprobante.');
        }

        setBusy(null);
    }

    const expires = payment?.expires_at ? Date.parse(payment.expires_at) : 0;
    const left = clock === null ? 0 : Math.max(0, expires - clock);
    const minutes = String(Math.floor(left / 60000)).padStart(2, '0');
    const seconds = String(Math.floor((left % 60000) / 1000)).padStart(2, '0');
    const lapsed = clock !== null && expires > 0 && left === 0;

    return (
        <div className="mx-auto grid max-w-6xl gap-10 px-6 py-12 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
            <aside>
                <p className="text-xs font-semibold tracking-wider text-ink-soft uppercase">{order.code}</p>
                <h1 className="font-display text-4xl font-extrabold tracking-tight">{money(order.total)}</h1>
                <ul className="mt-6 divide-y divide-ink/10 border-y border-ink/15">
                    {order.items.map((item, index) => (
                        <li key={index} className="flex items-center gap-3 py-3">
                            <Thumbnail image={asset(item.image)} name={item.product_name} kind={item.kind} className="aspect-[3/4] w-12 shrink-0" />
                            <div className="min-w-0 flex-1">
                                <p className="truncate font-semibold">{item.product_name}</p>
                                <p className="text-xs text-ink-soft">
                                    Talla {item.size} · {item.quantity} × {money(item.unit_price)}
                                </p>
                            </div>
                            <p className="text-sm font-semibold tabular-nums">{money(item.subtotal)}</p>
                        </li>
                    ))}
                </ul>
                <p className="mt-4 text-sm text-ink-soft">
                    Para {order.customer.name} · {order.customer.email}
                </p>
            </aside>

            <section>
                {problem && (
                    <p role="alert" className="seam mb-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark">
                        {problem}
                    </p>
                )}

                {order.status === 'paid' && (
                    <div className="animate-rise border border-moss/40 bg-moss/8 p-10 text-center">
                        <BadgeCheck className="mx-auto size-14 text-moss" aria-hidden />
                        <h2 className="mt-4 font-display text-5xl font-extrabold tracking-tight">¡Pago verificado!</h2>
                        <p className="mx-auto mt-3 max-w-md text-ink-soft">
                            Confirmamos tu pago de {money(order.total)}. Tu pedido <strong className="text-ink">{order.code}</strong> ya está en preparación.
                        </p>
                        <a href="/productos" className="btn btn-primary mt-8">
                            Seguir comprando
                            <ArrowRight className="size-4" aria-hidden />
                        </a>
                    </div>
                )}

                {order.status === 'cancelled' && (
                    <div className="border border-ink/20 bg-linen p-10 text-center">
                        <XCircle className="mx-auto size-12 text-ink-soft" aria-hidden />
                        <h2 className="mt-4 font-display text-4xl font-extrabold tracking-tight">Pedido cancelado</h2>
                        <p className="mx-auto mt-3 max-w-md text-ink-soft">
                            Pasó mucho tiempo sin pago y liberamos las prendas. Puedes hacer un pedido nuevo cuando quieras.
                        </p>
                    </div>
                )}

                {order.status === 'pending' && payment?.status === 'review' && (
                    <div className="border border-ochre/40 bg-ochre/8 p-8">
                        <Clock3 className="size-10 text-ochre" aria-hidden />
                        <h2 className="mt-4 font-display text-3xl font-extrabold tracking-tight">Estamos revisando tu pago</h2>
                        <p className="mt-2 text-ink-soft">
                            {payment.review_reason} Lo revisamos a mano y esta página se actualiza sola cuando lo resolvamos.
                        </p>
                        {payment.voucher_url && (
                            <img
                                src={`${asset(payment.voucher_url)}?token=${encodeURIComponent(token)}`}
                                alt="El comprobante que enviaste"
                                className="mt-6 max-h-80 border border-ink/20 bg-linen object-contain"
                            />
                        )}
                    </div>
                )}

                {order.status === 'pending' && (payment?.status === 'rejected' || payment?.status === 'expired') && (
                    <p className="mb-6 border border-ink/20 bg-linen px-4 py-3 text-sm">
                        {payment.status === 'rejected'
                            ? `Tu pago fue rechazado${payment.rejection_reason ? `: ${payment.rejection_reason}` : '.'}`
                            : 'El QR anterior venció sin pago.'}{' '}
                        Puedes intentar de nuevo.
                    </p>
                )}

                {order.status === 'pending' && !waiting && payment?.status !== 'review' && (
                    <>
                        <h2 className="font-display text-4xl font-extrabold tracking-tight">Elige cómo pagar</h2>
                        <p className="mt-2 text-ink-soft">Los dos caminos terminan igual: confirmamos tu pago antes de preparar el pedido.</p>

                        <div className="mt-8 grid gap-5 md:grid-cols-2">
                            <div className="flex flex-col border border-ink/15 bg-paper p-6">
                                <QrCode className="size-8 text-thread" aria-hidden />
                                <h3 className="mt-3 font-display text-xl font-bold">Pagar con QR</h3>
                                <p className="mt-1 flex-1 text-sm text-ink-soft">
                                    Escaneas con la app de tu banco, pagas el monto exacto y lo confirmamos con el banco en segundos.
                                </p>
                                <button type="button" onClick={() => void askQr()} disabled={busy !== null || !order.can_request_qr} className="btn btn-primary mt-5">
                                    {busy === 'qr' ? (
                                        <>
                                            <LoaderCircle className="size-4 animate-spin" aria-hidden />
                                            Generando…
                                        </>
                                    ) : (
                                        'Generar mi QR'
                                    )}
                                </button>
                            </div>

                            <div className="flex flex-col border border-ink/15 bg-paper p-6">
                                <FileText className="size-8 text-denim" aria-hidden />
                                <h3 className="mt-3 font-display text-xl font-bold">Ya hice la transferencia</h3>
                                <p className="mt-1 flex-1 text-sm text-ink-soft">
                                    Si pagaste por otro QR o transferencia, envíanos la foto de tu comprobante y lo verificamos a mano.
                                </p>
                                <button type="button" onClick={() => setShowVoucher((shown) => !shown)} disabled={!order.can_upload_voucher} className="btn btn-secondary mt-5">
                                    {showVoucher ? 'Ocultar formulario' : 'Enviar comprobante'}
                                </button>
                            </div>
                        </div>
                    </>
                )}

                {order.status === 'pending' && waiting && (
                    <div className="grid gap-8 md:grid-cols-[auto_minmax(0,1fr)] md:items-center">
                        <div className="mx-auto w-64 max-w-full border-4 border-paper bg-paper p-2 shadow-xl shadow-ink/15 md:w-80">
                            <img src={qr} alt={`QR de pago por ${money(payment.amount)}`} width={420} height={420} className="aspect-square w-full" />
                        </div>
                        <div>
                            <p className="tag text-thread-dark">Escanea con la app de tu banco</p>
                            <h2 className="mt-3 font-display text-4xl font-extrabold tracking-tight">
                                Paga <span className="text-thread">{money(payment.amount)}</span>
                            </h2>
                            <p className="mt-3 flex items-center gap-2 font-semibold">
                                <span className="size-2.5 animate-breathe rounded-full bg-thread" aria-hidden />
                                Esperando el pago…
                            </p>
                            <p className="mt-1 text-sm text-ink-soft">
                                {lapsed ? 'El QR venció. Pide otro si todavía no pagaste.' : `El QR vence en ${minutes}:${seconds}.`}
                            </p>
                            <p className="mt-4 flex items-start gap-2 text-sm text-ink-soft">
                                <ShieldCheck className="mt-0.5 size-4 shrink-0 text-moss" aria-hidden />
                                <span>Consultamos al banco para confirmar; no necesitas avisar. Si en un minuto sigue esperando, envía tu comprobante.</span>
                            </p>
                            <button type="button" onClick={() => setShowVoucher(true)} className="btn btn-secondary mt-5">
                                Ya pagué: enviar mi comprobante
                            </button>
                        </div>
                    </div>
                )}

                {order.status === 'pending' && showVoucher && payment?.status !== 'review' && (
                    <form ref={voucherForm} onSubmit={(event) => void (event.preventDefault(), sendVoucher())} className="seam mt-8 grid gap-5 pt-8 md:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
                        <div>
                            <h3 className="font-display text-xl font-bold">Tu comprobante</h3>
                            <p className="mt-1 text-sm text-ink-soft">Una foto o captura en la que se vea el monto y el número de operación.</p>
                        </div>
                        <div className="space-y-4">
                            <label className="block">
                                <span className="mb-1.5 block text-sm font-semibold">Imagen del comprobante</span>
                                <input className="input file:mr-3 file:border-0 file:bg-linen file:px-3 file:py-1 file:font-semibold" type="file" name="voucher" accept="image/*" capture="environment" required />
                            </label>
                            <label className="block">
                                <span className="mb-1.5 block text-sm font-semibold">
                                    Número de operación <span className="font-normal text-ink-soft">(opcional)</span>
                                </span>
                                <input className="input" name="note" maxLength={200} placeholder="Banco y número de la transferencia" />
                            </label>
                            <button type="submit" disabled={busy !== null} className="btn btn-primary">
                                {busy === 'voucher' ? (
                                    <>
                                        <LoaderCircle className="size-4 animate-spin" aria-hidden />
                                        Enviando…
                                    </>
                                ) : (
                                    'Enviar para revisión'
                                )}
                            </button>
                        </div>
                    </form>
                )}
            </section>
        </div>
    );
}
