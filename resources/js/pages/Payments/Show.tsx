import { Form, Link } from '@inertiajs/react';
import { Banknote, Check, ShieldCheck, X } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    Field,
    Input,
    List,
    PageHeader,
    Textarea,
    Thumb,
    useConfirm,
    type Column,
} from '@/components/ui';
import {
    useAsset,
    balanceOf,
    dateTime,
    money,
    orderCode,
    orderState,
    paymentKind,
    paymentStatus,
    type Asset,
} from '@/lib/format';
import type { OrderItem, Payment } from '@/types';

const simulations = [
    { outcome: 'paid', label: 'Cobro exitoso', hint: 'El cliente paga el monto exacto' },
    { outcome: 'underpaid', label: 'Monto menor', hint: 'Falta dinero: va a revisión' },
    { outcome: 'rejected', label: 'Rechazo', hint: 'El banco rechaza el cobro' },
];

/** Lo que el cliente está pagando, línea por línea. */
function lines(asset: Asset): Column<OrderItem>[] {
    return [
        {
            label: '',
            slot: 'media',
            className: 'w-14',
            cell: (line) => (
                <Thumb
                    src={asset(line.product?.images?.[0]?.path)}
                    alt={line.product_name}
                    className="size-14 md:size-12"
                />
            ),
        },
        { label: 'Producto', slot: 'title', cell: (line) => line.product_name },
        {
            label: 'Talla',
            cell: (line) => (
                <>
                    {line.size}
                    <span className="md:hidden"> · {line.quantity} unidades</span>
                </>
            ),
        },
        { label: 'Cant.', slot: 'none', className: 'tabular-nums', cell: (line) => line.quantity },
        { label: 'Subtotal', slot: 'amount', className: 'tabular-nums', cell: (line) => money(line.subtotal) },
    ];
}

