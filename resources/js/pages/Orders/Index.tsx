import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Cell, EmptyState, PageHeader, Row, Table } from '@/components/ui';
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

            <nav className="mb-4 flex flex-wrap gap-1 border-b border-ink/15" aria-label="Filtrar pedidos">
                {tabs.map((tab) => {
                    const active = tab.status === status && tab.delivery === delivery;
                    const query = new URLSearchParams();
                    if (tab.status) {
                        query.set('status', tab.status);
                    }
                    if (tab.delivery) {
                        query.set('delivery', tab.delivery);
                    }

                    return (
                        <Link
                            key={tab.label}
                            href={`/orders${query.size > 0 ? `?${query}` : ''}`}
                            preserveScroll
                            preserveState
                            aria-current={active ? 'page' : undefined}
                            className={`-mb-px border-b-2 px-4 py-2 text-sm font-semibold transition-colors ${
                                active
                                    ? 'border-thread text-thread-dark'
                                    : 'border-transparent text-ink-soft hover:text-ink'
                            }`}
                        >
                            {tab.label}
                        </Link>
                    );
                })}
            </nav>

            {orders.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="No hay pedidos aquí" hint="Cambia el filtro o espera la primera compra." />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <Table head={['Pedido', 'Cliente', 'Entrega', 'Total', 'Estado', 'Fecha', '']}>
                        {orders.map((order) => (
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
                                    {/* El teléfono es con lo que se contacta a casi todos los
                                        clientes; el correo solo lo dejan algunos. */}
                                    <span className="block text-xs text-ink-soft">
                                        {order.customer_phone ?? order.customer_email}
                                    </span>
                                </Cell>
                                {/* La ciudad decide en qué viaje sale el pedido, así que
                                    se lee de un vistazo en la lista. */}
                                <Cell className="whitespace-nowrap">{order.customer_city ?? '—'}</Cell>
                                <Cell className="tabular-nums">{money(order.total)}</Cell>
                                <Cell>
                                    <div className="flex flex-wrap gap-1">
                                        <Badge tone={orderStatus[order.status].tone}>
                                            {orderStatus[order.status].label}
                                        </Badge>
                                        {order.delivered_at && <Badge tone="denim">Entregado</Badge>}
                                    </div>
                                </Cell>
                                <Cell className="whitespace-nowrap text-ink-soft">{dateTime(order.created_at)}</Cell>
                                <Cell className="text-right text-sm font-semibold">
                                    <Link
                                        href={`/orders/${order.id}`}
                                        className="text-thread-dark underline-offset-4 hover:underline"
                                    >
                                        Ver detalle
                                    </Link>
                                </Cell>
                            </Row>
                        ))}
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
