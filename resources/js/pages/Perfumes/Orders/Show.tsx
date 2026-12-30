import { Form, Link, usePage } from '@inertiajs/react';
import { CheckCircle2, MessageCircle } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    Field,
    Input,
    List,
    PageHeader,
    Select,
    Thumb,
    useConfirm,
    type Column,
} from '@/components/ui';
import {
    balanceOf,
    dateTime,
    money,
    orderCode,
    orderState,
    paymentModeLabel,
    paymentStatus,
    useAsset,
    whatsapp,
    type Asset,
} from '@/lib/format';
import type { Order, OrderItem, PaymentMethod } from '@/types';

type Props = {
    order: Order;
    paymentMethods: PaymentMethod[];
};

export default function Show({ order, paymentMethods }: Props) {
    const asset = useAsset();
    const { storefront } = usePage().props;
    const confirmCancel = useConfirm('¿Cancelar el pedido? El stock de los perfumes volverá a estar disponible.');
    const confirmUndo = useConfirm('¿Marcar este pedido nuevamente como pendiente de entrega?');

    const items = order.items ?? [];
    const payments = (order.payments ?? []).slice().sort((a, b) => b.id - a.id);
    const balance = balanceOf(order);
    const state = orderState(order);

    const totalCost = items.reduce(
        (sum, item) => sum + (item.cost_unit_price ? Number(item.cost_unit_price) * item.quantity : 0),
        0,
    );
    const hasCost = items.some((item) => item.cost_unit_price !== null && item.cost_unit_price !== undefined);
    const netProfit = hasCost ? Number(order.total) - totalCost : null;

    const wa = whatsapp(order.customer_phone, buildMessage(order, storefront));

    return (
        <AppLayout title={`Pedido ${orderCode(order.id)}`}>
            <PageHeader
                title={orderCode(order.id)}
                description={`Perfumería · Creado el ${dateTime(order.created_at)}`}
                actions={
                    <>
                        <Button href="/perfumes/orders">Volver a pedidos</Button>
                        {order.status !== 'cancelled' && !order.delivered_at && balance === 0 && (
                            <Form action={`/perfumes/orders/${order.id}/delivery`} method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="primary" disabled={processing}>
                                        Marcar entregado
                                    </Button>
                                )}
                            </Form>
                        )}
                        {order.status === 'pending' && (
                            <Form action={`/perfumes/orders/${order.id}/cancel`} method="post" onBefore={confirmCancel}>
                                {({ processing }) => (
                                    <Button type="submit" variant="danger" disabled={processing}>
                                        Cancelar pedido
                                    </Button>
                                )}
                            </Form>
                        )}
                    </>
                }
            />

            <div className="mb-6 flex flex-wrap items-center gap-3">
                <Badge tone={state.tone}>{state.label}</Badge>
                <Badge tone={order.payment_mode === 'on_delivery' ? 'ochre' : 'denim'}>
                    {paymentModeLabel[order.payment_mode ?? 'prepaid']}
                </Badge>
                {order.delivered_at && <Badge tone="moss">Entregado</Badge>}
                {order.price_agreement && (
                    <Link
                        href={`/perfumes/agreements/${order.price_agreement.id}`}
                        className="text-sm font-semibold text-thread-dark underline underline-offset-4"
                    >
                        Acuerdo {order.price_agreement.code}
                    </Link>
                )}
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                <div className="space-y-6">
                    <Card title="Perfumes del pedido">
                        <div className="-mx-4 -mt-4 md:m-0">
                            <List items={items} columns={lines(asset)} itemKey={(item) => item.id} />
                        </div>
                        <dl className="mt-4 space-y-2 border-t border-ink/15 pt-4 text-sm">
                            {order.original_total && Number(order.discount_amount ?? 0) > 0 && (
                                <>
                                    <div className="flex justify-between gap-4">
                                        <dt className="text-ink-soft">Precio normal</dt>
                                        <dd className="tabular-nums line-through">{money(order.original_total)}</dd>
                                    </div>
                                    <div className="flex justify-between gap-4">
                                        <dt className="text-moss">Rebaja acordada</dt>
                                        <dd className="font-semibold text-moss tabular-nums">
                                            − {money(order.discount_amount)}
                                        </dd>
                                    </div>
                                </>
                            )}
                            <div className="flex items-baseline justify-between gap-4">
                                <dt className="font-semibold text-ink">Total del pedido</dt>
                                <dd className="font-display text-2xl font-bold tabular-nums">{money(order.total)}</dd>
                            </div>
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Cobrado / Saldo</dt>
                                <dd className="font-semibold tabular-nums">
                                    {money(order.paid_amount)} · falta{' '}
                                    <span className={balance > 0 ? 'text-thread-dark' : 'text-moss'}>
                                        {money(balance)}
                                    </span>
                                </dd>
                            </div>
                            {hasCost && netProfit !== null && (
                                <div className="flex justify-between gap-4 border-t border-ink/10 pt-2">
                                    <dt className="text-ink-soft">Costo / Ganancia real</dt>
                                    <dd className="font-semibold tabular-nums">
                                        {money(totalCost)} ·{' '}
                                        <span className={netProfit >= 0 ? 'text-moss' : 'text-thread-dark'}>
                                            {money(netProfit)}
                                        </span>
                                    </dd>
                                </div>
                            )}
                        </dl>
                    </Card>

                    {order.status !== 'cancelled' && balance > 0 && (
                        <Card title="Cobrar y entregar en persona">
                            <p className="mb-4 text-sm text-ink-soft">
                                Cuando entregues el perfume en Cochabamba y recibas el pago ({money(balance)}), registra
                                el cobro y la entrega en un toque.
                            </p>
                            <Form action={`/perfumes/orders/${order.id}/settle`} method="post" className="space-y-4">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <Field label="Cómo pagó (opcional)" error={errors.payment_method_id}>
                                                <Select name="payment_method_id" defaultValue="">
                                                    <option value="">Efectivo / QR en mano</option>
                                                    {paymentMethods.map((m) => (
                                                        <option key={m.id} value={m.id}>
                                                            {m.bank} · {m.holder}
                                                        </option>
                                                    ))}
                                                </Select>
                                            </Field>
                                            <Field label="Nota (opcional)" error={errors.note}>
                                                <Input name="note" placeholder="Ej: Efectivo en El Prado" />
                                            </Field>
                                        </div>
                                        <Button type="submit" variant="primary" disabled={processing}>
                                            <CheckCircle2 className="size-4" aria-hidden />
                                            {processing
                                                ? 'Registrando…'
                                                : `Cobrar ${money(balance)} y marcar entregado`}
                                        </Button>
                                    </>
                                )}
                            </Form>
                        </Card>
                    )}

                    {order.status === 'pending' && balance > 0 && (
                        <Card title="Aplicar rebaja acordada">
                            <p className="mb-3 text-sm text-ink-soft">
                                Si acordaste bajar aún más el precio de este pedido antes de cobrarlo, ajusta el total
                                aquí.
                            </p>
                            <Form action={`/perfumes/orders/${order.id}/discount`} method="post" className="space-y-3">
                                {({ errors, processing }) => (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <Field label="Nuevo total acordado (Bs)" error={errors.new_total}>
                                                <Input
                                                    name="new_total"
                                                    type="text"
                                                    inputMode="decimal"
                                                    required
                                                    placeholder="210.00"
                                                />
                                            </Field>
                                            <Field label="Motivo / nota (opcional)" error={errors.note}>
                                                <Input name="note" placeholder="Acuerdo por WhatsApp" />
                                            </Field>
                                        </div>
                                        <Button type="submit" size="sm" disabled={processing}>
                                            Aplicar rebaja
                                        </Button>
                                    </>
                                )}
                            </Form>
                        </Card>
                    )}
                </div>

                <div className="space-y-6">
                    <Card title="Entrega personal">
                        <p className="text-sm text-ink-soft">
                            {order.delivered_at
                                ? `Entregado el ${dateTime(order.delivered_at)}.`
                                : `Pendiente de entrega personal en ${order.customer_city ?? 'Cochabamba'}.`}
                        </p>
                        {order.delivery_option_name && (
                            <div className="mt-3 border-l-2 border-denim bg-denim/6 px-3 py-2 text-sm">
                                <span className="block text-xs font-semibold text-ink-soft uppercase">
                                    Punto elegido
                                </span>
                                <span className="block font-semibold">{order.delivery_option_name}</span>
                                {order.delivery_option_detail && (
                                    <span className="block text-xs text-ink-soft">{order.delivery_option_detail}</span>
                                )}
                            </div>
                        )}
                        {order.delivery_note && (
                            <p className="mt-3 border-l-2 border-thread bg-linen/70 px-3 py-2 text-sm">
                                <span className="block text-xs font-semibold text-ink-soft uppercase">Aclaración</span>
                                {order.delivery_note}
                            </p>
                        )}
                        {wa && (
                            <Button href={wa} variant="secondary" className="mt-4 w-full">
                                <MessageCircle className="size-4" aria-hidden />
                                Coordinar por WhatsApp
                            </Button>
                        )}
                        {order.delivered_at && (
                            <Form
                                action={`/perfumes/orders/${order.id}/delivery`}
                                method="delete"
                                onBefore={confirmUndo}
                                className="mt-4 border-t border-ink/15 pt-4"
                            >
                                {({ processing }) => (
                                    <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                        Deshacer entrega
                                    </Button>
                                )}
                            </Form>
                        )}
                    </Card>

                    <Card title="Cliente">
                        <dl className="space-y-2 text-sm">
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Nombre</dt>
                                <dd className="font-semibold">{order.customer_name}</dd>
                            </div>
                            {order.customer_phone && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">WhatsApp</dt>
                                    <dd className="font-semibold">{order.customer_phone}</dd>
                                </div>
                            )}
                            {order.customer_city && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Ciudad</dt>
                                    <dd className="font-semibold">{order.customer_city}</dd>
                                </div>
                            )}
                        </dl>
                    </Card>

                    <Card title="Pagos y comprobantes">
                        {payments.length === 0 ? (
                            <p className="text-sm text-ink-soft">
                                {order.payment_mode === 'on_delivery'
                                    ? 'Pago contra entrega: usa el botón «Cobrar y marcar entregado» cuando lo entregues.'
                                    : 'Todavía no se registró ningún pago.'}
                            </p>
                        ) : (
                            <ol className="space-y-3">
                                {payments.map((payment) => (
                                    <li key={payment.id} className="border border-ink/15 p-3 text-sm">
                                        <div className="flex items-center justify-between gap-3">
                                            <Badge tone={paymentStatus[payment.status].tone}>
                                                {paymentStatus[payment.status].label}
                                            </Badge>
                                            <span className="font-semibold tabular-nums">{money(payment.amount)}</span>
                                        </div>
                                        <p className="mt-1.5 text-xs text-ink-soft">{dateTime(payment.created_at)}</p>
                                        {payment.voucher_note && <p className="mt-1 text-xs">{payment.voucher_note}</p>}
                                        {payment.status === 'review' && (
                                            <div className="mt-3 space-y-3 border-t border-ink/10 pt-3">
                                                <a
                                                    href={`/perfumes/payments/${payment.id}/voucher`}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="inline-block text-xs font-semibold text-thread-dark underline underline-offset-4"
                                                >
                                                    Ver comprobante subido ↗
                                                </a>
                                                <div className="flex flex-wrap gap-2">
                                                    <Form
                                                        action={`/perfumes/payments/${payment.id}/verification`}
                                                        method="post"
                                                        className="flex flex-wrap items-center gap-1.5"
                                                    >
                                                        {({ errors, processing }) => (
                                                            <>
                                                                <Input
                                                                    type="number"
                                                                    name="amount"
                                                                    aria-label="Monto que llegó"
                                                                    min="0.01"
                                                                    max={balance}
                                                                    step="0.01"
                                                                    inputMode="decimal"
                                                                    defaultValue={payment.amount}
                                                                    required
                                                                    className="w-28 text-xs"
                                                                />
                                                                <Button
                                                                    type="submit"
                                                                    size="sm"
                                                                    variant="primary"
                                                                    disabled={processing}
                                                                >
                                                                    Confirmar pago
                                                                </Button>
                                                                {errors.amount && (
                                                                    <p className="w-full text-xs text-thread-dark">
                                                                        {errors.amount}
                                                                    </p>
                                                                )}
                                                            </>
                                                        )}
                                                    </Form>
                                                    <Form
                                                        action={`/perfumes/payments/${payment.id}/rejection`}
                                                        method="post"
                                                        className="flex flex-1 gap-1.5"
                                                    >
                                                        {({ processing }) => (
                                                            <>
                                                                <Input
                                                                    name="reason"
                                                                    required
                                                                    placeholder="Motivo de rechazo"
                                                                    className="min-w-0 flex-1 text-xs"
                                                                />
                                                                <Button
                                                                    type="submit"
                                                                    size="sm"
                                                                    variant="danger"
                                                                    disabled={processing}
                                                                >
                                                                    Rechazar
                                                                </Button>
                                                            </>
                                                        )}
                                                    </Form>
                                                </div>
                                            </div>
                                        )}
                                    </li>
                                ))}
                            </ol>
                        )}
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}

