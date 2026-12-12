import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, EmptyState, List, PageHeader, Tabs, type Column } from '@/components/ui';
import { dateTime, money, orderCode, orderStatus } from '@/lib/format';
import type { Order, OrderStatus } from '@/types';

/** Cada vista de la lista, con los filtros que la arman. «Por entregar» es la
    lista del viaje: lo que está pagado y todavía no llegó a su dueño. */
const tabs: { label: string; status: '' | OrderStatus; delivery: '' | Delivery }[] = [
    { label: 'Todas', status: '', delivery: '' },
    { label: 'Pendientes', status: 'pending', delivery: '' },
    { label: 'Pagadas', status: 'paid', delivery: '' },
    { label: 'Por entregar', status: '', delivery: 'pending' },
    { label: 'Entregadas', status: '', delivery: 'done' },
    { label: 'Canceladas', status: 'cancelled', delivery: '' },
];

type Delivery = 'pending' | 'done';

const columns: Column<Order>[] = [
    {
        label: 'Pedido',
        slot: 'title',
        cell: (order) => (
            <Link
                href={`/orders/${order.id}`}
                className="font-semibold text-thread-dark underline-offset-4 hover:underline"
            >
                {orderCode(order.id)}
            </Link>
        ),
    },
    {
        label: 'Cliente',
        cell: (order) => (
            <>
                <span className="block font-semibold text-ink">{order.customer_name}</span>
                {/* El teléfono es con lo que se contacta a casi todos los
                    clientes; el correo solo lo dejan algunos. */}
                <span className="block text-xs text-ink-soft">{order.customer_phone ?? order.customer_email}</span>
            </>
        ),
    },
    {
        // La ciudad y la modalidad dicen cómo sale el pedido, y la fecha cuánto
        // lleva esperando: en el celular van juntas en líneas compactas.
        label: 'Entrega',
        cell: (order) => (
            <>
                <span className="hidden md:block">
                    <span className="block font-semibold text-ink">{order.customer_city ?? '—'}</span>
                    {order.delivery_option_name && (
                        <span className="block text-xs text-ink-soft">{order.delivery_option_name}</span>
                    )}
                </span>
                <span className="block md:hidden">
                    <span className="block">
                        {[order.customer_city, dateTime(order.created_at)].filter(Boolean).join(' · ')}
                    </span>
                    {order.delivery_option_name && (
                        <span className="block text-xs text-ink-soft">{order.delivery_option_name}</span>
                    )}
                </span>
            </>
        ),
    },
    { label: 'Total', slot: 'amount', className: 'tabular-nums', cell: (order) => money(order.total) },
    {
        label: 'Estado',
        slot: 'badge',
        cell: (order) => (
            <div className="flex flex-wrap justify-end gap-1">
                <Badge tone={orderStatus[order.status].tone}>{orderStatus[order.status].label}</Badge>
                {order.delivered_at && <Badge tone="denim">Entregado</Badge>}
            </div>
        ),
    },
    {
        label: 'Fecha',
        slot: 'none',
        className: 'whitespace-nowrap text-ink-soft',
        cell: (order) => dateTime(order.created_at),
    },
    {
        label: '',
        slot: 'actions',
        className: 'text-right text-sm font-semibold',
        cell: (order) => (
            <Link href={`/orders/${order.id}`} className="text-thread-dark underline-offset-4 hover:underline">
                Ver detalle
            </Link>
        ),
    },
];

export default function Index({
    orders,
    status,
    delivery,
}: {
    orders: Order[];
    status: '' | OrderStatus;
    delivery: '' | Delivery;
}) {
    return (
        <AppLayout title="Pedidos">
            <PageHeader
                title="Pedidos"
                description="Cada pedido reserva su stock hasta que se verifica el pago o se cancela, y sigue pendiente hasta que se entrega."
            />

            <Tabs
                label="Filtrar pedidos"
                items={tabs.map((tab) => {
                    const query = new URLSearchParams();
                    if (tab.status) {
                        query.set('status', tab.status);
                    }
                    if (tab.delivery) {
                        query.set('delivery', tab.delivery);
                    }

                    return {
                        label: tab.label,
                        href: `/orders${query.size > 0 ? `?${query}` : ''}`,
                        active: tab.status === status && tab.delivery === delivery,
                    };
                })}
            />

            {orders.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="No hay pedidos aquí" hint="Cambia el filtro o espera la primera compra." />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={orders} columns={columns} itemKey={(order) => order.id} />
                </div>
            )}
        </AppLayout>
    );
}
