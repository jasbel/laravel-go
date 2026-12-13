import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, EmptyState, List, PageHeader, Tabs, Thumb, type Column } from '@/components/ui';
import { useAsset, dateTime, money, orderCode, paymentKind, paymentStatus } from '@/lib/format';
import type { Payment, PaymentStatus } from '@/types';

const tabs: PaymentStatus[] = ['review', 'pending', 'paid', 'rejected', 'expired'];

export default function Index({
    payments,
    status,
    sandbox,
}: {
    payments: Payment[];
    status: PaymentStatus;
    sandbox: boolean;
}) {
    const asset = useAsset();

    const columns: Column<Payment>[] = [
        {
            label: '',
            slot: 'media',
            className: 'w-16',
            cell: (payment) => {
                const item = payment.order?.items?.[0];

                return (
                    <Thumb
                        src={asset(item?.product?.images?.[0]?.path)}
                        alt={item?.product_name ?? 'Pedido'}
                        className="size-14 md:size-11"
                    />
                );
            },
        },
        {
            label: 'Pedido',
            slot: 'title',
            cell: (payment) => (
                <Link
                    href={`/payments/${payment.id}`}
                    className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                >
                    {orderCode(payment.order_id)}
                </Link>
            ),
        },
        {
            label: 'Cliente',
            cell: (payment) => (
                <>
                    <span className="block font-semibold text-ink">{payment.order?.customer_name}</span>
                    <span className="block text-xs text-ink-soft">
                        {paymentKind[payment.kind]} · {dateTime(payment.created_at)}
                    </span>
                </>
            ),
        },
        {
            label: 'Abono',
            slot: 'amount',
            className: 'font-semibold tabular-nums',
            cell: (payment) => (
                <>
                    {money(payment.amount)}
                    {/* Casi nunca es el total: el cliente abona por partes. */}
                    {payment.order && Number(payment.amount) < Number(payment.order.total) && (
                        <span className="block text-xs font-normal text-ink-soft">de {money(payment.order.total)}</span>
                    )}
                </>
            ),
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (payment) => (
                <Badge tone={paymentStatus[payment.status].tone}>{paymentStatus[payment.status].label}</Badge>
            ),
        },
        {
            label: 'Detalle',
            className: 'max-w-xs',
            cell: (payment) => <span className="line-clamp-2 block text-xs text-ink-soft">{detail(payment)}</span>,
        },
        {
            label: '',
            slot: 'actions',
            className: 'text-right',
            cell: (payment) => (
                <Link
                    href={`/payments/${payment.id}`}
                    className="text-sm font-semibold text-thread-dark underline-offset-4 hover:underline"
                >
                    {payment.status === 'review' ? 'Revisar' : 'Ver'}
                </Link>
            ),
        },
    ];

    return (
        <AppLayout title="Verificaciones">
            <PageHeader
                title="Verificaciones"
                description="Un pago se confirma solo con la palabra del banco. Lo demás espera tu revisión: comprobantes del cliente y cobros por un monto distinto."
            />

            {sandbox && (
                <p className="seam mb-4 bg-linen px-4 py-3 text-sm text-ink-soft">
                    Banco <strong className="text-ink">sandbox</strong> activo: desde el detalle de un pago puedes
                    simular que el cliente paga.
                </p>
            )}

            <Tabs
                label="Filtrar por estado"
                items={tabs.map((value) => ({
                    label: paymentStatus[value].label,
                    href: `/payments?status=${value}`,
                    active: value === status,
                }))}
            />

            {payments.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="Nada aquí" hint={paymentStatus[status].hint} />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={payments} columns={columns} itemKey={(payment) => payment.id} />
                </div>
            )}
        </AppLayout>
    );
}

/** Por qué este pago está donde está, que es lo que se lee antes de abrirlo. */
function detail(payment: Payment) {
    if (payment.status === 'review') {
        return payment.review_reason;
    }
    if (payment.status === 'rejected') {
        return payment.rejection_reason;
    }
    if (payment.status === 'paid') {
        return payment.paid_at && `Confirmado el ${dateTime(payment.paid_at)}`;
    }

    return paymentStatus[payment.status].hint;
}
