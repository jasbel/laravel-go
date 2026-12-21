import { useState } from 'react';
import { Form, router } from '@inertiajs/react';
import { ArrowDownLeft, ArrowUpRight, Check, Copy, Paperclip, Plus, Trash2, Wallet } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    PageHeader,
    Select,
    Stat,
    Textarea,
    useConfirm,
} from '@/components/ui';
import { money } from '@/lib/format';
import { addDays, methodLabels, monthStart, salonDay, salonToday } from '@/lib/salon';
import type { CashClosure, CashMovement, CashRegister, CashReport, SalonMethod } from '@/types';

type Props = {
    register: CashRegister;
    from: string;
    to: string;
    report: CashReport;
    movements: CashMovement[];
    closure: CashClosure | null;
    income: string[];
    expenses: string[];
    methods: string[];
    labels: Record<string, string>;
};

export default function Show({
    register,
    from,
    to,
    report,
    movements,
    closure,
    income,
    expenses,
    methods,
    labels,
}: Props) {
    const [copied, setCopied] = useState(false);
    const confirmDelete = useConfirm('¿Eliminar este movimiento?');
    const base = `/cash/${register.id}`;
    const hasOrders = register.section !== null;

    function goTo(nextFrom: string, nextTo: string) {
        const query = new URLSearchParams();
        if (nextFrom) query.set('from', nextFrom);
        if (nextTo) query.set('to', nextTo);
        router.get(`${base}?${query.toString()}`, {}, { preserveState: true, preserveScroll: true });
    }

    async function copySummary() {
        await navigator.clipboard.writeText(summary(register, report, closure));
        setCopied(true);
        setTimeout(() => setCopied(false), 2500);
    }

    return (
        <AppLayout title={`Caja · ${register.name}`}>
            <PageHeader
                title={`Caja · ${register.name}`}
                description={
                    hasOrders
                        ? 'Los abonos verificados de los pedidos entran solos; los gastos y lo cobrado fuera del sistema se anotan aquí.'
                        : 'Anota lo que entra y sale, y cierra el día contando el efectivo.'
                }
                actions={
                    <Button onClick={copySummary} variant={copied ? 'primary' : undefined}>
                        {copied ? <Check className="size-4" aria-hidden /> : <Copy className="size-4" aria-hidden />}
                        {copied ? 'Copiado' : 'Copiar resumen'}
                    </Button>
                }
            />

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

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Entró en efectivo" value={money(report.cash_in)} />
                <Stat label="Entró por banco" value={money(report.bank_in)} />
                <Stat label="Salió" value={money(Number(report.cash_out) + Number(report.bank_out))} />
                <Stat label="Flujo neto" value={money(report.net_flow)} />
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <div className="space-y-6">
                    <MovementForm base={base} income={income} expenses={expenses} methods={methods} labels={labels} />

                    <Card title="Resumen">
                        <dl className="space-y-2 text-sm">
                            {hasOrders && (
                                <Money
                                    label={`Abonos de pedidos (${report.order_payment_count})`}
                                    value={report.order_payments}
                                />
                            )}
                            {report.payments_by_kind.map((line) => (
                                <Money key={line.label} label={line.label} value={line.amount} sub />
                            ))}
                            <Money label="Ingresos anotados" value={report.manual_in} />
                            {report.income_by_category.map((line) => (
                                <Money key={line.label} label={line.label} value={line.amount} sub />
                            ))}
                            <Money label="Egresos anotados" value={report.manual_out} negate />
                            {report.expense_by_category.map((line) => (
                                <Money key={line.label} label={line.label} value={line.amount} negate sub />
                            ))}
                        </dl>
                    </Card>
                </div>

                <Card title={`Movimientos anotados · ${movements.length}`}>
                    {movements.length === 0 ? (
                        <EmptyState
                            title="Nada anotado en el período"
                            hint="Cada ingreso o egreso que anotes entra al resumen y al arqueo del día."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {movements.map((movement) => (
                                <li key={movement.id} className="flex items-start justify-between gap-3 py-3">
                                    <div className="min-w-0">
                                        <p className="font-semibold">{movement.description}</p>
                                        <p className="mt-0.5 text-sm text-ink-soft">
                                            {salonDay(movement.movement_date)} ·{' '}
                                            {methodLabels[movement.method as SalonMethod] ?? movement.method}
                                            {movement.created_by ? ` · ${movement.created_by.name}` : ''}
                                        </p>
                                        <div className="mt-1.5 flex flex-wrap gap-1.5">
                                            <Badge tone={movement.direction === 'in' ? 'moss' : 'thread'}>
                                                {labels[movement.category] ?? movement.category}
                                            </Badge>
                                            {movement.receipt_path && (
                                                <a
                                                    href={`${base}/movements/${movement.id}/receipt`}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="inline-flex items-center gap-1 text-xs font-semibold text-denim underline"
                                                >
                                                    <Paperclip className="size-3.5" aria-hidden />
                                                    Recibo
                                                </a>
                                            )}
                                        </div>
                                    </div>
                                    <div className="flex shrink-0 items-center gap-2">
                                        <p
                                            className={`font-display text-lg font-bold tabular-nums ${
                                                movement.direction === 'out' ? 'text-thread-dark' : ''
                                            }`}
                                        >
                                            {movement.direction === 'out' ? '−' : '+'}
                                            {money(movement.amount)}
                                        </p>
                                        <Form
                                            action={`${base}/movements/${movement.id}`}
                                            method="delete"
                                            onBefore={confirmDelete}
                                            options={{ preserveScroll: true }}
                                        >
                                            {({ processing }) => (
                                                <Button
                                                    type="submit"
                                                    size="sm"
                                                    variant="ghost"
                                                    disabled={processing}
                                                    aria-label="Eliminar"
                                                >
                                                    <Trash2 className="size-4" aria-hidden />
                                                </Button>
                                            )}
                                        </Form>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>

            {from === to && <ArqueoCard base={base} day={from} report={report} closure={closure} className="mt-6" />}
        </AppLayout>
    );
}

function MovementForm({
    base,
    income,
    expenses,
    methods,
    labels,
}: {
    base: string;
    income: string[];
    expenses: string[];
    methods: string[];
    labels: Record<string, string>;
}) {
    const [direction, setDirection] = useState<'in' | 'out'>('out');
    const categories = direction === 'in' ? income : expenses;

    return (
        <Card title="Anotar un movimiento">
            <Form action={`${base}/movements`} method="post" resetOnSuccess={['amount', 'description', 'receipt']}>
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <input type="hidden" name="direction" value={direction} />
                        <div className="grid grid-cols-2 gap-2">
                            <Button
                                variant={direction === 'out' ? 'primary' : 'secondary'}
                                onClick={() => setDirection('out')}
                            >
                                <ArrowUpRight className="size-4" aria-hidden />
                                Egreso
                            </Button>
                            <Button
                                variant={direction === 'in' ? 'primary' : 'secondary'}
                                onClick={() => setDirection('in')}
                            >
                                <ArrowDownLeft className="size-4" aria-hidden />
                                Ingreso
                            </Button>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Cuánto (Bs)" error={errors.amount}>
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
                            <Field label="Día" error={errors.date}>
                                <Input type="date" name="date" defaultValue={salonToday()} />
                            </Field>
                        </div>

                        <Field label="Qué fue" error={errors.category}>
                            <Select key={direction} name="category" required defaultValue={categories[0]}>
                                {categories.map((category) => (
                                    <option key={category} value={category}>
                                        {labels[category] ?? category}
                                    </option>
                                ))}
                            </Select>
                        </Field>

                        <Field label="Detalle" error={errors.description}>
                            <Textarea
                                name="description"
                                rows={2}
                                maxLength={255}
                                required
                                placeholder={direction === 'in' ? 'Venta de mostrador' : 'Bolsas y etiquetas'}
                            />
                        </Field>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label={direction === 'in' ? 'Cobrado con' : 'Pagado con'} error={errors.method}>
                                <Select name="method" required defaultValue={methods[0]}>
                                    {methods.map((method) => (
                                        <option key={method} value={method}>
                                            {methodLabels[method as SalonMethod] ?? method}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Field label="Foto del recibo (opcional)" error={errors.receipt}>
                                <input
                                    type="file"
                                    name="receipt"
                                    accept="image/*"
                                    capture="environment"
                                    className="w-full text-sm"
                                />
                            </Field>
                        </div>

                        <Button type="submit" variant="primary" disabled={processing}>
                            <Plus className="size-4" aria-hidden />
                            {processing ? 'Guardando…' : direction === 'in' ? 'Anotar ingreso' : 'Anotar egreso'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function ArqueoCard({
    base,
    day,
    report,
    closure,
    className,
}: {
    base: string;
    day: string;
    report: CashReport;
    closure: CashClosure | null;
    className?: string;
}) {
    const [opening, setOpening] = useState(closure?.opening_cash ?? '0.00');
    const [counted, setCounted] = useState(closure?.counted_cash ?? '');

    const expected = Number(opening || 0) + Number(report.cash_in) - Number(report.cash_out);
    const difference = Number(counted || 0) - expected;

    return (
        <Card title={`Arqueo y cierre · ${salonDay(day)}`} className={className}>
            <p className="mb-4 text-sm text-ink-soft">
                Cuenta el efectivo del cajón y cierra el día. Si contaste mal, vuelve a cerrar y se rehace.
            </p>

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <Form action={`${base}/closures`} method="post" options={{ preserveScroll: true }}>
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
                                        ) : Math.abs(difference) < 0.005 ? (
                                            <Badge tone="moss">Caja exacta</Badge>
                                        ) : (
                                            <span className={difference > 0 ? 'text-moss' : 'text-thread-dark'}>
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
                            <Money label="Entró por banco" value={closure.bank_in} />
                        </dl>
                    </div>
                ) : (
                    <EmptyState
                        title="Este día todavía no se cerró"
                        hint="Al final del día cuenta el efectivo y guarda el cierre: queda congelado para revisarlo cuando quieras."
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

function summary(register: CashRegister, report: CashReport, closure: CashClosure | null): string {
    const range =
        report.from === report.to ? salonDay(report.from) : `${salonDay(report.from)} al ${salonDay(report.to)}`;
    const lines = [
        `Caja de ${register.name} — ${range}`,
        '',
        `Entró ${money(report.cash_in)} en efectivo y ${money(report.bank_in)} por banco.`,
        `Salió ${money(report.cash_out)} del efectivo y ${money(report.bank_out)} del banco.`,
        `Flujo neto: ${money(report.net_flow)}`,
    ];
    if (register.section !== null) {
        lines.push(`Abonos de pedidos: ${report.order_payment_count} por ${money(report.order_payments)}`);
    }
    if (closure) {
        lines.push(
            '',
            `Arqueo: esperaba ${money(closure.expected_cash)}, contado ${money(closure.counted_cash)}, diferencia ${money(closure.cash_difference)}.`,
        );
    }

    return lines.join('\n');
}
