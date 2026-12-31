import { useState } from 'react';
import { Form, Link, router } from '@inertiajs/react';
import { Copy, Check, Download, Wallet } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, List, PageHeader, Stat, Textarea } from '@/components/ui';
import type { Column } from '@/components/ui';
import { dateTime, money } from '@/lib/format';
import { addDays, monthStart, salonDay, salonToday } from '@/lib/salon';
import type { SalonAttendance, SalonCashClosure, SalonReport, SalonSettings } from '@/types';

type Props = {
    from: string;
    to: string;
    report: SalonReport;
    attendances: SalonAttendance[];
    closure: SalonCashClosure | null;
    settings: SalonSettings;
    cashier: boolean;
};

export default function Index({ from, to, report, attendances, closure, settings, cashier }: Props) {
    const [copied, setCopied] = useState(false);
    const singleDay = from === to;

    function goTo(nextFrom: string, nextTo: string) {
        const query = new URLSearchParams();
        if (nextFrom) query.set('from', nextFrom);
        if (nextTo) query.set('to', nextTo);
        router.get(`/salon/balance?${query.toString()}`, {}, { preserveState: true, preserveScroll: true });
    }

    async function copySummary() {
        await navigator.clipboard.writeText(balanceSummary(report, settings, cashier));
        setCopied(true);
        setTimeout(() => setCopied(false), 2500);
    }

    return (
        <AppLayout title={cashier ? 'Caja de hoy' : 'Balance y caja'}>
            <PageHeader
                title={cashier ? 'Caja de hoy' : 'Balance y caja'}
                description={
                    cashier
                        ? 'Lo que entró y salió hoy. Al final del día cuenta el efectivo y cierra la caja.'
                        : 'Lo que vendió el salón, lo que entró de verdad y lo que quedó. El arqueo cuenta el efectivo del día.'
                }
                actions={
                    <Button onClick={copySummary} variant={copied ? 'primary' : undefined}>
                        {copied ? (
                            <>
                                <Check className="size-4" aria-hidden />
                                Copiado
                            </>
                        ) : (
                            <>
                                <Copy className="size-4" aria-hidden />
                                Copiar resumen
                            </>
                        )}
                    </Button>
                }
            />

            {!cashier && (
                <Card title="Período" className="mb-6">
                    <div className="flex flex-wrap items-end gap-3">
                        <Field label="Desde">
                            <Input type="date" value={from} onChange={(event) => goTo(event.target.value, to)} />
                        </Field>
                        <Field label="Hasta">
                            <Input type="date" value={to} onChange={(event) => goTo(from, event.target.value)} />
                        </Field>
                        <Button onClick={() => goTo(salonToday(), salonToday())}>Hoy</Button>
                        <Button onClick={() => goTo(addDays(salonToday(), -6), salonToday())}>7 días</Button>
                        <Button onClick={() => goTo(monthStart(), salonToday())}>Este mes</Button>
                    </div>
                </Card>
            )}

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Ventas brutas" value={money(report.gross_sales)} />
                <Stat label="Descuentos" value={money(report.total_discounts)} />
                <Stat label="Ventas netas" value={money(report.net_sales)} />
                {cashier ? (
                    <Stat label="Atenciones" value={String(report.completed)} />
                ) : (
                    <Stat label="Utilidad neta" value={money(report.net_profit)} />
                )}
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <div className="space-y-6">
                    <Card title="Caja">
                        <dl className="space-y-2 text-sm">
                            <Money label="Entró en efectivo" value={report.cash_in} />
                            <Money label="Entró por banco (QR + transferencia)" value={report.bank_in} sub />
                            <Money label="Salió en efectivo" value={report.cash_out} negate />
                            <Money label="Salió del banco" value={report.bank_out} negate sub />
                            <Money label="Gastos del salón" value={report.operating_expenses} negate />
                            <Money label="Pagado a especialistas" value={report.stylist_payouts} negate />
                            {Number(report.refunds) > 0 && (
                                <Money label="Anticipos devueltos" value={report.refunds} negate />
                            )}
                            {Number(report.retained_deposits) > 0 && (
                                <Money label="Anticipos retenidos (canceladas)" value={report.retained_deposits} />
                            )}
                            {Number(report.rentals) > 0 && (
                                <Money label="Alquileres entregados (en ventas)" value={report.rentals} />
                            )}
                            {Number(report.deposits_in) > 0 && (
                                <Money label="Garantías recibidas (no es venta)" value={report.deposits_in} />
                            )}
                            {Number(report.deposits_out) > 0 && (
                                <Money label="Garantías devueltas" value={report.deposits_out} negate />
                            )}
                            {Number(report.retained_rentals) > 0 && (
                                <Money label="Retenido de garantías" value={report.retained_rentals} />
                            )}
                            {!cashier && (
                                <Money label="Comisiones devengadas" value={report.commissions_generated} negate />
                            )}
                        </dl>
                        {!cashier && (
                            <p className="mt-4 border-t border-ink/15 pt-3 text-sm text-ink-soft">
                                Las comisiones son gasto del día aunque se paguen después: por eso la utilidad neta las
                                descuenta igual.
                            </p>
                        )}
                    </Card>

                    {report.by_cashier.length > 0 && (
                        <Card title="Cobrado por persona">
                            <ul className="divide-y divide-ink/10">
                                {report.by_cashier.map((line) => (
                                    <li key={line.label} className="flex items-center justify-between gap-3 py-3">
                                        <span className="font-semibold">{line.label}</span>
                                        <span className="tabular-nums">
                                            {money(line.amount)} · {line.count} {line.count === 1 ? 'pago' : 'pagos'}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )}

                    {(Number(report.product_sales) > 0 || Number(report.dye_cost) > 0) && (
                        <Card title="Productos">
                            <dl className="space-y-2 text-sm">
                                <Money label="Vendido en productos" value={report.product_sales} />
                                {report.counter_sales > 0 && (
                                    <p className="text-ink-soft">
                                        {report.counter_sales === 1
                                            ? '1 venta de mostrador, sin servicio.'
                                            : `${report.counter_sales} ventas de mostrador, sin servicio.`}
                                    </p>
                                )}
                                {!cashier && (
                                    <>
                                        <Money label="Costo de lo vendido" value={report.sold_cost} negate sub />
                                        <Money label="Producto usado en servicios" value={report.dye_cost} negate sub />
                                    </>
                                )}
                            </dl>
                            {!cashier && (
                                <p className="mt-4 border-t border-ink/15 pt-3 text-sm text-ink-soft">
                                    Los costos son de referencia: el tinte ya se cuenta como gasto cuando se compra.
                                </p>
                            )}
                        </Card>
                    )}

                    {!cashier && (
                        <Card title="Comisiones del período">
                            {report.commissions_by_stylist.length === 0 ? (
                                <p className="text-sm text-ink-soft">
                                    Ninguna especialista ganó comisiones en el período.
                                </p>
                            ) : (
                                <ul className="divide-y divide-ink/10">
                                    {report.commissions_by_stylist.map((line) => (
                                        <li key={line.label} className="flex items-center justify-between gap-3 py-3">
                                            <span className="font-semibold">{line.label}</span>
                                            <span className="font-display text-lg font-bold tabular-nums">
                                                {money(line.amount)}
                                            </span>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </Card>
                    )}
                </div>

                <div className="space-y-6">
                    {!cashier && (
                        <Card title="Rendimiento por origen">
                            {report.sources.length === 0 ? (
                                <p className="text-sm text-ink-soft">Todavía no hay atenciones en el período.</p>
                            ) : (
                                <ul className="divide-y divide-ink/10">
                                    {report.sources.map((line) => (
                                        <li key={line.label} className="flex items-center justify-between gap-3 py-3">
                                            <div className="min-w-0">
                                                <p className="font-semibold">{line.label}</p>
                                                <p className="text-sm text-ink-soft">
                                                    {line.count} {line.count === 1 ? 'atención' : 'atenciones'}
                                                </p>
                                            </div>
                                            <span className="font-semibold tabular-nums">{money(line.amount)}</span>
                                        </li>
                                    ))}
                                </ul>
                            )}

                            {report.campaigns.length > 0 && (
                                <div className="mt-4 border-t border-ink/15 pt-3">
                                    <p className="mb-2 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                        Campañas
                                    </p>
                                    <ul className="space-y-1 text-sm">
                                        {report.campaigns.map((line) => (
                                            <li key={line.label} className="flex items-center justify-between gap-3">
                                                <span className="min-w-0 truncate">{line.label}</span>
                                                <span className="tabular-nums">
                                                    {money(line.amount)} · {line.count}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                </div>
                            )}
                        </Card>
                    )}

                    {report.discounts_by_reason.length > 0 && (
                        <Card title="Descuentos por motivo">
                            <ul className="divide-y divide-ink/10">
                                {report.discounts_by_reason.map((line) => (
                                    <li key={line.label} className="flex items-center justify-between gap-3 py-3">
                                        <span className="font-semibold">{line.label}</span>
                                        <span className="tabular-nums">
                                            {money(line.amount)} · {line.count}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )}

                    {report.expenses_by_category.length > 0 && (
                        <Card title="Gastos por categoría">
                            <ul className="divide-y divide-ink/10">
                                {report.expenses_by_category.map((line) => (
                                    <li key={line.label} className="flex items-center justify-between gap-3 py-3">
                                        <span className="font-semibold">{line.label}</span>
                                        <span className="tabular-nums">{money(line.amount)}</span>
                                    </li>
                                ))}
                            </ul>
                        </Card>
                    )}
                </div>
            </div>

            {!cashier && (
                <Card
                    title={`Clientas atendidas · ${attendances.length}`}
                    className="mt-6"
                    actions={
                        <Button
                            size="sm"
                            disabled={attendances.length === 0}
                            onClick={() => window.location.assign(`/salon/balance/export?from=${from}&to=${to}`)}
                        >
                            <Download className="size-4" aria-hidden />
                            Descargar CSV
                        </Button>
                    }
                >
                    {attendances.length === 0 ? (
                        <p className="text-sm text-ink-soft">Nadie fue atendida y cobrada en el período.</p>
                    ) : (
                        <List
                            items={attendances}
                            columns={attendanceColumns}
                            itemKey={(row) => `${row.kind}-${row.id}`}
                        />
                    )}
                </Card>
            )}

            {closure?.stale_at && (
                <div className="mt-6 border border-thread/50 bg-thread/10 p-4 text-sm text-thread-dark">
                    <p className="font-semibold">Este cierre quedó desactualizado.</p>
                    <p>
                        Se corrigió una atención de este día después de cerrar la caja ({dateTime(closure.stale_at)}).
                        Vuelve a contar el efectivo y cierra el día otra vez.
                    </p>
                </div>
            )}

            {singleDay && (
                <ArqueoCard day={from} report={report} closure={closure} cashier={cashier} className="mt-6" />
            )}
        </AppLayout>
    );
}

const attendanceColumns: Column<SalonAttendance>[] = [
    {
        label: 'Clienta',
        slot: 'title',
        cell: (row) =>
            row.kind === 'sale' ? (
                <span className="font-semibold">
                    <Badge tone="ochre">Venta</Badge> {row.client_name || 'Clienta de paso'}
                </span>
            ) : (
                <Link href={`/salon/appointments/${row.id}`} className="font-semibold hover:underline">
                    {row.client_name}
                </Link>
            ),
    },
    {
        label: 'Día',
        cell: (row) => `${salonDay(row.date)} · ${row.time}`,
        className: 'whitespace-nowrap',
    },
    {
        label: 'Servicios',
        cell: (row) => (
            <div className="min-w-0">
                <p>{row.services}</p>
                <p className="text-xs text-ink-soft">
                    {[
                        row.specialists,
                        Number(row.products) > 0 && row.kind === 'appointment'
                            ? `productos ${money(row.products)}`
                            : '',
                    ]
                        .filter(Boolean)
                        .join(' · ')}
                </p>
            </div>
        ),
    },
    {
        label: 'Descuento',
        labelled: true,
        cell: (row) =>
            Number(row.discount) > 0
                ? `${money(row.discount)}${row.discount_reason ? ` · ${row.discount_reason}` : ''}`
                : '—',
    },
    { label: 'Pagos', cell: (row) => row.payments || '—' },
    {
        label: 'Comisión',
        labelled: true,
        cell: (row) => money(row.commission),
        className: 'tabular-nums',
    },
    {
        label: 'Origen',
        cell: (row) => (row.campaign ? `${row.source} · ${row.campaign}` : row.source),
    },
    {
        label: 'Total',
        slot: 'amount',
        cell: (row) => money(row.total),
        className: 'text-right font-semibold tabular-nums whitespace-nowrap',
    },
    {
        label: 'Saldo',
        slot: 'badge',
        cell: (row) => (
            <span className="flex flex-wrap justify-end gap-1">
                {Number(row.balance) > 0 && <Badge tone="thread">Debe {money(row.balance)}</Badge>}
                {row.corrections > 0 && <Badge tone="ochre">Corregida</Badge>}
            </span>
        ),
    },
];

function ArqueoCard({
    day,
    report,
    closure,
    cashier,
    className,
}: {
    day: string;
    report: SalonReport;
    closure: SalonCashClosure | null;
    cashier: boolean;
    className?: string;
}) {
    const [opening, setOpening] = useState(closure?.opening_cash ?? '0.00');
    const [counted, setCounted] = useState(closure?.counted_cash ?? '');

    const expected = Number(opening || 0) + Number(report.cash_in) - Number(report.cash_out);
    const difference = Number(counted || 0) - expected;

    return (
        <Card title={`Arqueo y cierre · ${salonDay(day)}`} className={className}>
            <p className="mb-4 text-sm text-ink-soft">
                Cuenta el efectivo del cajón y cierra el día. El balance queda congelado con los números de hoy; si
                contaste mal, vuelve a cerrar y se rehace.
            </p>

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <Form action="/salon/balance" method="post">
                    {({ errors, processing }) => (
                        <div className="space-y-4">
                            <input type="hidden" name="closure_date" value={day} />

                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="Fondo inicial (Bs)" error={errors.opening_cash}>
                                    <Input
                                        name="opening_cash"
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        required
                                        value={opening}
                                        onChange={(event) => setOpening(event.target.value)}
                                    />
                                </Field>
                                <Field label="Efectivo contado (Bs)" error={errors.counted_cash}>
                                    <Input
                                        name="counted_cash"
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        required
                                        placeholder="0.00"
                                        value={counted}
                                        onChange={(event) => setCounted(event.target.value)}
                                    />
                                </Field>
                            </div>

                            <dl className="space-y-2 border-t border-ink/15 pt-3 text-sm">
                                <Money label="La caja debía tener" value={expected.toFixed(2)} />
                                <div className="flex items-start justify-between gap-3">
                                    <dt className="text-ink-soft">Diferencia</dt>
                                    <dd className="text-right font-semibold tabular-nums">
                                        {counted === '' ? (
                                            <span className="text-ink-soft">—</span>
                                        ) : difference === 0 ? (
                                            <Badge tone="moss">Caja exacta</Badge>
                                        ) : (
                                            <span className={difference > 0 ? 'text-moss-dark' : 'text-thread-dark'}>
                                                {difference > 0 ? '+' : ''}
                                                {money(difference.toFixed(2))}
                                            </span>
                                        )}
                                    </dd>
                                </div>
                            </dl>

                            <Field label="Nota del cierre (opcional)" error={errors.notes}>
                                <Textarea
                                    name="notes"
                                    rows={2}
                                    maxLength={400}
                                    defaultValue={closure?.notes ?? ''}
                                    placeholder="Faltó una moneda de 5"
                                />
                            </Field>

                            <Button type="submit" variant="primary" disabled={processing}>
                                <Wallet className="size-4" aria-hidden />
                                {processing ? 'Cerrando…' : closure ? 'Volver a cerrar el día' : 'Cerrar el día'}
                            </Button>
                        </div>
                    )}
                </Form>

                {closure ? (
                    <div className="border-t border-ink/15 pt-4 lg:border-t-0 lg:pt-0">
                        <p className="mb-2 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                            Último cierre
                        </p>
                        <dl className="space-y-2 text-sm">
                            <Money label="Fondo inicial" value={closure.opening_cash} />
                            <Money label="Esperaba" value={closure.expected_cash} />
                            <Money label="Contado" value={closure.counted_cash} />
                            <Money label="Diferencia" value={closure.cash_difference} />
                            {!cashier && <Money label="Utilidad neta" value={closure.net_profit} />}
                        </dl>
                    </div>
                ) : (
                    <EmptyState
                        title="Hoy todavía no cerraste"
                        hint="Al final del día, cuenta el efectivo y guarda el cierre: queda el resumen congelado para revisarlo cuando quieras."
                    />
                )}
            </div>
        </Card>
    );
}

function Money({
    label,
    value,
    negate = false,
    sub = false,
}: {
    label: string;
    value: string | number;
    negate?: boolean;
    sub?: boolean;
}) {
    return (
        <div className="flex items-start justify-between gap-3">
            <dt className={sub ? 'pl-3 text-ink-soft' : 'text-ink-soft'}>{label}</dt>
            <dd className={`text-right font-semibold tabular-nums ${negate ? 'text-thread-dark' : ''}`}>
                {negate ? '−' : ''}
                {money(value)}
            </dd>
        </div>
    );
}

function balanceSummary(report: SalonReport, settings: SalonSettings, cashier: boolean): string {
    const range =
        report.from === report.to ? salonDay(report.from) : `${salonDay(report.from)} al ${salonDay(report.to)}`;
    const lines = [
        `Balance de ${settings.name} — ${range}`,
        '',
        `Atenciones: ${report.completed}`,
        `Ventas brutas: ${money(report.gross_sales)}`,
        `Descuentos: ${money(report.total_discounts)}`,
        `Ventas netas: ${money(report.net_sales)}`,
        ...(Number(report.product_sales) > 0 ? [`De eso, productos: ${money(report.product_sales)}`] : []),
        ...(Number(report.rentals) > 0 ? [`De eso, alquileres: ${money(report.rentals)}`] : []),
        ...(Number(report.retained_rentals) > 0 ? [`Retenido de garantías: ${money(report.retained_rentals)}`] : []),
        `Gastos: ${money(report.operating_expenses)}`,
        ...(cashier
            ? []
            : [
                  `Comisiones devengadas: ${money(report.commissions_generated)}`,
                  `Utilidad neta: ${money(report.net_profit)}`,
              ]),
        '',
        `Caja: entró ${money(report.cash_in)} en efectivo y ${money(report.bank_in)} por banco.`,
        `Salió ${money(report.cash_out)} del efectivo y ${money(report.bank_out)} del banco.`,
    ];
    if (report.sources.length > 0) {
        lines.push('', 'Por origen:');
        for (const source of report.sources) {
            lines.push(`- ${source.label}: ${source.count} atenciones, ${money(source.amount)}`);
        }
    }

    return lines.join('\n');
}
