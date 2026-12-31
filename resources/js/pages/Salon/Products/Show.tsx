import { Form, Link } from '@inertiajs/react';
import { ClipboardCheck } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { EntryForm, ProductForm } from '@/components/SalonStockForms';
import { Button, Card, EmptyState, Field, Input, PageHeader, Stat } from '@/components/ui';
import { money } from '@/lib/format';
import { productLabel, quantity, salonDay, stockKindLabels, stockLabel } from '@/lib/salon';
import type { SalonMethod, SalonProduct, SalonStockMovement } from '@/types';

type Props = {
    product: SalonProduct;
    movements: SalonStockMovement[];
    methods: SalonMethod[];
    cashier: boolean;
    photo: string | null;
};

export default function Show({ product, movements, methods, cashier, photo }: Props) {
    const [editing, setEditing] = useState(false);
    const label = productLabel(product);

    return (
        <AppLayout title={label}>
            <PageHeader
                title={label}
                description={`Tubo de ${Number(product.package_size)} ${product.unit}`}
                actions={
                    <>
                        {!cashier && <Button onClick={() => setEditing((current) => !current)}>Editar</Button>}
                        <Button href="/salon/products">Volver al inventario</Button>
                    </>
                }
            />

            {photo && <img src={photo} alt={label} className="mb-6 size-32 object-cover" />}

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Queda" value={stockLabel(product)} />
                <Stat label="En gramos" value={quantity(Number(product.stock), product.unit)} />
                <Stat label="Avisa con" value={quantity(Number(product.min_stock), product.unit)} />
                {cashier ? (
                    <Stat label="Precio del tubo" value={money(product.package_price)} />
                ) : (
                    <Stat label="Costo del tubo" value={money(product.package_cost)} />
                )}
            </div>

            {editing && (
                <Card title="Editar tinte" className="mb-6">
                    <ProductForm product={product} onDone={() => setEditing(false)} />
                </Card>
            )}

            <div className="grid items-start gap-6 lg:grid-cols-3">
                <div className="space-y-6">
                    <Card title="Llegaron tubos">
                        <EntryForm product={product} methods={methods} />
                    </Card>
                    {!cashier && <CountCard product={product} />}
                </div>

                <Card title="Historial" className="lg:col-span-2">
                    {movements.length === 0 ? (
                        <EmptyState
                            title="Sin movimientos"
                            hint="Cada entrada, uso en una atención o conteo queda aquí."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {movements.map((movement) => {
                                const amount = Number(movement.quantity);

                                return (
                                    <li key={movement.id} className="flex items-start justify-between gap-3 py-3">
                                        <div className="min-w-0">
                                            <p className="font-semibold">
                                                {stockKindLabels[movement.kind]}
                                                {movement.appointment && (
                                                    <>
                                                        {' · '}
                                                        <Link
                                                            href={`/salon/appointments/${movement.appointment_id}`}
                                                            className="underline"
                                                        >
                                                            {movement.appointment.client_name}
                                                        </Link>
                                                    </>
                                                )}
                                            </p>
                                            <p className="mt-0.5 text-sm text-ink-soft">
                                                {salonDay(movement.movement_date, { day: 'numeric', month: 'short' })}
                                                {movement.created_by ? ` · ${movement.created_by.name}` : ''}
                                                {movement.note ? ` · ${movement.note}` : ''}
                                            </p>
                                        </div>
                                        <div className="shrink-0 text-right">
                                            <span
                                                className={`font-semibold tabular-nums ${amount >= 0 ? 'text-moss' : 'text-ink'}`}
                                            >
                                                {amount >= 0 ? '+' : '−'}
                                                {quantity(Math.abs(amount), product.unit)}
                                            </span>
                                            {!cashier && Number(movement.unit_cost) > 0 && (
                                                <p className="mt-1 text-xs text-ink-soft tabular-nums">
                                                    {money(Math.abs(amount) * Number(movement.unit_cost))}
                                                </p>
                                            )}
                                        </div>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </Card>
            </div>
        </AppLayout>
    );
}

/** El conteo del estante: deja el stock en lo que hay de verdad, con su motivo. */
function CountCard({ product }: { product: SalonProduct }) {
    return (
        <Card title="Ajustar por conteo">
            <Form
                action={`/salon/products/${product.id}/counts`}
                method="post"
                resetOnSuccess
                options={{ preserveScroll: true }}
            >
                {({ errors, processing }) => (
                    <div className="space-y-3">
                        <p className="text-sm text-ink-soft">
                            Si al contar el estante hay otra cantidad, escríbela en {product.unit}. La diferencia queda
                            anotada.
                        </p>
                        <Field label={`Hay en total (${product.unit})`} error={errors.counted}>
                            <Input name="counted" type="number" inputMode="decimal" min="0" step="0.5" required />
                        </Field>
                        <Field label="Motivo" error={errors.note}>
                            <Input
                                name="note"
                                required
                                maxLength={255}
                                placeholder="Conteo de fin de mes, tubo roto…"
                            />
                        </Field>
                        <Button type="submit" disabled={processing}>
                            <ClipboardCheck className="size-4" aria-hidden />
                            {processing ? 'Guardando…' : 'Guardar conteo'}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
