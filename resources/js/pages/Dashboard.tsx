import { Link } from '@inertiajs/react';
import { Camera, ChevronRight } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Card, EmptyState, PageHeader, Stat, Table, Row, Cell, Thumb } from '@/components/ui';
import { useAsset, dateTime, money, orderCode, orderStatus, paymentStatus } from '@/lib/format';
import type { Order, Payment } from '@/types';

type Props = {
    pendingOrders: number;
    awaitingReview: number;
    paidOrders: number;
    paidTotal: string;
    recentOrders: Order[];
    reviews: Payment[];
};

export default function Dashboard({
    pendingOrders,
    awaitingReview,
    paidOrders,
    paidTotal,
    recentOrders,
    reviews,
}: Props) {
    return (
        <AppLayout title="Panel">
            <PageHeader
                title="Buen día"
                description="Lo que pasa en la tienda: pedidos por atender y pagos que esperan tu confirmación."
            />

            <Link
                href="/products/capture"
                className="mb-8 flex items-center gap-4 border border-thread/40 bg-thread/10 px-5 py-4 transition-colors hover:bg-thread/20"
            >
                <span className="flex size-12 shrink-0 items-center justify-center rounded-full bg-thread text-paper">
                    <Camera className="size-6" aria-hidden />
                </span>
                <span className="min-w-0">
                    <span className="block font-display text-lg font-bold">Agregar producto</span>
                    <span className="block text-sm text-ink-soft">
                        Saca la foto desde el celular y publícalo en un minuto.
                    </span>
                </span>
                <ChevronRight className="ml-auto size-5 shrink-0 text-thread-dark" aria-hidden />
            </Link>

            <div className="mb-8 grid gap-6 sm:grid-cols-2 lg:grid-cols-4">
                <Stat label="Pedidos pendientes" value={pendingOrders} to="/orders?status=pending" />
                <Stat label="Por verificar" value={awaitingReview} to="/payments?status=review" />
                <Stat label="Pedidos pagados" value={paidOrders} to="/orders?status=paid" />
                <Stat label="Cobrado" value={money(paidTotal)} />
            </div>

            <div className="grid gap-6 lg:grid-cols-[3fr_2fr]">
                <Card title="Últimos pedidos">
                    {recentOrders.length === 0 ? (
                        <EmptyState
                            title="Todavía no hay pedidos"
                            hint="Cuando alguien compre en la tienda, el pedido aparecerá aquí."
                        />
                    ) : (
                        <Table head={['Pedido', 'Cliente', 'Total', 'Estado', 'Fecha']}>
                            {recentOrders.map((order) => (
                                <Row key={order.id}>
                                    <Cell>
                                        <Link
                                            href={`/orders/${order.id}`}
                                            className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                                        >
                                            {orderCode(order.id)}
                                        </Link>
                                    </Cell>
                                    <Cell>
                                        <span className="block font-semibold">{order.customer_name}</span>
                                        <span className="block text-xs text-ink-soft">{order.customer_email}</span>
                                    </Cell>
                                    <Cell className="tabular-nums">{money(order.total)}</Cell>
                                    <Cell>
                                        <Badge tone={orderStatus[order.status].tone}>
                                            {orderStatus[order.status].label}
                                        </Badge>
                                    </Cell>
                                    <Cell className="whitespace-nowrap text-ink-soft">
                                        {dateTime(order.created_at)}
                                    </Cell>
                                </Row>
                            ))}
                        </Table>
                    )}
                </Card>

                <Card title="Esperando tu verificación" className={reviews.length > 0 ? 'border-thread/50' : ''}>
                    {reviews.length === 0 ? (
                        <EmptyState
                            title="Nada por verificar"
                            hint="Los comprobantes y los cobros con monto distinto llegan a esta lista."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {reviews.map((payment) => (
                                <Review key={payment.id} payment={payment} />
                            ))}
                        </ul>
                    )}
                    <p className="mt-4 text-xs text-ink-soft">{paymentStatus.review.hint}</p>
                </Card>
            </div>
        </AppLayout>
    );
}

function Review({ payment }: { payment: Payment }) {
    const asset = useAsset();
    const item = payment.order?.items?.[0];
    const cover = item?.product?.images?.[0];

    return (
        <li className="flex items-center gap-4 py-3 first:pt-0 last:pb-0">
            <Thumb src={asset(cover?.path)} alt={item?.product_name ?? 'Pedido'} className="size-12 shrink-0" />
            <div className="min-w-0 flex-1">
                <Link
                    href={`/payments/${payment.id}`}
                    className="block truncate font-semibold text-thread-dark underline-offset-4 hover:underline"
                >
                    {orderCode(payment.order_id)}
                    {payment.order && (
                        <span className="font-normal text-ink-soft"> · {payment.order.customer_name}</span>
                    )}
                </Link>
                <p className="mt-0.5 line-clamp-2 text-xs text-ink-soft">{payment.review_reason}</p>
            </div>
            <span className="shrink-0 font-semibold tabular-nums">{money(payment.amount)}</span>
        </li>
    );
}
