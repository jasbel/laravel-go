import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, EmptyState, List, PageHeader, Tabs, type Column } from '@/components/ui';
import { balanceOf, dateTime, money, orderCode, orderState } from '@/lib/format';
import type { Order, OrderStatus, Shop } from '@/types';

/** Cada vista de la lista, con los filtros que la arman. «Por entregar» es la
    lista del viaje: lo que ya tiene plata encima y todavía no llegó a su dueño,
    porque el cliente que abonó una parte igual recibe su pedido. */
const tabs: { label: string; status: '' | OrderStatus; delivery: '' | Delivery; balance: '' | Balance }[] = [
    { label: 'Todas', status: '', delivery: '', balance: '' },
    { label: 'Con saldo', status: '', delivery: '', balance: 'with' },
    { label: 'Sin pagar', status: 'pending', delivery: '', balance: '' },
    { label: 'Pagadas', status: 'paid', delivery: '', balance: '' },
    { label: 'Por entregar', status: '', delivery: 'pending', balance: '' },
    { label: 'Entregadas', status: '', delivery: 'done', balance: '' },
    { label: 'Canceladas', status: 'cancelled', delivery: '', balance: '' },
];

type Delivery = 'pending' | 'done';

type Balance = 'with' | 'without';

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
                {order.shop && (
                    <span className="ml-1.5 inline-block align-middle">
                        <Badge tone="denim">{order.shop.name}</Badge>
                    </span>
                )}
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
    {
        label: 'Total',
        slot: 'amount',
        className: 'tabular-nums',
        cell: (order) => (
            <>
                {money(order.total)}
                {/* El saldo es lo que de verdad hay que cobrar: los clientes
                    pagan por partes. */}
                {order.status !== 'cancelled' && balanceOf(order) > 0 && (
                    <span className="block text-xs font-normal text-ink-soft">
                        {Number(order.paid_amount) > 0 ? `debe ${money(balanceOf(order))}` : 'sin abonar'}
                    </span>
                )}
            </>
        ),
    },
    {
        label: 'Estado',
        slot: 'badge',
        cell: (order) => (
            <div className="flex flex-wrap justify-end gap-1">
                <Badge tone={orderState(order).tone}>{orderState(order).label}</Badge>
                {order.kind === 'carryover' && <Badge tone="ochre">Deuda anterior</Badge>}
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
    balance,
    phone,
    shop = '',
    shops = [],
}: {
    shop?: string;
    shops?: Shop[];
    orders: Order[];
    status: '' | OrderStatus;
    delivery: '' | Delivery;
    balance: '' | Balance;
    phone: string;
}) {
    return (
        <AppLayout title="Pedidos">
            <PageHeader
                title="Pedidos"
                description="Cada pedido reserva su stock hasta que se verifica el pago o se cancela. Los clientes pagan por partes, así que un pedido entregado puede seguir con saldo."
                actions={
                    phone ? (
                        <Button href="/orders">Ver todos los clientes</Button>
                    ) : (
                        <Button href="/debts">Ver deudas</Button>
                    )
                }
            />

            {phone && (
                <p className="mb-4 border border-denim/40 bg-denim/8 px-4 py-2.5 text-sm">
                    Mostrando los pedidos de <strong className="font-semibold">{phone}</strong>.
                </p>
            )}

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
                    if (tab.balance) {
                        query.set('balance', tab.balance);
                    }
                    // El filtro por cliente viene del registro de deudas y
                    // sobrevive al cambio de pestaña.
                    if (phone) {
                        query.set('phone', phone);
                    }
                    if (shop) {
                        query.set('shop', shop);
                    }

                    return {
                        label: tab.label,
                        href: `/orders${query.size > 0 ? `?${query}` : ''}`,
                        active: tab.status === status && tab.delivery === delivery && tab.balance === balance,
                    };
                })}
            />

            {shops.length > 0 && (
                <Tabs
                    label="Filtrar por tienda"
                    items={[
                        { value: '', label: 'Todas las tiendas' },
                        { value: 'none', label: 'Tienda general' },
                        ...shops.map((item) => ({ value: String(item.id), label: item.name })),
                    ].map((item) => {
                        const query = new URLSearchParams();
                        if (status) query.set('status', status);
                        if (delivery) query.set('delivery', delivery);
                        if (balance) query.set('balance', balance);
                        if (phone) query.set('phone', phone);
                        if (item.value) query.set('shop', item.value);

                        return {
                            label: item.label,
                            href: `/orders${query.size > 0 ? `?${query}` : ''}`,
                            active: item.value === shop,
                        };
                    })}
                />
            )}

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
