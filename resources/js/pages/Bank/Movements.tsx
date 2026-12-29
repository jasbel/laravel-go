import { router } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { EmptyState, Field, Input, List, PageHeader, Stat, type Column } from '@/components/ui';
import { money } from '@/lib/format';

type Movement = {
    id: number;
    date: string;
    time: string;
    amount: string;
    description: string;
    note: string;
};

type Account = { currency: string; balance: string; available: string; movements: Movement[] };

export default function Movements({
    account,
    from,
    to,
    failure,
}: {
    account: Account | null;
    from: string;
    to: string;
    failure: string;
}) {
    const show = (range: { from: string; to: string }) => router.get('/bank/movements', range);

    const columns: Column<Movement>[] = [
        {
            label: 'Detalle',
            slot: 'title',
            cell: (movement) => (
                <>
                    <span className="block font-semibold text-ink">{movement.description}</span>
                    <span className="block text-xs text-ink-soft">{movement.note}</span>
                </>
            ),
        },
        { label: 'Fecha', cell: (movement) => `${movement.date} ${movement.time}` },
        {
            label: 'Monto',
            slot: 'amount',
            className: 'font-semibold tabular-nums',
            cell: (movement) => money(movement.amount),
        },
    ];

    return (
        <AppLayout title="Movimientos">
            <PageHeader title="Movimientos" description="Extracto de la cuenta que recibe los cobros por QR." />

            <div className="mb-4 flex flex-wrap gap-3">
                <Field label="Desde">
                    <Input type="date" value={from} onChange={(event) => show({ from: event.target.value, to })} />
                </Field>
                <Field label="Hasta">
                    <Input type="date" value={to} onChange={(event) => show({ from, to: event.target.value })} />
                </Field>
            </div>

            {failure && <p className="seam mb-4 bg-linen px-4 py-3 text-sm font-semibold text-ink">{failure}</p>}

            {account && (
                <>
                    <div className="mb-4 grid gap-3 sm:grid-cols-2">
                        <Stat label={`Saldo (${account.currency})`} value={money(account.balance)} />
                        <Stat label="Disponible" value={money(account.available)} />
                    </div>

                    {account.movements.length === 0 ? (
                        <div className="border border-dashed border-ink/30">
                            <EmptyState title="Sin movimientos" hint="No hay movimientos en estas fechas." />
                        </div>
                    ) : (
                        <div className="border border-ink/15 bg-paper">
                            <List items={account.movements} columns={columns} itemKey={(movement) => movement.id} />
                        </div>
                    )}
                </>
            )}
        </AppLayout>
    );
}
