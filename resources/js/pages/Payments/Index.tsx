import { Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Cell, EmptyState, PageHeader, Row, Table, Thumb } from '@/components/ui';
import { useAsset, dateTime, money, orderCode, paymentStatus } from '@/lib/format';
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

            <nav className="mb-4 flex flex-wrap gap-1 border-b border-ink/15" aria-label="Filtrar por estado">
                {tabs.map((value) => {
                    const active = value === status;

                    return (
                        <Link
                            key={value}
                            href={`/payments?status=${value}`}
                            preserveScroll
                            preserveState
                            aria-current={active ? 'page' : undefined}
                            className={`-mb-px border-b-2 px-4 py-2 text-sm font-semibold transition-colors ${
                                active
                                    ? 'border-thread text-thread-dark'
                                    : 'border-transparent text-ink-soft hover:text-ink'
                            }`}
                        >
                            {paymentStatus[value].label}
                        </Link>
                    );
                })}
            </nav>

            {payments.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="Nada aquí" hint={paymentStatus[status].hint} />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <Table head={['Pedido', 'Cliente', 'Monto', 'Estado', 'Detalle', '']}>
                        {payments.map((payment) => {
                            const item = payment.order?.items?.[0];

                            return (
                                <Row key={payment.id}>
                                    <Cell>
                                        <div className="flex items-center gap-3">
                                            <Thumb
                                                src={asset(item?.product?.images?.[0]?.path)}
                                                alt={item?.product_name ?? 'Pedido'}
                                                className="size-11 shrink-0"
                                            />
                                            <Link
                                                href={`/payments/${payment.id}`}
                                                className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                                            >
                                                {orderCode(payment.order_id)}
                                            </Link>
                                        </div>
                                    </Cell>
                                    <Cell>
                                        <span className="block font-semibold">{payment.order?.customer_name}</span>
                                        <span className="block text-xs text-ink-soft">
                                            {dateTime(payment.created_at)}
                                        </span>
                                    </Cell>
                                    <Cell className="font-semibold tabular-nums">{money(payment.amount)}</Cell>
                                    <Cell>
                                        <Badge tone={paymentStatus[payment.status].tone}>
                                            {paymentStatus[payment.status].label}
                                        </Badge>
                                    </Cell>
                                    <Cell className="max-w-xs">
                                        <span className="line-clamp-2 block text-xs text-ink-soft">
                                            {payment.status === 'review'
                                                ? payment.review_reason
                                                : payment.status === 'rejected'
                                                  ? payment.rejection_reason
                                                  : payment.status === 'paid'
                                                    ? payment.paid_at && `Confirmado el ${dateTime(payment.paid_at)}`
                                                    : paymentStatus[payment.status].hint}
                                        </span>
                                    </Cell>
                                    <Cell className="text-right">
                                        <Link
                                            href={`/payments/${payment.id}`}
                                            className="text-sm font-semibold text-thread-dark underline-offset-4 hover:underline"
                                        >
                                            {payment.status === 'review' ? 'Revisar' : 'Ver'}
                                        </Link>
                                    </Cell>
                                </Row>
                            );
                        })}
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
