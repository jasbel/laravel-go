import { Link, router } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, EmptyState, Field, Input, List, PageHeader, type Column } from '@/components/ui';
import { money, orderCode, paymentStatus } from '@/lib/format';
import type { Payment } from '@/types';

type Receipt = {
    reference: string;
    time: string;
    amount: string;
    sender: string;
    sender_account: string;
    payment: Payment | null;
};

export default function Payments({ receipts, date, failure }: { receipts: Receipt[]; date: string; failure: string }) {
    const total = receipts.reduce((sum, receipt) => sum + Number(receipt.amount), 0);

    const columns: Column<Receipt>[] = [
        {
            label: 'Pagador',
            slot: 'title',
            cell: (receipt) => (
                <>
                    <span className="block font-semibold text-ink">{receipt.sender || 'Sin nombre'}</span>
                    <span className="block text-xs text-ink-soft">
                        {receipt.time} {receipt.sender_account}
                    </span>
                </>
            ),
        },
        {
            label: 'Monto',
            slot: 'amount',
            className: 'font-semibold tabular-nums',
            cell: (receipt) => money(receipt.amount),
        },
        {
            label: 'Pedido',
            cell: (receipt) =>
                receipt.payment ? (
                    <Link
                        href={`/payments/${receipt.payment.id}`}
                        className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                    >
                        {orderCode(receipt.payment.order_id)}
                    </Link>
                ) : (
                    <span className="text-xs text-ink-soft">QR {receipt.reference}</span>
                ),
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (receipt) =>
                receipt.payment ? (
                    <Badge tone={paymentStatus[receipt.payment.status].tone}>
                        {paymentStatus[receipt.payment.status].label}
                    </Badge>
                ) : (
                    <Badge>Sin pedido</Badge>
                ),
        },
    ];

    return (
        <AppLayout title="QR cobrados">
            <PageHeader
                title="QR cobrados"
                description="Lo que el banco dice haber cobrado por QR en el día, cruzado con los pedidos."
            />

            <Field label="Día" className="mb-4 max-w-xs">
                <Input
                    type="date"
                    value={date}
                    onChange={(event) => router.get('/bank/payments', { date: event.target.value })}
                />
            </Field>

            {failure ? (
                <p className="seam mb-4 bg-linen px-4 py-3 text-sm font-semibold text-ink">{failure}</p>
            ) : receipts.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="Sin cobros" hint="El banco no registra pagos por QR en este día." />
                </div>
            ) : (
                <>
                    <p className="mb-3 text-sm text-ink-soft">
                        {receipts.length} cobros · <strong className="text-ink tabular-nums">{money(total)}</strong>
                    </p>
                    <div className="border border-ink/15 bg-paper">
                        <List items={receipts} columns={columns} itemKey={(receipt) => receipt.reference} />
                    </div>
                </>
            )}
        </AppLayout>
    );
}
