import { Form, Link } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, EmptyState, List, PageHeader, useConfirm, type Column } from '@/components/ui';
import { dateTime, money, orderCode, paymentStatus } from '@/lib/format';
import type { Payment } from '@/types';

type QR = Payment & { cancellable: boolean };

export default function QRs({ qrs }: { qrs: QR[] }) {
    const confirmCancel = useConfirm('¿Anular este QR? El cliente ya no podrá pagarlo. No se puede deshacer.');

    const columns: Column<QR>[] = [
        {
            label: 'Pedido',
            slot: 'title',
            cell: (qr) => (
                <>
                    <Link
                        href={`/payments/${qr.id}`}
                        className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                    >
                        {orderCode(qr.order_id)}
                    </Link>
                    <span className="block text-xs text-ink-soft">{qr.order?.customer_name}</span>
                </>
            ),
        },
        {
            label: 'Monto',
            slot: 'amount',
            className: 'font-semibold tabular-nums',
            cell: (qr) => money(qr.amount),
        },
        {
            label: 'Generado',
            cell: (qr) => (
                <>
                    <span className="block">{dateTime(qr.created_at)}</span>
                    <span className="block text-xs text-ink-soft">QR {qr.qr_reference}</span>
                </>
            ),
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (qr) => <State qr={qr} />,
        },
        {
            label: '',
            slot: 'actions',
            className: 'text-right',
            cell: (qr) =>
                qr.cancellable && (
                    <Form action={`/bank/qrs/${qr.id}/cancellation`} method="post" onBefore={confirmCancel}>
                        {({ processing }) => (
                            <Button type="submit" size="sm" variant="danger" disabled={processing}>
                                Anular QR
                            </Button>
                        )}
                    </Form>
                ),
        },
    ];

    return (
        <AppLayout title="QR generados">
            <PageHeader
                title="QR generados"
                description="Los últimos 200 QR que la tienda pidió al banco. Un QR vencido todavía se puede pagar hasta que termina el día."
            />

            {qrs.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="Sin QR" hint="Todavía no se generó ningún QR." />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={qrs} columns={columns} itemKey={(qr) => qr.id} />
                </div>
            )}
        </AppLayout>
    );
}

function State({ qr }: { qr: QR }) {
    // Un pago pagado o rechazado se lee por su estado: anular su QR fue solo el cierre.
    if (qr.qr_cancelled_at && (qr.status === 'expired' || qr.status === 'pending')) {
        return <Badge>Anulado</Badge>;
    }

    return <Badge tone={paymentStatus[qr.status].tone}>{paymentStatus[qr.status].label}</Badge>;
}
