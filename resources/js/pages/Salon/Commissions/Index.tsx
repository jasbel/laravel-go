import { Form, router } from '@inertiajs/react';
import { HandCoins } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, List, PageHeader, Select, type Column } from '@/components/ui';
import { money } from '@/lib/format';
import { addDays, methodLabels, salonDay } from '@/lib/salon';
import type { SalonCommissionRow, SalonMethod, SalonPayout, SalonPayoutKind } from '@/types';

const kindLabels: Record<SalonPayoutKind, string> = {
    commission: 'Liquidación',
    advance: 'Adelanto',
};

type Props = {
    from: string;
    to: string;
    today: string;
    commissions: SalonCommissionRow[];
    payouts: SalonPayout[];
    methods: string[];
};

export default function Index({ from, to, today, commissions, payouts, methods }: Props) {
    function goTo(day: string) {
        router.get('/salon/commissions', { week: day }, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout title="Comisiones">
            <PageHeader
                title="Pago semanal"
                description="Ganado en la semana, más lo pendiente de antes, menos los adelantos."
            />

            <Card className="mb-6">
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <Button onClick={() => goTo(addDays(from, -7))}>Semana anterior</Button>
                    <p className="font-semibold">
                        {salonDay(from)} – {salonDay(to)}
                    </p>
                    <div className="flex gap-2">
                        <Button onClick={() => goTo(today)}>Esta semana</Button>
                        <Button onClick={() => goTo(addDays(from, 7))}>Siguiente</Button>
                    </div>
                </div>
            </Card>

            {commissions.length === 0 ? (
                <Card className="mb-6">
                    <EmptyState
                        title="Todavía no hay especialistas"
                        hint="Cárgalas con su porcentaje de comisión y acá aparece el estado de cuenta."
                    />
                </Card>
            ) : (
                <ul className="mb-6 grid gap-4 md:grid-cols-2">
                    {commissions.map((row) => (
                        <li key={`${row.stylist.id}-${from}`}>
                            <WeekCard row={row} from={from} to={to} methods={methods} />
                        </li>
                    ))}
                </ul>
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

function WeekCard({
    row,
    from,
    to,
    methods,
}: {
    row: SalonCommissionRow;
    from: string;
    to: string;
    methods: string[];
}) {
    const due = Number(row.due);

    return (
        <Card>
            <div className="flex items-center justify-between gap-3">
                <p className="flex items-center gap-2 font-semibold">
                    <span
                        aria-hidden
                        className="size-3 shrink-0 rounded-full"
                        style={{ backgroundColor: row.stylist.color }}
                    />
                    {row.stylist.name}
                    {!row.stylist.active && <Badge tone="ink">De baja</Badge>}
                </p>
                {due > 0 ? <Badge tone="ochre">Por pagar</Badge> : <Badge tone="moss">Al día</Badge>}
            </div>
            <p className="mt-1 text-sm text-ink-soft">
                {row.services} {row.services === 1 ? 'servicio' : 'servicios'} · {money(row.sold)}
                {row.models > 0 && ` · ${row.models} ${row.models === 1 ? 'modelo' : 'modelos'}`}
                {Number(row.product_sales) > 0 && ` · vendió ${money(row.product_sales)}`}
            </p>
            <dl className="mt-3 space-y-1 text-sm">
                <Line label="Ganado en la semana" value={row.earned} />
                <Line label="Pendiente anterior" value={row.previous} />
                <Line label="Adelantos" value={row.advances} negate />
                <div className="flex justify-between border-t border-ink/15 pt-2">
                    <dt className="font-semibold">A pagar</dt>
                    <dd className="font-display text-xl font-bold tabular-nums">{money(row.due)}</dd>
                </div>
            </dl>

            {due > 0 && (
                <Form action="/salon/commissions" method="post" options={{ preserveScroll: true }} className="mt-3">
                    {({ errors, processing }) => (
                        <div className="grid grid-cols-2 items-end gap-2">
                            <input type="hidden" name="stylist_id" value={row.stylist.id} />
                            <input type="hidden" name="kind" value="commission" />
                            <input type="hidden" name="period_from" value={from} />
                            <input type="hidden" name="period_to" value={to} />
                            <Field label="Monto (Bs)" error={errors.amount}>
                                <Input
                                    name="amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0.01"
                                    step="0.01"
                                    defaultValue={due.toFixed(2)}
                                    required
                                />
                            </Field>
                            <Field label="Cómo" error={errors.method}>
                                <Select name="method" defaultValue={methods[0]}>
                                    {methods.map((method) => (
                                        <option key={method} value={method}>
                                            {methodLabel(method)}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Button type="submit" variant="primary" className="col-span-2" disabled={processing}>
                                Pagar semana
                            </Button>
                        </div>
                    )}
                </Form>
            )}
        </Card>
    );
}

function Line({ label, value, negate = false }: { label: string; value: string; negate?: boolean }) {
    return (
        <div className="flex justify-between gap-3">
            <dt className="text-ink-soft">{label}</dt>
            <dd className="tabular-nums">
                {negate && Number(value) > 0 ? '−' : ''}
                {money(value)}
            </dd>
        </div>
    );
}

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
        <Card title="Adelanto u otro pago">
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
                                <Select name="kind" required defaultValue="advance">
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
