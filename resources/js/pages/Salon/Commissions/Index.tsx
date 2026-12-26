import { Form, router } from '@inertiajs/react';
import { HandCoins } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, List, PageHeader, Select, type Column } from '@/components/ui';
import { money } from '@/lib/format';
import { methodLabels, monthStart, salonDay, salonToday } from '@/lib/salon';
import type { SalonCommissionRow, SalonMethod, SalonPayout, SalonPayoutKind } from '@/types';

const kindLabels: Record<SalonPayoutKind, string> = {
    commission: 'Liquidación',
    advance: 'Adelanto',
};

type Props = {
    from: string;
    to: string;
    commissions: SalonCommissionRow[];
    payouts: SalonPayout[];
    methods: string[];
};

export default function Index({ from, to, commissions, payouts, methods }: Props) {
    function goTo(nextFrom: string, nextTo: string) {
        const query = new URLSearchParams();
        if (nextFrom) query.set('from', nextFrom);
        if (nextTo) query.set('to', nextTo);
        router.get(`/salon/commissions?${query.toString()}`, {}, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout title="Comisiones">
            <PageHeader
                title="Comisiones"
                description="Lo que ganó cada especialista y lo que el salón le debe. El saldo es de siempre: un adelanto de la semana pasada sigue descontando."
            />

            <Card title="Período" className="mb-6">
                <div className="flex flex-wrap items-end gap-3">
                    <Field label="Desde">
                        <Input type="date" value={from} onChange={(event) => goTo(event.target.value, to)} />
                    </Field>
                    <Field label="Hasta">
                        <Input type="date" value={to} onChange={(event) => goTo(from, event.target.value)} />
                    </Field>
                    <Button onClick={() => goTo(monthStart(), salonToday())}>Este mes</Button>{' '}
                </div>
            </Card>

            {commissions.length === 0 ? (
                <Card>
                    <EmptyState
                        title="Todavía no hay especialistas"
                        hint="Cárgalas con su porcentaje de comisión y acá aparece el estado de cuenta."
                    />
                </Card>
            ) : (
                <Card title="Estado de cuenta" className="mb-6">
                    <List items={commissions} columns={commissionColumns} itemKey={(row) => row.stylist.id} />
                    <p className="mt-4 border-t border-ink/15 pt-3 text-sm text-ink-soft">
                        «Comisión» y «pagado» son del período consultado; «saldo» y «sin liquidar» son de siempre.
                    </p>
                </Card>
            )}

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <PayoutForm commissions={commissions} methods={methods} />

                <Card title="Historial de pagos">
                    {payouts.length === 0 ? (
                        <p className="text-sm text-ink-soft">Todavía no se le pagó a nadie.</p>
                    ) : (
                        <List items={payouts} columns={payoutColumns} itemKey={(payout) => payout.id} />
                    )}
                </Card>
            </div>
        </AppLayout>
    );
}

const commissionColumns: Column<SalonCommissionRow>[] = [
    {
        label: 'Especialista',
        slot: 'title',
        cell: (row) => (
            <span className="flex items-center gap-2 font-semibold">
                <span
                    aria-hidden
                    className="size-3 shrink-0 rounded-full"
                    style={{ backgroundColor: row.stylist.color }}
                />
                {row.stylist.name}
                {!row.stylist.active && <Badge tone="ink">De baja</Badge>}
            </span>
        ),
    },
    {
        label: 'Servicios',
        slot: 'meta',
        labelled: true,
        cell: (row) => <span className="tabular-nums">{row.services}</span>,
    },
    {
        label: 'Vendido',
        slot: 'meta',
        labelled: true,
        cell: (row) => <span className="tabular-nums">{money(row.sold)}</span>,
    },
    {
        label: 'Comisión',
        slot: 'meta',
        labelled: true,
        cell: (row) => <span className="tabular-nums">{money(row.earned)}</span>,
    },
    {
        label: 'Pagado',
        slot: 'meta',
        labelled: true,
        cell: (row) => <span className="tabular-nums">{money(row.paid)}</span>,
    },
    {
        label: 'Saldo',
        slot: 'amount',
        cell: (row) => <span className="font-display text-lg font-bold tabular-nums">{money(row.balance)}</span>,
    },
    {
        label: 'Sin liquidar',
        slot: 'badge',
        cell: (row) =>
            Number(row.unsettled) > 0 ? (
                <Badge tone="ochre">{money(row.unsettled)}</Badge>
            ) : (
                <Badge tone="moss">Al día</Badge>
            ),
    },
];

const payoutColumns: Column<SalonPayout>[] = [
    {
        label: 'Día',
        slot: 'title',
        cell: (payout) => <span className="font-semibold">{salonDay(payout.payout_date)}</span>,
    },
    {
        label: 'Especialista',
        slot: 'meta',
        cell: (payout) => payout.stylist?.name ?? '—',
    },
    {
        label: 'Tipo',
        slot: 'badge',
        cell: (payout) => <Badge tone={payout.kind === 'advance' ? 'ochre' : 'moss'}>{kindLabels[payout.kind]}</Badge>,
    },
    {
        label: 'Monto',
        slot: 'amount',
        cell: (payout) => <span className="font-semibold tabular-nums">{money(payout.amount)}</span>,
    },
    {
        label: 'Cómo',
        slot: 'meta',
        cell: (payout) => methodLabel(payout.method),
    },
    {
        label: 'Período',
        slot: 'meta',
        cell: (payout) =>
            payout.period_from && payout.period_to
                ? `${salonDay(payout.period_from)} – ${salonDay(payout.period_to)}`
                : '—',
    },
];

function PayoutForm({ commissions, methods }: { commissions: SalonCommissionRow[]; methods: string[] }) {
    return (
        <Card title="Pagarle a una especialista">
            <p className="mb-4 text-sm text-ink-soft">
                Una liquidación paga comisiones ya ganadas; un adelanto se descuenta de las que vengan.
            </p>

            <Form action="/salon/commissions" method="post">
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Especialista" error={errors.stylist_id}>
                                <Select name="stylist_id" required defaultValue="">
                                    <option value="" disabled>
                                        Elige a quién
                                    </option>
                                    {commissions.map((row) => (
                                        <option key={row.stylist.id} value={row.stylist.id}>
                                            {row.stylist.name}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Field label="Tipo" error={errors.kind}>
                                <Select name="kind" required defaultValue="commission">
                                    <option value="commission">Liquidación</option>
                                    <option value="advance">Adelanto</option>
                                </Select>
                            </Field>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Monto (Bs)" error={errors.amount}>
                                <Input
                                    name="amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0.01"
                                    step="0.01"
                                    required
                                    placeholder="0.00"
                                />
                            </Field>
                            <Field label="Cómo le pagaste" error={errors.method}>
                                <Select name="method" required defaultValue={methods[0]}>
                                    {methods.map((method) => (
                                        <option key={method} value={method}>
                                            {methodLabel(method)}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Período desde (opcional)" error={errors.period_from}>
                                <Input type="date" name="period_from" />
                            </Field>
                            <Field label="Período hasta (opcional)" error={errors.period_to}>
                                <Input type="date" name="period_to" />
                            </Field>
                        </div>

                        <Field label="Nota (opcional)" error={errors.note}>
                            <Input name="note" maxLength={255} placeholder="Le pagué hasta la quincena" />
                        </Field>

                        <Button type="submit" variant="primary" disabled={processing}>
                            <HandCoins className="size-4" aria-hidden />
                            {processing ? 'Registrando…' : 'Registrar pago'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function methodLabel(method: string): string {
    return methodLabels[method as SalonMethod] ?? method;
}
