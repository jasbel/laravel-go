import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, EmptyState, List, PageHeader, Tabs, type Column } from '@/components/ui';
import { dateTime, money, orderCode, orderState, paymentModeLabel } from '@/lib/format';
import type { Order, OrderStatus, PaymentMode } from '@/types';

type Props = {
    orders: Order[];
    status: OrderStatus | '';
    delivery: string;
    paymentMode: PaymentMode | '';
};

export default function Index({ orders, status, delivery, paymentMode }: Props) {
    const columns: Column<Order>[] = [
        {
            label: 'Pedido',
            slot: 'title',
            cell: (order) => (
                <Link
                    href={`/perfumes/orders/${order.id}`}
                    className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                >
                    {orderCode(order.id)}
                </Link>
            ),
        },
        {
            label: 'Cliente y entrega',
            cell: (order) => (
                <>
                    <span className="font-semibold text-ink">{order.customer_name}</span>
                    {order.customer_phone && <span className="text-ink-soft"> · {order.customer_phone}</span>}
                    <span className="block text-xs text-ink-soft">
                        {order.delivery_option_name ?? order.customer_city ?? 'Cochabamba'} ·{' '}
                        {paymentModeLabel[order.payment_mode ?? 'prepaid']}
                    </span>
                </>
            ),
        },
        {
            label: 'Total',
            slot: 'amount',
            className: 'tabular-nums',
            cell: (order) => (
                <span>
                    {money(order.total)}
                    {Number(order.discount_amount ?? 0) > 0 && (
                        <span className="block text-xs font-normal text-moss">
                            Rebaja −{money(order.discount_amount)}
                        </span>
                    )}
                </span>
            ),
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (order) => {
                const state = orderState(order);
                return (
                    <span className="flex flex-wrap justify-end gap-1">
                        <Badge tone={state.tone}>{state.label}</Badge>
                        {order.payment_mode === 'on_delivery' && order.status === 'pending' && (
                            <Badge tone="ochre">Contra entrega</Badge>
                        )}
                        {order.delivered_at && <Badge tone="denim">Entregado</Badge>}
                    </span>
                );
            },
        },
        {
            label: 'Fecha',
            slot: 'none',
            className: 'text-xs text-ink-soft',
            cell: (order) => dateTime(order.created_at),
        },
    ];

    return (
        <AppLayout title="Pedidos de perfumes">
            <PageHeader
                title="Pedidos de perfumería"
                description="Entregas personales en Cochabamba, cobros contra entrega y acuerdos aplicados."
            />

            <Tabs
                label="Filtrar pedidos"
                items={[
                    {
                        href: '/perfumes/orders',
                        label: 'Todos',
                        active: !status && !delivery && !paymentMode,
                    },
                    {
                        href: '/perfumes/orders?delivery=pending',
                        label: 'Por entregar',
                        active: delivery === 'pending',
                    },
                    {
                        href: '/perfumes/orders?payment_mode=on_delivery',
                        label: 'Contra entrega',
                        active: paymentMode === 'on_delivery',
                    },
                    {
                        href: '/perfumes/orders?status=paid',
                        label: 'Pagados',
                        active: status === 'paid',
                    },
                    {
                        href: '/perfumes/orders?delivery=done',
                        label: 'Entregados',
                        active: delivery === 'done',
                    },
                ]}
            />

            {orders.length === 0 ? (
                <div className="border border-dashed border-ink/30 bg-paper">
                    <EmptyState
                        title="No hay pedidos en esta vista"
                        hint="Los pedidos de perfumes confirmados desde la tienda o desde un enlace de acuerdo aparecerán aquí."
                    />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={orders} columns={columns} itemKey={(order) => order.id} />
                </div>
            )}
        </AppLayout>
    );
}
