import { Form, router } from '@inertiajs/react';
import { Paperclip, Plus, Receipt, Trash2 } from 'lucide-react';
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
    Textarea,
    useConfirm,
} from '@/components/ui';
import { money } from '@/lib/format';
import { expenseLabels, methodLabels, salonDay, salonToday } from '@/lib/salon';
import type { SalonExpense, SalonMethod } from '@/types';

type Props = {
    from: string;
    to: string;
    expenses: SalonExpense[];
    total: string;
    categories: string[];
    methods: string[];
};

export default function Index({ from, to, expenses, total, categories, methods }: Props) {
    const confirmDelete = useConfirm('¿Eliminar este egreso?');

    function goTo(nextFrom: string, nextTo: string) {
        const query = new URLSearchParams();
        if (nextFrom) query.set('from', nextFrom);
        if (nextTo) query.set('to', nextTo);
        router.get(`/salon/expenses?${query.toString()}`, {}, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout title="Egresos">
            <PageHeader
                title="Egresos"
                description="Insumos, publicidad, alquiler y los gastos chicos. Se anotan el mismo día, con una foto del recibo si la hay."
                actions={
                    <Button href="/salon/balance">
                        <Receipt className="size-4" aria-hidden />
                        Ver balance
                    </Button>
                }
            />

            <div className="grid items-start gap-6 lg:grid-cols-[1fr_1.4fr]">
                <ExpenseForm categories={categories} methods={methods} />

                <div className="space-y-6">
                    <Card title="Período">
                        <div className="flex flex-wrap items-end gap-3">
                            <Field label="Desde">
                                <Input type="date" value={from} onChange={(event) => goTo(event.target.value, to)} />
                            </Field>
                            <Field label="Hasta">
                                <Input type="date" value={to} onChange={(event) => goTo(from, event.target.value)} />
                            </Field>
                            <Button onClick={() => goTo(salonToday(), salonToday())}>Hoy</Button>
                        </div>
                    </Card>

                    <Card title={`Gastos · ${money(total)}`}>
                        {expenses.length === 0 ? (
                            <EmptyState
                                title="Sin gastos en el período"
                                hint="Cada egreso que anotes entra al balance del día y al arqueo de la caja."
                            />
                        ) : (
                            <ul className="divide-y divide-ink/10">
                                {expenses.map((expense) => (
                                    <li key={expense.id} className="flex items-start justify-between gap-3 py-3">
                                        <div className="min-w-0">
                                            <p className="font-semibold">{expense.description}</p>
                                            <p className="mt-0.5 text-sm text-ink-soft">
                                                {salonDay(expense.expense_date)} ·{' '}
                                                {methodLabels[expense.method] ?? expense.method}
                                                {expense.created_by ? ` · ${expense.created_by.name}` : ''}
                                            </p>
                                            <div className="mt-1.5 flex flex-wrap gap-1.5">
                                                <Badge tone="ink">
                                                    {expenseLabels[expense.category] ?? expense.category}
                                                </Badge>
                                                {expense.receipt_path && (
                                                    <a
                                                        href={`/salon/expenses/${expense.id}/receipt`}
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
                                            <p className="font-display text-lg font-bold tabular-nums">
                                                {money(expense.amount)}
                                            </p>
                                            <Form
                                                action={`/salon/expenses/${expense.id}`}
                                                method="delete"
                                                onBefore={confirmDelete}
                                            >
                                                {({ processing }) => (
                                                    <Button
                                                        type="submit"
                                                        size="sm"
                                                        variant="ghost"
                                                        disabled={processing}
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
            </div>
        </AppLayout>
    );
}

function ExpenseForm({ categories, methods }: { categories: string[]; methods: string[] }) {
    return (
        <Card title="Anotar un gasto">
            <Form action="/salon/expenses" method="post">
                {({ errors, processing }) => (
                    <div className="space-y-4">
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
                            <Select name="category" required defaultValue={categories[0]}>
                                {categories.map((category) => (
                                    <option key={category} value={category}>
                                        {expenseLabels[category] ?? category}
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
                                placeholder="Shampoo y ampollas"
                            />
                        </Field>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Pagado con" error={errors.method}>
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
                            {processing ? 'Guardando…' : 'Registrar egreso'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
