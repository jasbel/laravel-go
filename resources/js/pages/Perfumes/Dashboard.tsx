import { Link } from '@inertiajs/react';
import { BadgePercent, Plus, Sparkles } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, List, PageHeader, Stat, type Column } from '@/components/ui';
import { agreementStatus, dateTime, money, orderCode, orderState, paymentModeLabel } from '@/lib/format';
import type { Order, PerfumeSettings, PriceAgreement } from '@/types';

type Props = {
    pendingAgreementsCount: number;
    activeAgreementsCount: number;
    toDeliverCount: number;
    revenueTotal: string;
    collectedTotal: string;
    costTotal: string;
    profitTotal: string;
    pendingAgreements: PriceAgreement[];
    recentOrders: Order[];
    settings: PerfumeSettings;
};

export default function Dashboard({
    pendingAgreementsCount,
    activeAgreementsCount,
    toDeliverCount,
    revenueTotal,
    collectedTotal,
    costTotal,
    profitTotal,
    pendingAgreements,
    recentOrders,
    settings,
}: Props) {
    const agreementCols: Column<PriceAgreement>[] = [
        {
            label: 'Acuerdo',
            slot: 'title',
            cell: (item) => (
                <Link
                    href={`/perfumes/agreements/${item.id}`}
                    className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                >
                    {item.code}
                </Link>
            ),
        },
        {
            label: 'Cliente',
            cell: (item) => (
                <>
                    {item.customer_name || 'Sin nombre'}
                    {item.customer_phone && <span className="text-ink-soft"> · {item.customer_phone}</span>}
                </>
            ),
        },
        {
            label: 'Propuesta',
            slot: 'amount',
            className: 'tabular-nums',
            cell: (item) => (
                <span>
                    {money(item.proposed_total ?? item.agreed_total ?? item.original_total)}
                    <span className="block text-xs font-normal text-ink-soft line-through">
                        {money(item.original_total)}
                    </span>
                </span>
            ),
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (item) => (
                <Badge tone={agreementStatus[item.status].tone}>{agreementStatus[item.status].label}</Badge>
            ),
        },
        {
            label: '',
            slot: 'actions',
            className: 'text-right',
            cell: (item) => (
                <Button href={`/perfumes/agreements/${item.id}`} size="sm" variant="primary">
                    Responder
                </Button>
            ),
        },
    ];

    const orderCols: Column<Order>[] = [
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
            label: 'Cliente',
            cell: (order) => (
                <>
                    {order.customer_name}
                    <span className="block text-xs text-ink-soft">
                        {order.customer_city ?? 'Cochabamba'} · {paymentModeLabel[order.payment_mode ?? 'prepaid']}
                    </span>
                </>
            ),
        },
        {
            label: 'Total',
            slot: 'amount',
            className: 'tabular-nums',
            cell: (order) => money(order.total),
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (order) => {
                const state = orderState(order);
                return (
                    <span className="flex flex-wrap justify-end gap-1">
                        <Badge tone={state.tone}>{state.label}</Badge>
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
        <AppLayout title="Panel de perfumería">
            <PageHeader
                title={settings.seller_name || 'Perfumería'}
                description={`Entrega personal en ${settings.allowed_cities.join(', ')}.`}
                actions={
                    <>
                        <Button href="/perfumes/agreements/create" variant="primary">
                            <BadgePercent className="size-4" aria-hidden />
                            Nuevo acuerdo
                        </Button>
                        <Button href="/perfumes/products/create">
                            <Plus className="size-4" aria-hidden />
                            Nuevo perfume
                        </Button>
                    </>
                }
            />

            {!settings.whatsapp && (
                <div className="seam mb-6 flex flex-wrap items-center justify-between gap-3 bg-ochre/10 px-4 py-3 text-sm">
                    <p className="font-semibold text-ink">
                        Todavía no configuraste tu número de WhatsApp para los botones de consulta y entrega de
                        perfumería.
                    </p>
                    <Button href="/perfumes/settings" size="sm" variant="primary">
                        Configurar WhatsApp
                    </Button>
                </div>
            )}

            <div className="mb-8 grid grid-cols-2 gap-4 md:grid-cols-4 md:gap-6">
                <Stat label="Por responder" value={pendingAgreementsCount} to="/perfumes/agreements?status=pending" />
                <Stat label="Por entregar" value={toDeliverCount} to="/perfumes/orders?delivery=pending" />
                <Stat label="Ventas" value={money(revenueTotal)} to="/perfumes/orders" />
                <Stat label="Ganancia est." value={money(profitTotal)} />
            </div>

            <div className="mb-6 grid grid-cols-2 gap-4 text-sm text-ink-soft md:grid-cols-3">
                <div className="border border-ink/15 bg-paper px-4 py-3">
                    <span className="block text-xs font-semibold tracking-wider uppercase">Cobrado</span>
                    <span className="mt-0.5 block font-display text-lg font-bold text-ink tabular-nums">
                        {money(collectedTotal)}
                    </span>
                </div>
                <div className="border border-ink/15 bg-paper px-4 py-3">
                    <span className="block text-xs font-semibold tracking-wider uppercase">Costo registrado</span>
                    <span className="mt-0.5 block font-display text-lg font-bold text-ink tabular-nums">
                        {money(costTotal)}
                    </span>
                </div>
                <div className="col-span-2 border border-ink/15 bg-paper px-4 py-3 md:col-span-1">
                    <span className="block text-xs font-semibold tracking-wider uppercase">Enlaces activos</span>
                    <span className="mt-0.5 block font-display text-lg font-bold text-ink tabular-nums">
                        {activeAgreementsCount}
                    </span>
                </div>
            </div>

            <div className="grid gap-6 lg:grid-cols-2">
                <Card
                    title="Propuestas de rebaja por responder"
                    actions={
                        <Link
                            href="/perfumes/agreements"
                            className="text-xs font-semibold text-thread-dark underline-offset-4 hover:underline"
                        >
                            Ver todos
                        </Link>
                    }
                >
                    {pendingAgreements.length === 0 ? (
                        <EmptyState
                            title="Sin propuestas pendientes"
                            hint="Cuando un cliente proponga un precio menor al mínimo, aparecerá aquí para aceptar o contraofertar."
                        >
                            <Button href="/perfumes/agreements/create" size="sm" className="mt-2">
                                <Sparkles className="size-4" aria-hidden />
                                Crear acuerdo para WhatsApp
                            </Button>
                        </EmptyState>
                    ) : (
                        <div className="-mx-4 -my-4 md:-mx-5 md:-my-5">
                            <List items={pendingAgreements} columns={agreementCols} itemKey={(item) => item.id} />
                        </div>
                    )}
                </Card>

                <Card
                    title="Últimos pedidos"
                    actions={
                        <Link
                            href="/perfumes/orders"
                            className="text-xs font-semibold text-thread-dark underline-offset-4 hover:underline"
                        >
                            Ver todos
                        </Link>
                    }
                >
                    {recentOrders.length === 0 ? (
                        <EmptyState
                            title="Aún no hay pedidos de perfumes"
                            hint="Aquí verás las compras y entregas personales en Cochabamba."
                        />
                    ) : (
                        <div className="-mx-4 -my-4 md:-mx-5 md:-my-5">
                            <List items={recentOrders} columns={orderCols} itemKey={(order) => order.id} />
                        </div>
                    )}
                </Card>
            </div>
        </AppLayout>
    );
}
