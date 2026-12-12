import { Form, Link, usePage } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, List, PageHeader, Thumb, useConfirm, type Column } from '@/components/ui';
import { useAsset, dateTime, money, orderCode, orderStatus, paymentStatus, whatsapp, type Asset } from '@/lib/format';
import type { Order, OrderItem } from '@/types';

export default function Show({ order }: { order: Order }) {
    const asset = useAsset();
    const { storefront } = usePage().props;
    const confirmCancel = useConfirm(
        '¿Cancelar el pedido? El stock vuelve a estar disponible y el cliente ya no podrá pagarlo.',
    );
    const confirmUndo = useConfirm('¿Deshacer la entrega? El pedido vuelve a la lista de los que faltan llevar.');
    const items = order.items ?? [];
    const payments = (order.payments ?? []).slice().sort((a, b) => b.id - a.id);
    // Casi ningún cliente tiene correo: cobrar y coordinar la entrega se hace
    // por WhatsApp, así que el mensaje va escrito para no redactarlo cada vez.
    const chat = whatsapp(order.customer_phone, chatMessage(order, storefront));

    return (
        <AppLayout title={`Pedido ${orderCode(order.id)}`}>
            <PageHeader
                title={orderCode(order.id)}
                description={`Creado el ${dateTime(order.created_at)}`}
                actions={
                    <>
                        <Button href="/orders">Volver a pedidos</Button>
                        {order.status === 'paid' && !order.delivered_at && (
                            <Form action={`/orders/${order.id}/delivery`} method="post">
                                {({ processing }) => (
                                    <Button type="submit" variant="primary" disabled={processing}>
                                        Marcar entregado
                                    </Button>
                                )}
                            </Form>
                        )}
                        {order.status === 'pending' && (
                            <Form action={`/orders/${order.id}/cancel`} method="post" onBefore={confirmCancel}>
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
                <Badge tone={orderStatus[order.status].tone}>{orderStatus[order.status].label}</Badge>
                {payments[0] && (
                    <Badge tone={paymentStatus[payments[0].status].tone}>
                        Pago: {paymentStatus[payments[0].status].label}
                    </Badge>
                )}
                {order.delivered_at && <Badge tone="denim">Entregado</Badge>}
                {order.paid_at && <span className="text-sm text-ink-soft">Pagado el {dateTime(order.paid_at)}</span>}
                {order.cancelled_at && (
                    <span className="text-sm text-ink-soft">Cancelado el {dateTime(order.cancelled_at)}</span>
                )}
                {order.delivered_at && (
                    <span className="text-sm text-ink-soft">Entregado el {dateTime(order.delivered_at)}</span>
                )}
            </div>

            <div className="grid grid-cols-1 items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                <Card title="Productos" className="min-w-0">
                    <div className="-mx-4 -mt-4 md:m-0">
                        <List items={items} columns={lines(asset)} itemKey={(item) => item.id} />
                    </div>
                    <div className="mt-4 flex items-baseline justify-between gap-4 border-t border-ink/15 pt-4">
                        <span className="text-sm text-ink-soft">Total del pedido</span>
                        <span className="font-display text-2xl font-bold tabular-nums">{money(order.total)}</span>
                    </div>
                </Card>

                <div className="min-w-0 space-y-6">
                    <Card title="Entrega">
                        <p className="text-sm text-ink-soft">{deliveryNote(order)}</p>
                        {order.delivery_option_name && (
                            <div className="mt-3 border-l-2 border-denim bg-denim/6 px-3 py-2 text-sm text-ink">
                                <span className="block text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                    Opción elegida
                                </span>
                                <span className="block font-semibold">{order.delivery_option_name}</span>
                                {order.delivery_option_detail && (
                                    <span className="mt-0.5 block text-xs text-ink-soft">
                                        {order.delivery_option_detail}
                                    </span>
                                )}
                            </div>
                        )}
                        {order.delivery_note && (
                            <p className="mt-3 border-l-2 border-thread bg-linen/70 px-3 py-2 text-sm text-ink">
                                <span className="block text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                    Aclaración del cliente
                                </span>
                                {order.delivery_note}
                            </p>
                        )}

                        {chat ? (
                            <Button href={chat} variant="secondary" className="mt-3">
                                Escribirle por WhatsApp
                            </Button>
                        ) : (
                            <p className="mt-3 text-sm text-ink-soft">
                                Este pedido no dejó un número de WhatsApp al que escribir.
                            </p>
                        )}

                        {order.delivered_at && (
                            <Form
                                action={`/orders/${order.id}/delivery`}
                                method="delete"
                                onBefore={confirmUndo}
                                className="mt-4 border-t border-ink/15 pt-4"
                            >
                                {({ processing }) => (
                                    <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                        Deshacer la entrega
                                    </Button>
                                )}
                            </Form>
                        )}
                    </Card>

                    <Card title="Cliente">
                        <dl className="space-y-2 text-sm">
                            <div className="flex justify-between gap-4">
                                <dt className="shrink-0 text-ink-soft">Nombre</dt>
                                <dd className="min-w-0 text-right font-semibold [overflow-wrap:anywhere]">
                                    {order.customer_name}
                                </dd>
                            </div>
                            {order.customer_phone && (
                                <div className="flex justify-between gap-4">
                                    <dt className="shrink-0 text-ink-soft">Teléfono</dt>
                                    <dd className="min-w-0 text-right font-semibold">{order.customer_phone}</dd>
                                </div>
                            )}
                            {order.customer_email && (
                                <div className="flex justify-between gap-4">
                                    <dt className="shrink-0 text-ink-soft">Correo</dt>
                                    <dd className="min-w-0 text-right font-semibold [overflow-wrap:anywhere]">
                                        {order.customer_email}
                                    </dd>
                                </div>
                            )}
                            {order.customer_ci && (
                                <div className="flex justify-between gap-4">
                                    <dt className="shrink-0 text-ink-soft">CI</dt>
                                    <dd className="min-w-0 text-right font-semibold">{order.customer_ci}</dd>
                                </div>
                            )}
                            {order.customer_city && (
                                <div className="flex justify-between gap-4">
                                    <dt className="shrink-0 text-ink-soft">Ciudad</dt>
                                    <dd className="min-w-0 text-right font-semibold">{order.customer_city}</dd>
                                </div>
                            )}
                            <div className="flex justify-between gap-4">
                                <dt className="shrink-0 text-ink-soft">Cuenta</dt>
                                <dd className="min-w-0 text-right font-semibold">
                                    {order.user_id ? 'Con cuenta' : 'Sin cuenta'}
                                </dd>
                            </div>
                        </dl>
                    </Card>

                    <Card title="Pagos">
                        {payments.length === 0 ? (
                            <p className="text-sm text-ink-soft">El cliente todavía no inició ningún pago.</p>
                        ) : (
                            <ol className="space-y-3">
                                {payments.map((payment) => (
                                    <li key={payment.id} className="border border-ink/15 p-3">
                                        <div className="flex items-center justify-between gap-3">
                                            <Badge tone={paymentStatus[payment.status].tone}>
                                                {paymentStatus[payment.status].label}
                                            </Badge>
                                            <span className="font-semibold tabular-nums">{money(payment.amount)}</span>
                                        </div>
                                        <p className="mt-2 text-xs text-ink-soft">{dateTime(payment.created_at)}</p>
                                        {payment.review_reason && (
                                            <p className="mt-1 text-sm">{payment.review_reason}</p>
                                        )}
                                        {payment.rejection_reason && (
                                            <p className="mt-1 text-sm text-ink-soft">
                                                Motivo: {payment.rejection_reason}
                                            </p>
                                        )}
                                        <Link
                                            href={`/payments/${payment.id}`}
                                            className="mt-2 inline-block text-sm font-semibold text-thread-dark underline-offset-4 hover:underline"
                                        >
                                            Revisar pago
                                        </Link>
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

/** Las líneas del pedido: en el celular, una tarjeta con la foto, la talla y su
    subtotal; en el escritorio, la tabla de siempre. */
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
            label: 'Producto',
            slot: 'title',
            cell: (item) => (
                <>
                    {item.product_name}
                    {item.pack_units !== null && (
                        <span className="block text-xs font-normal text-ink-soft">
                            Parte de un paquete de {item.pack_units}
                        </span>
                    )}
                </>
            ),
        },
        {
            label: 'Talla',
            cell: (item) => (
                <>
                    {item.size}
                    <span className="md:hidden">
                        {' '}
                        · {item.quantity} × {money(item.unit_price)}
                    </span>
                </>
            ),
        },
        { label: 'Precio', slot: 'none', className: 'tabular-nums', cell: (item) => money(item.unit_price) },
        { label: 'Cant.', slot: 'none', className: 'tabular-nums', cell: (item) => item.quantity },
        { label: 'Subtotal', slot: 'amount', className: 'tabular-nums', cell: (item) => money(item.subtotal) },
    ];
}

/** En qué está la entrega, que es lo último que le falta a una venta. */
function deliveryNote(order: Order): string {
    if (order.status === 'cancelled') {
        return 'El pedido se canceló: no hay nada que entregar.';
    }
    if (order.delivered_at) {
        return `Entregado el ${dateTime(order.delivered_at)}.`;
    }
    if (order.status === 'paid') {
        return `Pagado y pendiente de entrega${where(order)}. Escríbele para coordinar el horario.`;
    }

    return 'Falta el pago. El stock sigue reservado hasta que el pedido caduque.';
}

/** El mensaje que le toca a este pedido: cobrarlo, coordinar la entrega o agradecer. */
function chatMessage(order: Order, storefront: string): string {
    const code = orderCode(order.id);

    if (order.delivered_at) {
        return `Hola ${order.customer_name}, gracias por tu compra ${code}. ¿Te quedó bien todo?`;
    }
    if (order.status === 'paid') {
        if (order.delivery_option_name) {
            return `Hola ${order.customer_name}, recibimos el pago de tu pedido ${code}. Coordinamos tu entrega${where(order)} (${order.delivery_option_name}). ¿Qué día y horario te queda bien?`;
        }

        return `Hola ${order.customer_name}, recibimos el pago de tu pedido ${code}. ¿Cuándo y dónde te lo entregamos${where(order)}?`;
    }

    return (
        `Hola ${order.customer_name}, tu pedido ${code} por ${money(order.total)} está reservado y falta el pago. ` +
        `Lo abres en ${storefront}/pedidos/buscar con tu número de WhatsApp y el código ${code}.`
    );
}

function where(order: Order): string {
    return order.customer_city ? ` en ${order.customer_city}` : '';
}