function lines(asset: Asset): Column<OrderItem>[] {
    return [
        {
            label: '',
            slot: 'media',
            className: 'w-14',
            cell: (item) => (
                <Thumb
                    src={asset(item.product?.images?.[0]?.path)}
                    alt={item.product_name}
                    className="size-14 md:size-12"
                />
            ),
        },
        {
            label: 'Perfume',
            slot: 'title',
            cell: (item) => (
                <>
                    {item.product_name}
                    <span className="block text-xs font-normal text-ink-soft">{item.size}</span>
                </>
            ),
        },
        {
            label: 'Precio',
            slot: 'none',
            className: 'tabular-nums',
            cell: (item) => (
                <>
                    {money(item.unit_price)}
                    {item.original_unit_price && Number(item.original_unit_price) > Number(item.unit_price) && (
                        <span className="block text-xs text-ink-soft line-through">
                            {money(item.original_unit_price)}
                        </span>
                    )}
                </>
            ),
        },
        { label: 'Cant.', slot: 'none', className: 'tabular-nums', cell: (item) => item.quantity },
        { label: 'Subtotal', slot: 'amount', className: 'tabular-nums', cell: (item) => money(item.subtotal) },
    ];
}

function buildMessage(order: Order, storefront: string): string {
    const code = orderCode(order.id);
    if (order.delivered_at) {
        return `Hola ${order.customer_name}, gracias por tu compra de perfumería ${code}. ¡Que disfrutes tu perfume!`;
    }
    if (order.payment_mode === 'on_delivery') {
        const where = order.delivery_option_name ? ` en ${order.delivery_option_name}` : ' en Cochabamba';
        return `Hola ${order.customer_name}, recibimos tu pedido de perfumería ${code} por ${money(order.total)} (pago contra entrega${where}). ¿Qué día y horario te queda bien para la entrega?`;
    }
    if (order.status === 'paid') {
        const where = order.delivery_option_name ? ` (${order.delivery_option_name})` : '';
        return `Hola ${order.customer_name}, confirmamos tu pago de ${code}. Coordinamos tu entrega personal en Cochabamba${where}. ¿Qué horario te queda bien?`;
    }

    return `Hola ${order.customer_name}, tu pedido de perfumería ${code} por ${money(order.total)} está reservado. Puedes verlo aquí: ${storefront}/pedidos/buscar`;
}
