import { Form, Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Cell, PageHeader, Row, Table, Thumb, useConfirm } from '@/components/ui';
import { useAsset, dateTime, money, orderCode, orderStatus, paymentStatus } from '@/lib/format';
import type { Order } from '@/types';

export default function Show({ order }: { order: Order }) {
    const asset = useAsset();
    const confirmCancel = useConfirm(
        '¿Cancelar el pedido? El stock vuelve a estar disponible y el cliente ya no podrá pagarlo.',
    );
    const items = order.items ?? [];
    const payments = (order.payments ?? []).slice().sort((a, b) => b.id - a.id);

    return (
        <AppLayout title={`Pedido ${orderCode(order.id)}`}>
            <PageHeader
                title={orderCode(order.id)}
                description={`Creado el ${dateTime(order.created_at)}`}
                actions={
                    <>
                        <Button href="/orders">Volver a pedidos</Button>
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
                {order.paid_at && <span className="text-sm text-ink-soft">Pagado el {dateTime(order.paid_at)}</span>}
                {order.cancelled_at && (
                    <span className="text-sm text-ink-soft">Cancelado el {dateTime(order.cancelled_at)}</span>
                )}
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                <Card title="Productos">
                    <Table head={['', 'Producto', 'Talla', 'Precio', 'Cant.', 'Subtotal']}>
                        {items.map((item) => (
                            <Row key={item.id}>
                                <Cell className="w-14">
                                    <Thumb
                                        src={asset(item.product?.images?.[0]?.path)}
                                        alt={item.product_name}
                                        className="size-12"
                                    />
                                </Cell>
                                <Cell className="font-semibold">
                                    {item.product_name}
                                    {item.pack_units !== null && (
                                        <span className="block text-xs font-normal text-ink-soft">
                                            Parte de un paquete de {item.pack_units}
                                        </span>
                                    )}
                                </Cell>
                                <Cell>{item.size}</Cell>
                                <Cell className="tabular-nums">{money(item.unit_price)}</Cell>
                                <Cell className="tabular-nums">{item.quantity}</Cell>
                                <Cell className="tabular-nums">{money(item.subtotal)}</Cell>
                            </Row>
                        ))}
                    </Table>
                    <div className="mt-4 flex justify-end border-t border-ink/15 pt-4">
                        <span className="font-display text-2xl font-bold tabular-nums">{money(order.total)}</span>
                    </div>
                </Card>

                <div className="space-y-6">
                    <Card title="Cliente">
                        <dl className="space-y-2 text-sm">
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Nombre</dt>
                                <dd className="font-semibold">{order.customer_name}</dd>
                            </div>
                            {order.customer_phone && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Teléfono</dt>
                                    <dd className="font-semibold">{order.customer_phone}</dd>
                                </div>
                            )}
                            {order.customer_email && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Correo</dt>
                                    <dd className="font-semibold">{order.customer_email}</dd>
                                </div>
                            )}
                            {order.customer_ci && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">CI</dt>
                                    <dd className="font-semibold">{order.customer_ci}</dd>
                                </div>
                            )}
                            {order.customer_city && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Ciudad</dt>
                                    <dd className="font-semibold">{order.customer_city}</dd>
                                </div>
                            )}
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Cuenta</dt>
                                <dd className="font-semibold">{order.user_id ? 'Con cuenta' : 'Sin cuenta'}</dd>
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
