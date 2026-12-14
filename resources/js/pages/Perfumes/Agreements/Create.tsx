import { useMemo, useState } from 'react';
import { Form } from '@inertiajs/react';
import { Plus, Trash2 } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, Field, Input, PageHeader, Select, Textarea } from '@/components/ui';
import { money } from '@/lib/format';
import type { Product } from '@/types';

type Props = {
    products: Product[];
    defaultHours: number;
};

type Row = { productId: string; quantity: string };

export default function Create({ products, defaultHours }: Props) {
    const [rows, setRows] = useState<Row[]>([{ productId: products[0] ? String(products[0].id) : '', quantity: '1' }]);
    const [agreedTotal, setAgreedTotal] = useState('');

    const summary = useMemo(() => {
        let regular = 0;
        let cost = 0;
        let hasCost = false;
        let minSum = 0;
        let hasMin = false;

        for (const row of rows) {
            const product = products.find((p) => String(p.id) === row.productId);
            const qty = Math.max(0, Number(row.quantity) || 0);
            if (!product || qty <= 0) {
                continue;
            }
            regular += Number(product.price) * qty;
            if (product.cost_price) {
                hasCost = true;
                cost += Number(product.cost_price) * qty;
            }
            if (product.min_price) {
                hasMin = true;
                minSum += Number(product.min_price) * qty;
            }
        }

        const agreed = Number(agreedTotal) || 0;
        const discount = agreed > 0 ? Math.max(0, regular - agreed) : 0;
        const profit = hasCost && agreed > 0 ? agreed - cost : null;

        return { regular, cost, hasCost, minSum, hasMin, agreed, discount, profit };
    }, [rows, products, agreedTotal]);

    const updateRow = (index: number, patch: Partial<Row>) =>
        setRows((current) => current.map((row, i) => (i === index ? { ...row, ...patch } : row)));

    const addRow = () =>
        setRows((current) => [...current, { productId: products[0] ? String(products[0].id) : '', quantity: '1' }]);

    const removeRow = (index: number) =>
        setRows((current) => (current.length > 1 ? current.filter((_, i) => i !== index) : current));

    return (
        <AppLayout title="Nuevo acuerdo de rebaja">
            <PageHeader
                title="Crear acuerdo de precio"
                description="Arma un enlace y código único con la rebaja acordada con tu cliente para enviárselo por WhatsApp."
                actions={<Button href="/perfumes/agreements">Volver a acuerdos</Button>}
            />

            <Form action="/perfumes/agreements" method="post">
                {({ errors, processing }) => (
                    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                        <div className="space-y-6">
                            <Card title="Perfumes del acuerdo">
                                <div className="space-y-3">
                                    {rows.map((row, index) => (
                                        <div
                                            key={index}
                                            className="grid grid-cols-[minmax(0,1fr)_88px_auto] items-end gap-2.5"
                                        >
                                            <Field label={index === 0 ? 'Perfume' : ''}>
                                                <Select
                                                    name={`items[${index}][product_id]`}
                                                    value={row.productId}
                                                    onChange={(e) => updateRow(index, { productId: e.target.value })}
                                                    required
                                                >
                                                    <option value="" disabled>
                                                        Elige un perfume
                                                    </option>
                                                    {products.map((product) => (
                                                        <option key={product.id} value={product.id}>
                                                            {product.name}
                                                            {product.brand ? ` (${product.brand})` : ''} ·{' '}
                                                            {money(product.price)}
                                                        </option>
                                                    ))}
                                                </Select>
                                            </Field>
                                            <Field label={index === 0 ? 'Cant.' : ''}>
                                                <Input
                                                    name={`items[${index}][quantity]`}
                                                    type="number"
                                                    min="1"
                                                    max="50"
                                                    value={row.quantity}
                                                    onChange={(e) => updateRow(index, { quantity: e.target.value })}
                                                    required
                                                />
                                            </Field>
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => removeRow(index)}
                                                disabled={rows.length === 1}
                                                aria-label="Quitar perfume"
                                            >
                                                <Trash2 className="size-4" aria-hidden />
                                            </Button>
                                        </div>
                                    ))}
                                </div>

                                <Button onClick={addRow} className="mt-4" size="sm">
                                    <Plus className="size-4" aria-hidden />
                                    Agregar otro perfume
                                </Button>

                                {errors.items && (
                                    <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.items}</p>
                                )}
                            </Card>

                            <Card title="Precio acordado y cliente">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field
                                        label="Precio final acordado (Bs)"
                                        error={errors.agreed_total}
                                        hint="El monto exacto que pagará el cliente por todo este acuerdo."
                                    >
                                        <Input
                                            name="agreed_total"
                                            type="text"
                                            inputMode="decimal"
                                            value={agreedTotal}
                                            onChange={(e) => setAgreedTotal(e.target.value)}
                                            required
                                            placeholder={summary.regular > 0 ? String(summary.regular) : '200.00'}
                                        />
                                    </Field>
                                    <Field
                                        label="Vigencia (horas)"
                                        error={errors.expires_hours}
                                        hint="Después de ese tiempo el enlace caduca solo."
                                    >
                                        <Input
                                            name="expires_hours"
                                            type="number"
                                            min="1"
                                            max="720"
                                            defaultValue={String(defaultHours)}
                                            required
                                        />
                                    </Field>
                                    <Field label="Nombre del cliente (opcional)" error={errors.customer_name}>
                                        <Input name="customer_name" placeholder="Ana Pérez" />
                                    </Field>
                                    <Field
                                        label="WhatsApp del cliente (opcional)"
                                        error={errors.customer_phone}
                                        hint="Si lo pones, tendrás botón directo para enviarle el enlace."
                                    >
                                        <Input name="customer_phone" inputMode="numeric" placeholder="70712345" />
                                    </Field>
                                    <Field
                                        label="Nota para el cliente (opcional)"
                                        error={errors.seller_note}
                                        className="sm:col-span-2"
                                    >
                                        <Textarea
                                            name="seller_note"
                                            rows={2}
                                            placeholder="Ej: Precio especial acordado por llevar 2 perfumes."
                                        />
                                    </Field>
                                </div>
                            </Card>
                        </div>

                        <Card title="Resumen de margen" className="lg:sticky lg:top-8">
                            <dl className="space-y-2.5 text-sm">
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Precio normal ofrecido</dt>
                                    <dd className="font-semibold tabular-nums">{money(summary.regular)}</dd>
                                </div>
                                {summary.hasMin && (
                                    <div className="flex justify-between gap-4">
                                        <dt className="text-ink-soft">Suma de precios piso</dt>
                                        <dd className="font-semibold tabular-nums">{money(summary.minSum)}</dd>
                                    </div>
                                )}
                                {summary.hasCost && (
                                    <div className="flex justify-between gap-4">
                                        <dt className="text-ink-soft">Tu costo total</dt>
                                        <dd className="font-semibold tabular-nums">{money(summary.cost)}</dd>
                                    </div>
                                )}
                                {summary.agreed > 0 && (
                                    <>
                                        <div className="flex justify-between gap-4 border-t border-ink/15 pt-2.5">
                                            <dt className="text-ink-soft">Rebaja otorgada</dt>
                                            <dd className="font-semibold text-thread-dark tabular-nums">
                                                − {money(summary.discount)}
                                            </dd>
                                        </div>
                                        <div className="flex justify-between gap-4">
                                            <dt className="font-semibold text-ink">Total acordado</dt>
                                            <dd className="font-display text-xl font-bold tabular-nums">
                                                {money(summary.agreed)}
                                            </dd>
                                        </div>
                                        {summary.profit !== null && (
                                            <div
                                                className={`mt-2 border px-3 py-2 text-sm font-semibold ${
                                                    summary.profit < 0
                                                        ? 'border-thread bg-thread/10 text-thread-dark'
                                                        : 'border-moss/40 bg-moss/10 text-moss'
                                                }`}
                                            >
                                                {summary.profit < 0
                                                    ? `Atención: quedas por debajo del costo (${money(summary.profit)}).`
                                                    : `Ganancia estimada: ${money(summary.profit)}`}
                                            </div>
                                        )}
                                    </>
                                )}
                            </dl>

                            <Button
                                type="submit"
                                variant="primary"
                                disabled={processing || products.length === 0}
                                className="mt-5 w-full"
                            >
                                {processing ? 'Creando acuerdo…' : 'Crear enlace de acuerdo'}
                            </Button>
                        </Card>
                    </div>
                )}
            </Form>
        </AppLayout>
    );
}