export default function Show({
    payment,
    sandbox,
    hasVoucher,
}: {
    payment: Payment;
    sandbox: boolean;
    hasVoucher: boolean;
}) {
    const asset = useAsset();
    const order = payment.order;
    // El saldo que el pedido tiene antes de este abono: es el techo del monto
    // que se puede confirmar.
    const balance = order ? balanceOf(order) : Number(payment.amount);
    const confirmVerify = useConfirm('¿Confirmar que el dinero llegó? Se suma a la cuenta del pedido.');
    const confirmReject = useConfirm('¿Rechazar el pago? El cliente podrá intentar de nuevo.');
    const open = payment.status === 'pending' || payment.status === 'review';

    return (
        <AppLayout title={`Pago de ${orderCode(payment.order_id)}`}>
            <PageHeader
                title={`Pago #${payment.id}`}
                description={`Del pedido ${orderCode(payment.order_id)}${order ? ` · ${order.customer_name}` : ''}`}
                actions={
                    <>
                        <Button href="/payments?status=review">Volver a verificaciones</Button>
                        {order && <Button href={`/orders/${order.id}`}>Ver pedido</Button>}
                    </>
                }
            />

            {payment.status === 'review' && (
                <div className="seam mb-6 flex items-start gap-3 bg-thread/8 px-5 py-4">
                    <ShieldCheck className="size-5 shrink-0 text-thread-dark" aria-hidden />
                    <div>
                        <p className="font-display text-lg font-bold text-thread-dark">
                            Este pago necesita tu decisión
                        </p>
                        <p className="text-sm text-ink">
                            {payment.review_reason} Revisa el comprobante o tu cuenta, y márcalo como verificado o
                            recházalo.
                        </p>
                    </div>
                </div>
            )}

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                <Card title="Pedido">
                    <div className="-mx-4 -mt-4 md:m-0">
                        <List items={order?.items ?? []} columns={lines(asset)} itemKey={(line) => line.id} />
                    </div>
                    <dl className="mt-4 space-y-1.5 border-t border-ink/15 pt-4 text-sm">
                        <div className="flex justify-between gap-4">
                            <dt className="text-ink-soft">Cliente</dt>
                            <dd className="font-semibold">{order?.customer_name}</dd>
                        </div>
                        <div className="flex justify-between gap-4">
                            <dt className="text-ink-soft">Correo</dt>
                            <dd className="font-semibold">{order?.customer_email}</dd>
                        </div>
                        {order && (
                            <>
                                <div className="flex justify-between gap-4 pt-2">
                                    <dt className="text-ink-soft">Total del pedido</dt>
                                    <dd className="font-semibold tabular-nums">{money(order.total)}</dd>
                                </div>
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Ya abonado</dt>
                                    <dd className="font-semibold tabular-nums">{money(order.paid_amount)}</dd>
                                </div>
                                <div className="flex items-baseline justify-between gap-4 border-t border-ink/15 pt-2">
                                    <dt className="text-ink-soft">Saldo por cobrar</dt>
                                    <dd className="font-display text-2xl font-bold tabular-nums">{money(balance)}</dd>
                                </div>
                                <div className="flex items-center gap-2 pt-1">
                                    <dt className="text-ink-soft">Estado</dt>
                                    <dd>
                                        <Badge tone={orderState(order).tone}>{orderState(order).label}</Badge>
                                    </dd>
                                </div>
                            </>
                        )}
                    </dl>
                </Card>

                <div className="space-y-6">
                    <Card title="El pago">
                        <div className="flex items-center justify-between">
                            <Badge tone={paymentStatus[payment.status].tone}>
                                {paymentStatus[payment.status].label}
                            </Badge>
                            <span className="font-display text-2xl font-bold tabular-nums">
                                {money(payment.amount)}
                            </span>
                        </div>
                        <p className="mt-2 text-sm text-ink-soft">
                            {paymentKind[payment.kind]} · {paymentStatus[payment.status].hint}
                        </p>

                        <dl className="mt-4 space-y-1.5 border-t border-ink/15 pt-4 text-sm">
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Iniciado</dt>
                                <dd>{dateTime(payment.created_at)}</dd>
                            </div>
                            {payment.qr_payload && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Vigencia del QR</dt>
                                    <dd>{dateTime(payment.expires_at)}</dd>
                                </div>
                            )}
                            {payment.paid_at && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Confirmado</dt>
                                    <dd>{dateTime(payment.paid_at)}</dd>
                                </div>
                            )}
                            {payment.payment_method && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Pagó a</dt>
                                    <dd className="text-right">
                                        {payment.payment_method.bank}
                                        {payment.payment_method.account && (
                                            <span className="block font-mono text-xs text-ink-soft">
                                                {payment.payment_method.account}
                                            </span>
                                        )}
                                    </dd>
                                </div>
                            )}
                            {payment.reviewed_by && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Revisado por</dt>
                                    <dd>
                                        {payment.reviewed_by.name} · {dateTime(payment.reviewed_at)}
                                    </dd>
                                </div>
                            )}
                        </dl>

                        {payment.review_reason && (
                            <p className="mt-4 border border-thread/40 bg-thread/8 px-3 py-2 text-sm">
                                <strong className="font-semibold text-thread-dark">Para revisar:</strong>{' '}
                                {payment.review_reason}
                            </p>
                        )}
                        {payment.rejection_reason && (
                            <p className="mt-4 border border-ink/20 bg-linen px-3 py-2 text-sm">
                                <strong className="font-semibold">Rechazado:</strong> {payment.rejection_reason}
                            </p>
                        )}

                        {hasVoucher && (
                            <figure className="mt-4">
                                <figcaption className="mb-2 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                    Comprobante del cliente{payment.voucher_note ? ` · ${payment.voucher_note}` : ''}
                                </figcaption>
                                <a href={`/payments/${payment.id}/voucher`} target="_blank" rel="noopener">
                                    <img
                                        src={`/payments/${payment.id}/voucher`}
                                        alt="Comprobante de pago enviado por el cliente"
                                        className="w-full border border-ink/20 bg-linen object-contain transition-opacity hover:opacity-80"
                                    />
                                </a>
                            </figure>
                        )}
                    </Card>

                    {sandbox && payment.status === 'pending' && (
                        <Card title="Banco sandbox">
                            <p className="mb-3 text-xs text-ink-soft">
                                Actúa como la app del banco del cliente y di qué pasó con el cobro.
                            </p>
                            <div className="space-y-2">
                                {simulations.map((simulation) => (
                                    <Form
                                        key={simulation.outcome}
                                        action={`/payments/${payment.id}/sandbox`}
                                        method="post"
                                    >
                                        {({ processing }) => (
                                            <>
                                                <input type="hidden" name="outcome" value={simulation.outcome} />
                                                <Button
                                                    type="submit"
                                                    disabled={processing}
                                                    className="w-full justify-between"
                                                >
                                                    <span className="flex items-center gap-2">
                                                        <Banknote className="size-4" aria-hidden />
                                                        {simulation.label}
                                                    </span>
                                                    <span className="text-xs font-normal text-ink-soft">
                                                        {simulation.hint}
                                                    </span>
                                                </Button>
                                            </>
                                        )}
                                    </Form>
                                ))}
                            </div>
                        </Card>
                    )}

                    {open ? (
                        <Card title="Tu decisión">
                            <Form
                                action={`/payments/${payment.id}/verification`}
                                method="post"
                                onBefore={confirmVerify}
                            >
                                {({ errors, processing }) => (
                                    <>
                                        {/* El cliente declara un monto y el comprobante
                                            muestra otro: acá se anota el que llegó. */}
                                        <Field
                                            label="Monto que llegó"
                                            error={errors.amount}
                                            hint={`El cliente declaró ${money(payment.amount)}. Como máximo, el saldo de ${money(balance)}.`}
                                        >
                                            <Input
                                                type="number"
                                                name="amount"
                                                min="0.01"
                                                max={balance}
                                                step="0.01"
                                                inputMode="decimal"
                                                defaultValue={payment.amount}
                                                required
                                            />
                                        </Field>
                                        <Button
                                            type="submit"
                                            variant="primary"
                                            disabled={processing}
                                            className="mt-3 w-full"
                                        >
                                            <Check className="size-4" aria-hidden />
                                            Confirmar el abono
                                        </Button>
                                    </>
                                )}
                            </Form>
                            <Form action={`/payments/${payment.id}/rejection`} method="post" onBefore={confirmReject}>
                                {({ errors, processing }) => (
                                    <div className="mt-4 border-t border-ink/15 pt-4">
                                        <Field
                                            label="Motivo del rechazo"
                                            error={errors.reason}
                                            hint="El cliente lo verá en su pantalla de pago."
                                        >
                                            <Textarea
                                                name="reason"
                                                rows={3}
                                                required
                                                placeholder="No figura el depósito en la cuenta…"
                                            />
                                        </Field>
                                        <Button
                                            type="submit"
                                            variant="danger"
                                            disabled={processing}
                                            className="mt-3 w-full"
                                        >
                                            <X className="size-4" aria-hidden />
                                            Rechazar pago
                                        </Button>
                                    </div>
                                )}
                            </Form>
                        </Card>
                    ) : (
                        <p className="seam pt-4 text-sm text-ink-soft">
                            Este pago ya está resuelto.{' '}
                            <Link
                                href="/payments?status=review"
                                className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                            >
                                Volver a la fila de verificación
                            </Link>
                        </p>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}
