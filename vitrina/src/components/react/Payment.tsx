import { useCallback, useEffect, useRef, useState } from 'react';
import {
    ArrowRight,
    BadgeCheck,
    Banknote,
    BookmarkCheck,
    Check,
    Clock3,
    Copy,
    Download,
    FileText,
    LoaderCircle,
    MapPin,
    MessageCircle,
    QrCode,
    ShieldCheck,
    XCircle,
} from 'lucide-react';
import QRCode from 'qrcode';
import { knownAccount, orderStatus, paymentMethods, requestQr, uploadVoucher } from '../../lib/client';
import { ApiError } from '../../lib/errors';
import { asset, day, lineDetail, money, paymentLabels, whatsappLink, whatsappTo } from '../../lib/format';
import Thumbnail from './Thumbnail';
import type { Order, PaymentInstruction } from '../../lib/types';

const BLANK = 'data:image/gif;base64,R0lGODlhAQABAAAAACH5BAEKAAEALAAAAAABAAEAAAICTAEAOw==';

type Props = {
    id: number;
    /** The order as the server rendered it, which only a link with a token has. */
    order?: Order;
    /** The order's secret token. Without it, the customer's account is what opens the order. */
    token?: string;
};

/** The page a customer keeps open while paying: the QR, the wait, and the receipt. */
export default function Payment({ id, order: initial, token = '' }: Props) {
    const [order, setOrder] = useState<Order | null>(initial ?? null);
    const [lost, setLost] = useState(false);
    const [clock, setClock] = useState<number | null>(null);
    const [qr, setQr] = useState(BLANK);
    const [busy, setBusy] = useState<'qr' | 'voucher' | null>(null);
    const [problem, setProblem] = useState('');
    const [showVoucher, setShowVoucher] = useState(false);
    const [signedIn, setSignedIn] = useState(false);
    const [here, setHere] = useState('');
    const [methods, setMethods] = useState<PaymentInstruction[]>([]);
    const [chosen, setChosen] = useState<PaymentInstruction | null>(null);
    // Cuánto va a abonar ahora: por omisión todo el saldo, porque quien puede
    // pagar completo no tiene que tocar nada.
    const [amount, setAmount] = useState('');
    const [voucherPreview, setVoucherPreview] = useState<string | null>(null);
    const voucherForm = useRef<HTMLFormElement>(null);

    useEffect(() => {
        return () => {
            if (voucherPreview) {
                URL.revokeObjectURL(voucherPreview);
            }
        };
    }, [voucherPreview]);

    // Whether there is an account is read once the page is in the browser: this
    // island also renders on the server, where there is no storage to look at.
    useEffect(() => setSignedIn(knownAccount() !== null), []);

    // A dónde puede pagar el cliente por su cuenta. Si la tienda no cargó
    // ninguna forma de pago, la página sigue funcionando sin ellas.
    useEffect(() => {
        void paymentMethods()
            .then((answer) => setMethods(answer.methods))
            .catch(() => setMethods([]));
    }, []);

    // La dirección de esta página, que lleva el token del pedido. Se lee en el
    // navegador por lo mismo, y queda vacía mientras se renderiza en el servidor.
    useEffect(() => setHere(window.location.href), []);

    const payment = order?.payment;
    const balance = Number(order?.balance ?? 0);
    // Lo que falta cobrar es lo que manda en esta página: el cliente paga por
    // partes, así que un pedido pendiente puede tener la mitad pagada.
    const owes = order !== null && order.status !== 'cancelled' && balance > 0;
    const minimum = Number(order?.min_payment ?? 0);
    const waiting = owes && payment?.status === 'pending';
    const payload = waiting ? (payment?.qr_payload ?? null) : null;

    // El monto del abono se reinicia con el saldo: después de cada abono, el
    // campo vuelve a ofrecer lo que queda.
    useEffect(() => setAmount(balance > 0 ? balance.toFixed(2) : ''), [balance]);

    const refresh = useCallback(async () => {
        try {
            setOrder(await orderStatus(id, token));
        } catch (error) {
            // Opened from «Mis pedidos», the account is what grants the order, so
            // a refusal means this order belongs to someone else. While polling an
            // order already on screen, it only means the store is busy.
            setLost((already) => already || (error instanceof ApiError && error.status === 403));
        }
    }, [id, token]);

    // Mientras un pago espera al banco o a una revisión, esta página pregunta
    // por él cada pocos segundos. El efecto mira un booleano, no el pedido, así
    // que cada respuesta no reinicia el reloj. Un saldo sin pago en curso no se
    // consulta: ahí la página espera al cliente, no al banco.
    const pendingAnswer = payment?.status === 'pending' || payment?.status === 'review';

    useEffect(() => {
        if (lost) {
            return;
        }

        void refresh();
        if (!pendingAnswer) {
            return;
        }

        const timer = window.setInterval(() => void refresh(), 3000);

        return () => window.clearInterval(timer);
    }, [pendingAnswer, lost, refresh]);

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

        // Red Enlace renders the QR itself and sends the PNG as a data URI;
        // the sandbox sends the text the page has to draw.
        if (payload.startsWith('data:image/')) {
            setQr(payload);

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
            const asked = await requestQr(id, token, amount);
            setOrder((current) => (current ? { ...current, payment: asked } : current));
        } catch (error) {
            setProblem(error instanceof ApiError ? error.message : 'No pudimos generar el QR.');
        }

        setBusy(null);
    }

    async function sendVoucher() {
        setBusy('voucher');
        setProblem('');

        const form = new FormData(voucherForm.current ?? undefined);
        // La forma de pago es opcional: quien pagó por otro lado no elige
        // ninguna, y una vacía no debe llegar a la API.
        if (form.get('payment_method_id') === '') {
            form.delete('payment_method_id');
        }
        form.set('amount', amount);

        try {
            const sent = await uploadVoucher(id, token, form);
            setOrder((current) => (current ? { ...current, payment: sent } : current));
            setShowVoucher(false);
        } catch (error) {
            setProblem(error instanceof ApiError ? error.message : 'No pudimos recibir tu comprobante.');
        }

        setBusy(null);
    }

    if (lost) {
        return (
            <div className="mx-auto max-w-xl px-4 py-20 text-center sm:px-6 sm:py-24">
                <h1 className="font-display text-3xl font-extrabold tracking-tight sm:text-4xl">No encontramos este pedido</h1>
                <p className="mt-3 text-ink-soft">
                    {signedIn ? 'Este pedido no está en tu cuenta.' : 'Búscalo con tu número de WhatsApp y el código del pedido.'}
                </p>
                <a href={signedIn ? '/pedidos' : '/pedidos/buscar'} className="btn btn-primary mt-8 w-full sm:w-auto">
                    {signedIn ? 'Ver mis pedidos' : 'Buscar mi pedido'}
                </a>
            </div>
        );
    }

    if (!order) {
        return <p className="px-6 py-24 text-center text-ink-soft">Abriendo tu pedido…</p>;
    }

    const isPerfume = order.section === 'perfumes';
    const isOnDelivery = order.payment_mode === 'on_delivery';
    const waForOrder = (msg: string) => (isPerfume ? whatsappTo(order.section_whatsapp, msg) : whatsappLink(msg));

    // Para la mayoría de los clientes de la tienda, WhatsApp es el camino que
    // ya conocen cuando algo no sale como esperaban.
    const help = waForOrder(
        isPerfume && isOnDelivery
            ? `Hola, soy ${order.customer.name}. Confirmé mi pedido de perfumes ${order.code} por ${money(order.total)} (pago contra entrega en ${order.customer.city || 'Cochabamba'}${order.delivery_option_name ? `, ${order.delivery_option_name}` : ''}). ¿Coordinamos el horario de entrega?`
            : `Hola, soy ${order.customer.name}. Mi pedido es ${order.code}.`,
    );

    // Casi ningún cliente tiene correo, así que su única copia durable del
    // pedido es anotar el código a mano, y nadie lo hace. Mandándose el enlace
    // por WhatsApp queda guardado en el chat de la tienda, de los dos lados.
    const keep = here === '' ? null : waForOrder(`Guardo mi pedido ${order.code} por ${money(order.total)}. Lo abro aquí: ${here}`);

    const expires = payment?.expires_at ? Date.parse(payment.expires_at) : 0;
    const left = clock === null ? 0 : Math.max(0, expires - clock);
    const minutes = String(Math.floor(left / 60000)).padStart(2, '0');
    const seconds = String(Math.floor((left % 60000) / 1000)).padStart(2, '0');
    const lapsed = clock !== null && expires > 0 && left === 0;

    return (
        <div className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6 sm:py-12">
            {/* En celular, el total y la entrega se ven al entrar, sin tener que
                bajar por todo el detalle antes de pagar. */}
            <div className="mb-6 flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 border-b border-ink/15 pb-4 lg:hidden">
                <div className="min-w-0">
                    <p className="text-xs font-semibold tracking-wider text-ink-soft uppercase">
                        {order.kind === 'carryover' ? 'Tu cuenta' : order.code}
                    </p>
                    <h1 className="font-display text-3xl font-extrabold tracking-tight tabular-nums">
                        {money(owes ? order.balance : order.total)}
                    </h1>
                    {owes && Number(order.paid) > 0 && (
                        <p className="text-xs font-semibold text-ink-soft">
                            Te falta · abonaste {money(order.paid)} de {money(order.total)}
                        </p>
                    )}
                </div>
                {order.customer.city && (
                    <p className="min-w-0 text-xs font-semibold text-ink-soft">
                        {order.customer.city}
                        {order.delivery_option_name ? ` · ${order.delivery_option_name}` : ''}
                    </p>
                )}
            </div>

            <div className="grid grid-cols-1 gap-8 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] lg:gap-10">
                <aside className="order-2 min-w-0 border-t border-ink/15 pt-8 lg:order-1 lg:border-t-0 lg:pt-0">
                    <div className="hidden lg:block">
                        <p className="text-xs font-semibold tracking-wider text-ink-soft uppercase">
                            {order.kind === 'carryover' ? 'Tu cuenta' : order.code}
                        </p>
                        <h1 className="font-display text-4xl font-extrabold tracking-tight tabular-nums">{money(order.total)}</h1>
                    </div>
                    <h2 className="font-display text-xl font-bold lg:hidden">
                        {order.kind === 'carryover' ? 'Tu cuenta' : 'Resumen del pedido'}
                    </h2>

                    {order.kind === 'carryover' ? (
                        <div className="mt-4 border border-ink/15 bg-linen/50 p-3.5 text-sm lg:mt-6">
                            <p className="font-semibold">Saldo de tus compras anteriores</p>
                            <p className="mt-1 text-ink-soft break-words">
                                {order.delivery_note ?? 'Lo que quedó pendiente de lo que ya te entregamos.'}
                            </p>
                        </div>
                    ) : (
                        <ul className="mt-4 divide-y divide-ink/10 border-y border-ink/15 lg:mt-6">
                            {order.items.map((item, index) => (
                                <li key={index} className="flex items-center gap-3 py-3">
                                    <Thumbnail image={asset(item.image)} name={item.product_name} kind={item.kind} section={item.section} className="aspect-[3/4] w-12 shrink-0" />
                                    <div className="min-w-0 flex-1">
                                        <p className="truncate font-semibold">{item.product_name}</p>
                                        <p className="text-xs text-ink-soft break-words">
                                            {isPerfume ? item.size : lineDetail(item.size, item.section)} · {item.quantity} × {money(item.unit_price)}
                                            {item.pack_units !== null && ` · de una ${packLabel(item.pack_units)} surtida`}
                                        </p>
                                    </div>
                                    <p className="shrink-0 text-sm font-semibold whitespace-nowrap tabular-nums">{money(item.subtotal)}</p>
                                </li>
                            ))}
                        </ul>
                    )}

                    {/* La cuenta del pedido: lo que cuesta, lo que ya pagó y lo
                        que le falta, que es lo que el cliente viene a mirar. */}
                    <dl className="mt-4 space-y-1.5 text-sm">
                        {order.original_total && Number(order.discount_amount ?? 0) > 0 && (
                            <>
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Precio normal</dt>
                                    <dd className="tabular-nums line-through">{money(order.original_total)}</dd>
                                </div>
                                <div className="flex justify-between gap-4 font-semibold text-moss">
                                    <dt>Rebaja acordada</dt>
                                    <dd className="tabular-nums">− {money(order.discount_amount)}</dd>
                                </div>
                            </>
                        )}
                        <div className="flex justify-between gap-4">
                            <dt className="text-ink-soft">Total</dt>
                            <dd className="font-semibold tabular-nums">{money(order.total)}</dd>
                        </div>
                        <div className="flex justify-between gap-4">
                            <dt className="text-ink-soft">Abonado</dt>
                            <dd className="font-semibold tabular-nums">{money(order.paid)}</dd>
                        </div>
                        <div className="flex items-baseline justify-between gap-4 border-t border-ink/15 pt-1.5">
                            <dt className="font-semibold">Te falta</dt>
                            <dd className="font-display text-xl font-extrabold tabular-nums">{money(order.balance)}</dd>
                        </div>
                    </dl>

                    {order.payments.length > 0 && (
                        <div className="mt-4 border-t border-ink/15 pt-4">
                            <h3 className="text-xs font-semibold tracking-wider text-ink-soft uppercase">Tus abonos</h3>
                            <ul className="mt-2 space-y-1.5 text-sm">
                                {order.payments.map((abono) => (
                                    <li key={abono.id} className="flex items-baseline justify-between gap-3">
                                        <span className="min-w-0 text-ink-soft">
                                            {abono.paid_at ? day(abono.paid_at) : paymentLabels[abono.status]}
                                        </span>
                                        <span className="shrink-0 font-semibold tabular-nums">{money(abono.amount)}</span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}

                    <p className="mt-4 text-sm text-ink-soft [overflow-wrap:anywhere]">
                        Para <strong className="font-semibold text-ink">{order.customer.name}</strong>
                        {order.customer.phone && ` · ${order.customer.phone}`}
                        {order.customer.email && ` · ${order.customer.email}`}
                    </p>

                    {order.kind !== 'carryover' && (order.customer.city || order.delivery_option_name || order.delivery_note) && (
                        <div className="mt-4 border border-ink/15 bg-linen/50 p-3.5 text-sm">
                            <p className="flex items-center gap-1.5 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                <MapPin className="size-3.5 shrink-0 text-thread" aria-hidden />
                                Entrega{order.customer.city ? ` · ${order.customer.city}` : ''}
                            </p>
                            {order.delivery_option_name ? (
                                <>
                                    <p className="mt-1 font-semibold text-ink break-words">{order.delivery_option_name}</p>
                                    {order.delivery_option_detail && (
                                        <p className="mt-0.5 text-xs text-ink-soft break-words">{order.delivery_option_detail}</p>
                                    )}
                                </>
                            ) : (
                                <p className="mt-1 text-ink-soft">Te escribimos por WhatsApp para coordinar la entrega.</p>
                            )}
                            {order.delivery_note && (
                                <p className="mt-2 border-t border-ink/10 pt-2 text-xs text-ink-soft [overflow-wrap:anywhere]">
                                    Aclaración: <span className="text-ink">{order.delivery_note}</span>
                                </p>
                            )}
                        </div>
                    )}

                    {keep && (
                        <>
                            <a href={keep} target="_blank" rel="noreferrer" className="btn btn-secondary mt-5 w-full">
                                <BookmarkCheck className="size-5 shrink-0" aria-hidden />
                                Guardar mi pedido en WhatsApp
                            </a>
                            <p className="mt-1.5 text-xs text-ink-soft">Queda en tu chat con la tienda. Desde ese mensaje abres tu pedido cuando quieras.</p>
                        </>
                    )}

                    {help && (
                        <a href={help} target="_blank" rel="noreferrer" className="btn btn-secondary mt-3 w-full">
                            <MessageCircle className="size-5 shrink-0" aria-hidden />
                            Escríbenos por WhatsApp
                        </a>
                    )}
                </aside>

                <section className="order-1 min-w-0 lg:order-2">
                    {problem && (
                        <p role="alert" className="seam mb-6 bg-thread/8 px-4 py-3 text-sm font-semibold text-thread-dark break-words">
                            {problem}
                        </p>
                    )}

                    {order.status === 'paid' && (
                        <div className="animate-rise border border-moss/40 bg-moss/8 p-6 text-center sm:p-10">
                            <BadgeCheck className="mx-auto size-12 text-moss sm:size-14" aria-hidden />
                            <h2 className="mt-4 font-display text-3xl font-extrabold tracking-tight break-words sm:text-5xl">
                                {order.delivered_at ? '¡Pedido entregado!' : '¡Pedido pagado!'}
                            </h2>
                            <p className="mx-auto mt-3 max-w-md text-ink-soft">
                                Está pagado por completo: {money(order.total)}. Tu pedido <strong className="text-ink">{order.code}</strong>{' '}
                                {order.delivered_at ? 'está en tus manos.' : 'ya está en preparación.'}
                            </p>
                            {order.delivered_at ? (
                                <p className="mx-auto mt-3 max-w-md text-ink-soft">
                                    Te lo entregamos el <strong className="text-ink">{day(order.delivered_at)}</strong>. Si algo no está como esperabas,
                                    escríbenos por WhatsApp.
                                </p>
                            ) : (
                                <p className="mx-auto mt-3 max-w-md text-ink-soft">
                                    Te escribimos al <strong className="text-ink">{order.customer.phone}</strong> por WhatsApp para coordinar tu entrega
                                    {order.customer.city && ` en ${order.customer.city}`}
                                    {order.delivery_option_name && ` (${order.delivery_option_name})`}. No tienes que hacer nada más.
                                </p>
                            )}
                            <a href={isPerfume ? '/perfumes' : '/productos'} className="btn btn-primary mt-8 w-full sm:w-auto">
                                {isPerfume ? 'Seguir viendo perfumes' : 'Seguir comprando'}
                                <ArrowRight className="size-4 shrink-0" aria-hidden />
                            </a>
                        </div>
                    )}

                    {order.status === 'paid' && !signedIn && (
                        <div className="seam mt-6 bg-denim/8 px-4 py-4 sm:px-5">
                            <h3 className="font-display text-lg font-bold">Para volver a ver este pedido</h3>
                            <p className="mt-1 text-sm text-ink-soft">
                                {keep && 'Usa el botón «Guardar mi pedido en WhatsApp», o '}
                                {keep ? 'anota' : 'Anota'} su código, <strong className="text-ink">{order.code}</strong>. Con él y tu número de WhatsApp lo
                                encuentras desde{' '}
                                <a href="/pedidos/buscar" className="font-semibold underline underline-offset-4 hover:text-thread-dark">
                                    Buscar mi pedido
                                </a>
                                .
                            </p>
                            {order.customer.email && (
                                <a
                                    href={`/cuenta/registro?correo=${encodeURIComponent(order.customer.email)}`}
                                    className="mt-2 inline-block text-sm font-semibold underline underline-offset-4 hover:text-thread-dark"
                                >
                                    O crea tu cuenta y lo guardamos ahí
                                </a>
                            )}
                        </div>
                    )}

                    {/* Entregado con saldo: la deuda sigue, y es lo primero
                        que la página tiene que decir. */}
                    {owes && order.delivered_at && (
                        <div className="mb-6 border border-ochre/40 bg-ochre/8 p-5 sm:p-6">
                            <h2 className="font-display text-2xl font-extrabold tracking-tight">Tu pedido ya está en tus manos</h2>
                            <p className="mt-2 text-ink-soft">
                                Te queda un saldo de <strong className="text-ink">{money(order.balance)}</strong> de{' '}
                                {money(order.total)}. Abónalo cuando quieras, de una vez o por partes.
                            </p>
                        </div>
                    )}

                    {order.status === 'cancelled' && (
                        <div className="border border-ink/20 bg-linen p-6 text-center sm:p-10">
                            <XCircle className="mx-auto size-12 text-ink-soft" aria-hidden />
                            <h2 className="mt-4 font-display text-3xl font-extrabold tracking-tight sm:text-4xl">Pedido cancelado</h2>
                            <p className="mx-auto mt-3 max-w-md text-ink-soft">
                                Pasó mucho tiempo sin pago y liberamos las prendas. Puedes hacer un pedido nuevo cuando quieras.
                            </p>
                        </div>
                    )}

                    {owes && payment?.status === 'review' && (
                        <div className="border border-ochre/40 bg-ochre/8 p-5 sm:p-8">
                            <Clock3 className="size-10 text-ochre" aria-hidden />
                            <h2 className="mt-4 font-display text-2xl font-extrabold tracking-tight sm:text-3xl">Estamos revisando tu pago</h2>
                            <p className="mt-2 text-ink-soft break-words">
                                {payment.review_reason} Lo revisamos a mano y esta página se actualiza sola cuando lo resolvamos.
                            </p>
                            {/* The image is fetched by the browser itself, which can only
                                prove the order with the token in the URL. */}
                            {payment.voucher_url && token !== '' && (
                                <img
                                    src={`${asset(payment.voucher_url)}?token=${encodeURIComponent(token)}`}
                                    alt="El comprobante que enviaste"
                                    className="mt-6 max-h-80 w-full max-w-full border border-ink/20 bg-linen object-contain"
                                />
                            )}
                        </div>
                    )}

                    {owes && (payment?.status === 'rejected' || payment?.status === 'expired') && (
                        <p className="mb-6 border border-ink/20 bg-linen px-4 py-3 text-sm break-words">
                            {payment.status === 'rejected'
                                ? `Tu pago fue rechazado${payment.rejection_reason ? `: ${payment.rejection_reason}` : '.'}`
                                : 'El QR anterior venció sin pago.'}{' '}
                            Puedes intentar de nuevo.
                        </p>
                    )}

                    {owes && !waiting && payment?.status !== 'review' && chosen !== null && (
                        <Instructions
                            method={chosen}
                            amount={amount}
                            code={order.code}
                            onBack={() => {
                                setChosen(null);
                                setShowVoucher(false);
                            }}
                            onPaid={() => setShowVoucher(true)}
                        />
                    )}

                    {owes && !waiting && payment?.status !== 'review' && chosen === null && isOnDelivery && (
                        <div className="mb-8 border border-moss/40 bg-moss/8 p-6 sm:p-8">
                            <Banknote className="size-10 text-moss" aria-hidden />
                            <h2 className="mt-4 font-display text-3xl font-extrabold tracking-tight sm:text-4xl">
                                ¡Pedido confirmado contra entrega!
                            </h2>
                            <p className="mt-3 text-ink-soft">
                                Reservamos tus perfumes en el pedido <strong className="text-ink">{order.code}</strong>. Pagas{' '}
                                <strong className="text-ink">{money(order.balance)}</strong> en efectivo o por QR al momento de recibirlo en persona
                                {order.customer.city ? ` en ${order.customer.city}` : ' en Cochabamba'}
                                {order.delivery_option_name ? ` (${order.delivery_option_name})` : ''}.
                            </p>
                            {help && (
                                <a href={help} target="_blank" rel="noreferrer" className="btn btn-whatsapp mt-6 w-full sm:w-auto">
                                    <MessageCircle className="size-5 shrink-0" aria-hidden />
                                    Coordinar hora por WhatsApp
                                </a>
                            )}
                            <p className="mt-4 text-xs text-ink-soft">
                                Si prefieres adelantarlo ahora con QR o transferencia, también puedes hacerlo abajo.
                            </p>
                        </div>
                    )}

                    {owes && !waiting && payment?.status !== 'review' && chosen === null && (
                        <>
                            <h2 className="font-display text-3xl font-extrabold tracking-tight sm:text-4xl">
                                {Number(order.paid) > 0 ? 'Abona tu saldo' : 'Elige cómo pagar'}
                            </h2>
                            <p className="mt-2 text-ink-soft">
                                {Number(order.paid) > 0
                                    ? `Te falta ${money(order.balance)} de ${money(order.total)}. Puedes abonar todo o una parte.`
                                    : `Puedes pagar los ${money(order.total)} de una vez, o abonar una parte ahora y el resto después.`}
                            </p>

                            <Installment
                                amount={amount}
                                balance={balance}
                                minimum={minimum}
                                onChange={setAmount}
                            />

                            <div className="mt-6 grid grid-cols-1 gap-4 sm:mt-8 sm:gap-5 md:grid-cols-2">
                                {order.can_request_qr && (
                                    <div className="flex min-w-0 flex-col border border-ink/15 bg-paper p-5 sm:p-6">
                                        <QrCode className="size-8 text-thread" aria-hidden />
                                        <h3 className="mt-3 font-display text-xl font-bold">QR del banco</h3>
                                        <p className="mt-1 flex-1 text-sm text-ink-soft">
                                            Escaneas con la app de tu banco, pagas {money(amount)} y lo confirmamos con el banco en segundos.
                                        </p>
                                        <button type="button" onClick={() => void askQr()} disabled={busy !== null} className="btn btn-primary mt-5 w-full">
                                            {busy === 'qr' ? (
                                                <>
                                                    <LoaderCircle className="size-4 shrink-0 animate-spin" aria-hidden />
                                                    Generando…
                                                </>
                                            ) : (
                                                'Generar mi QR'
                                            )}
                                        </button>
                                    </div>
                                )}

                                {methods.map((method) => (
                                    <div key={method.id} className="flex min-w-0 flex-col border border-ink/15 bg-paper p-5 sm:p-6">
                                        {method.kind === 'qr' ? (
                                            <QrCode className="size-8 text-thread" aria-hidden />
                                        ) : (
                                            <Banknote className="size-8 text-denim" aria-hidden />
                                        )}
                                        <h3 className="mt-3 font-display text-xl font-bold break-words">
                                            {method.kind === 'qr' ? `Escanear el QR de ${method.bank}` : `Transferir a ${method.bank}`}
                                        </h3>
                                        <p className="mt-1 flex-1 text-sm text-ink-soft">
                                            {method.kind === 'qr'
                                                ? 'Te mostramos el QR de la tienda. Pagas desde tu banco y nos envías la foto del comprobante.'
                                                : 'Te damos los datos de la cuenta para transferir desde tu banco, y después nos envías la foto del comprobante.'}
                                        </p>
                                        <button
                                            type="button"
                                            onClick={() => setChosen(method)}
                                            disabled={!order.can_upload_voucher}
                                            className="btn btn-primary mt-5 w-full"
                                        >
                                            {method.kind === 'qr' ? 'Ver el QR' : 'Ver los datos'}
                                        </button>
                                    </div>
                                ))}

                                <div className="flex min-w-0 flex-col border border-ink/15 bg-paper p-5 sm:p-6">
                                    <FileText className="size-8 text-denim" aria-hidden />
                                    <h3 className="mt-3 font-display text-xl font-bold">Ya hice la transferencia</h3>
                                    <p className="mt-1 flex-1 text-sm text-ink-soft">
                                        Si ya pagaste por otro QR o transferencia, envíanos la foto de tu comprobante y lo verificamos a mano.
                                    </p>
                                    <button
                                        type="button"
                                        onClick={() => setShowVoucher((shown) => !shown)}
                                        disabled={!order.can_upload_voucher}
                                        className="btn btn-secondary mt-5 w-full"
                                    >
                                        {showVoucher ? 'Ocultar formulario' : 'Enviar comprobante'}
                                    </button>
                                </div>
                            </div>
                        </>
                    )}

                    {waiting && (
                        <div className="grid grid-cols-1 gap-6 md:grid-cols-[auto_minmax(0,1fr)] md:items-center md:gap-8">
                            <div className="mx-auto flex w-full max-w-64 flex-col items-center md:w-80 md:max-w-80">
                                <div className="w-full border-4 border-paper bg-paper p-2 shadow-xl shadow-ink/15">
                                    <img src={qr} alt={`QR de pago por ${money(payment.amount)}`} width={420} height={420} className="aspect-square w-full" />
                                </div>
                                {qr !== BLANK && (
                                    <a
                                        href={qr}
                                        download={`QR-${order.code}.png`}
                                        className="btn btn-denim mt-3 w-full"
                                    >
                                        <Download className="size-4 shrink-0" aria-hidden />
                                        Guardar imagen QR
                                    </a>
                                )}
                            </div>
                            <div className="min-w-0">
                                <p className="tag text-thread-dark">Escanea o carga desde tu banco</p>
                                <h2 className="mt-3 font-display text-3xl font-extrabold tracking-tight sm:text-4xl">
                                    Paga <span className="text-thread">{money(payment.amount)}</span>
                                </h2>
                                <p className="mt-2 text-sm text-ink-soft">
                                    Si pagas desde este mismo celular, toca <strong className="text-ink">Guardar imagen QR</strong> y súbela desde la app de tu banco.
                                </p>
                                {Number(payment.amount) < balance && (
                                    <p className="mt-2 text-sm text-ink-soft">
                                        Este QR cobra {money(payment.amount)} de los {money(order.balance)} que te faltan. Si querías abonar
                                        otro monto, espera que venza o mándanos tu comprobante.
                                    </p>
                                )}
                                <p className="mt-3 flex items-center gap-2 font-semibold">
                                    <span className="size-2.5 shrink-0 animate-breathe rounded-full bg-thread" aria-hidden />
                                    Esperando el pago…
                                </p>
                                <p className="mt-1 text-sm text-ink-soft">
                                    {lapsed ? 'El QR venció. Pide otro si todavía no pagaste.' : `El QR vence en ${minutes}:${seconds}.`}
                                </p>
                                <p className="mt-4 flex items-start gap-2 text-sm text-ink-soft">
                                    <ShieldCheck className="mt-0.5 size-4 shrink-0 text-moss" aria-hidden />
                                    <span>Consultamos al banco para confirmar; no necesitas avisar. Si en un minuto sigue esperando, envía tu comprobante.</span>
                                </p>
                                <button type="button" onClick={() => setShowVoucher(true)} className="btn btn-secondary mt-5 w-full sm:w-auto">
                                    Ya pagué: enviar mi comprobante
                                </button>
                            </div>
                        </div>
                    )}

                    {owes && showVoucher && payment?.status !== 'review' && (
                        <form
                            ref={voucherForm}
                            onSubmit={(event) => void (event.preventDefault(), sendVoucher())}
                            className="seam mt-8 grid grid-cols-1 gap-5 pt-8 md:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]"
                        >
                            <div className="min-w-0">
                                <h3 className="font-display text-xl font-bold">Tu comprobante</h3>
                                <p className="mt-1 text-sm text-ink-soft">
                                    Sube la captura o foto desde tu galería donde se vea el monto y el número de operación. Nos dices
                                    que abonaste <strong className="text-ink">{money(amount)}</strong>.
                                </p>
                            </div>
                            <div className="min-w-0 space-y-4">
                                <label className="block min-w-0">
                                    <span className="mb-1.5 block text-sm font-semibold">Imagen del comprobante</span>
                                    <input
                                        className="input overflow-hidden text-base file:mr-3 file:border-0 file:bg-linen file:px-3 file:py-1.5 file:text-sm file:font-semibold"
                                        type="file"
                                        name="voucher"
                                        accept="image/*"
                                        required
                                        onChange={(event) => {
                                            const file = event.target.files?.[0];
                                            setVoucherPreview((previous) => {
                                                if (previous) {
                                                    URL.revokeObjectURL(previous);
                                                }
                                                return file ? URL.createObjectURL(file) : null;
                                            });
                                        }}
                                    />
                                </label>
                                {voucherPreview && (
                                    <div className="border border-ink/15 bg-linen/40 p-2">
                                        <p className="mb-1.5 text-xs font-semibold text-ink-soft">Vista previa del comprobante:</p>
                                        <img
                                            src={voucherPreview}
                                            alt="Vista previa del comprobante seleccionado"
                                            className="max-h-64 w-full object-contain"
                                        />
                                    </div>
                                )}
                                {/* Saber a dónde pagó el cliente es lo que le dice a la
                                    tienda en qué cuenta buscar el dinero. */}
                                {chosen !== null ? (
                                    <input type="hidden" name="payment_method_id" value={chosen.id} />
                                ) : (
                                    methods.length > 0 && (
                                        <label className="block min-w-0">
                                            <span className="mb-1.5 block text-sm font-semibold">¿A dónde pagaste?</span>
                                            <select className="input" name="payment_method_id" defaultValue="">
                                                <option value="">Otro banco o otro QR</option>
                                                {methods.map((method) => (
                                                    <option key={method.id} value={method.id}>
                                                        {method.label}
                                                    </option>
                                                ))}
                                            </select>
                                        </label>
                                    )
                                )}
                                <label className="block min-w-0">
                                    <span className="mb-1.5 block text-sm font-semibold">
                                        Número de operación <span className="font-normal text-ink-soft">(opcional)</span>
                                    </span>
                                    <input className="input" name="note" maxLength={200} placeholder="Banco y número de la transferencia" />
                                </label>
                                <button type="submit" disabled={busy !== null} className="btn btn-primary w-full sm:w-auto">
                                    {busy === 'voucher' ? (
                                        <>
                                            <LoaderCircle className="size-4 shrink-0 animate-spin" aria-hidden />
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
        </div>
    );
}

/**
 * Cuánto va a abonar el cliente ahora. Casi todos los clientes de la tienda
 * pagan por partes, así que el monto es parte de elegir cómo pagar: los atajos
 * resuelven los dos casos de siempre —todo o la mitad— sin escribir nada en el
 * teclado del teléfono.
 */
function Installment({
    amount,
    balance,
    minimum,
    onChange,
}: {
    amount: string;
    balance: number;
    minimum: number;
    onChange: (amount: string) => void;
}) {
    const shortcuts = [
        { label: 'Todo', value: balance },
        { label: 'La mitad', value: Math.round((balance / 2) * 100) / 100 },
    ].filter((shortcut) => shortcut.value >= minimum && shortcut.value > 0);

    const chosen = Number(amount);
    const tooLittle = amount !== '' && chosen > 0 && chosen < minimum;
    const tooMuch = chosen > balance;

    return (
        <div className="mt-6 border border-ink/15 bg-linen/50 p-4 sm:p-5">
            <label htmlFor="abono" className="block font-display text-lg font-bold">
                ¿Cuánto vas a abonar?
            </label>
            <p className="mt-1 text-sm text-ink-soft">
                {minimum > 0
                    ? `Lo que quieras, desde ${money(minimum)} y hasta ${money(balance)}.`
                    : `Lo que quieras, hasta ${money(balance)}.`}
            </p>

            <div className="mt-3 flex flex-wrap items-center gap-2">
                <div className="flex min-w-0 flex-1 items-center border border-ink/25 bg-paper">
                    <span className="shrink-0 px-3 text-sm font-semibold text-ink-soft">Bs</span>
                    <input
                        id="abono"
                        name="abono"
                        type="number"
                        inputMode="decimal"
                        min={minimum > 0 ? minimum : 1}
                        max={balance}
                        step="0.01"
                        value={amount}
                        onChange={(event) => onChange(event.target.value)}
                        className="min-h-12 w-full min-w-0 bg-transparent py-2 pr-3 font-display text-xl font-bold tabular-nums outline-none"
                    />
                </div>
                {shortcuts.map((shortcut) => (
                    <button
                        key={shortcut.label}
                        type="button"
                        onClick={() => onChange(shortcut.value.toFixed(2))}
                        className="min-h-12 shrink-0 border border-ink/25 px-3.5 text-sm font-semibold transition-colors hover:border-ink hover:bg-linen"
                    >
                        {shortcut.label}
                    </button>
                ))}
            </div>

            {(tooLittle || tooMuch) && (
                <p role="alert" className="mt-2 text-sm font-semibold text-thread-dark">
                    {tooMuch ? `De este pedido solo falta ${money(balance)}.` : `El primer abono es de ${money(minimum)} o más.`}
                </p>
            )}
        </div>
    );
}

/**
 * Las instrucciones de una forma de pago que el cliente paga por su cuenta: el
 * QR para escanear, o los datos para dar de alta la cuenta en su banco. Lo que
 * tiene que copiar va en botones, porque escribir un número de cuenta a mano en
 * un teléfono es donde se pierde la venta.
 */
function Instructions({
    method,
    amount,
    code,
    onBack,
    onPaid,
}: {
    method: PaymentInstruction;
    amount: string;
    code: string;
    onBack: () => void;
    onPaid: () => void;
}) {
    const rows = [
        { label: 'Banco', value: method.bank, copy: false },
        { label: 'Titular', value: method.holder, copy: true },
        method.account ? { label: 'Número de cuenta', value: method.account, copy: true } : null,
        method.account_kind ? { label: 'Tipo de cuenta', value: method.account_kind, copy: false } : null,
        method.document ? { label: 'NIT o CI', value: method.document, copy: true } : null,
        { label: 'Monto exacto', value: amount, copy: true },
    ].filter((row): row is { label: string; value: string; copy: boolean } => row !== null);

    return (
        <div className="min-w-0">
            <button
                type="button"
                onClick={onBack}
                className="inline-flex min-h-11 items-center text-sm font-semibold text-ink-soft underline underline-offset-4 hover:text-thread-dark"
            >
                ← Elegir otra forma de pago
            </button>

            <h2 className="mt-3 font-display text-3xl font-extrabold tracking-tight break-words sm:text-4xl">
                {method.kind === 'qr' ? `Escanea el QR de ${method.bank}` : `Transfiere a ${method.bank}`}
            </h2>
            <p className="mt-2 text-ink-soft">
                Paga <strong className="text-ink">{money(amount)}</strong> exactos y después envíanos la foto del comprobante. Tu pedido es{' '}
                <strong className="text-ink">{code}</strong>.
            </p>

            {method.kind === 'qr' && method.image_url && (
                <div className="mx-auto mt-6 flex w-full max-w-64 flex-col items-center md:w-80 md:max-w-80">
                    <div className="w-full border-4 border-paper bg-paper p-2 shadow-xl shadow-ink/15">
                        <img src={method.image_url} alt={`QR de ${method.bank} para pagar`} className="w-full" />
                    </div>
                    <a
                        href={method.image_url}
                        download={`QR-${method.bank}-${code}.png`}
                        target="_blank"
                        rel="noreferrer"
                        className="btn btn-denim mt-3 w-full"
                    >
                        <Download className="size-4 shrink-0" aria-hidden />
                        Guardar imagen QR
                    </a>
                </div>
            )}

            <dl className="mt-6 divide-y divide-ink/10 border-y border-ink/15">
                {rows.map((row) => (
                    <div key={row.label} className="flex items-center justify-between gap-3 py-3">
                        <div className="min-w-0 flex-1 sm:flex sm:items-center sm:gap-3">
                            <dt className="text-xs font-semibold tracking-wider text-ink-soft uppercase sm:w-32 sm:shrink-0">{row.label}</dt>
                            <dd className="mt-0.5 min-w-0 flex-1 font-semibold [overflow-wrap:anywhere] sm:mt-0">
                                {row.label === 'Monto exacto' ? money(row.value) : row.value}
                            </dd>
                        </div>
                        {row.copy && <CopyButton value={row.value} label={row.label} />}
                    </div>
                ))}
            </dl>

            {method.note && <p className="mt-4 border border-ochre/40 bg-ochre/8 px-4 py-3 text-sm break-words">{method.note}</p>}

            <p className="mt-4 flex items-start gap-2 text-sm text-ink-soft">
                <ShieldCheck className="mt-0.5 size-4 shrink-0 text-moss" aria-hidden />
                <span>Este pago lo verificamos a mano: nadie lo confirma con el banco por nosotros, así que tu comprobante es lo que lo cierra.</span>
            </p>

            <button type="button" onClick={onPaid} className="btn btn-primary mt-6 w-full">
                Ya pagué: enviar mi comprobante
            </button>
        </div>
    );
}

/** Copia un dato al portapapeles y lo dice, porque sin aviso nadie sabe si funcionó. */
function CopyButton({ value, label }: { value: string; label: string }) {
    const [copied, setCopied] = useState(false);

    async function copy() {
        try {
            await navigator.clipboard.writeText(value);
            setCopied(true);
            window.setTimeout(() => setCopied(false), 2000);
        } catch {
            // Un navegador que no deja copiar no rompe nada: el dato está a la vista.
        }
    }

    return (
        <button
            type="button"
            onClick={() => void copy()}
            aria-label={`Copiar ${label}`}
            className="flex min-h-11 shrink-0 items-center gap-1.5 border border-ink/25 px-3.5 py-2 text-sm font-semibold transition-colors hover:border-ink hover:bg-linen"
        >
            {copied ? (
                <>
                    <Check className="size-4 text-moss" aria-hidden />
                    Copiado
                </>
            ) : (
                <>
                    <Copy className="size-4" aria-hidden />
                    Copiar
                </>
            )}
        </button>
    );
}

/** Cómo llama la tienda a un paquete de tantas unidades. */
function packLabel(units: number): string {
    if (units === 3) {
        return 'cuarta';
    }

    return units === 6 ? 'media docena' : 'docena';
}
