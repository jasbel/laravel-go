import { Form } from '@inertiajs/react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, Field, Input, PageHeader } from '@/components/ui';
import type { StoreSettings } from '@/types';

export default function Index({ settings }: { settings: StoreSettings }) {
    return (
        <AppLayout title="Ajustes">
            <PageHeader
                title="Ajustes"
                description="Las reglas de cobranza que la tienda cambia sin tocar el código."
            />

            <Card title="Anticipo mínimo">
                <p className="mb-4 text-sm text-ink-soft">
                    Qué parte del total tiene que cubrir el primer abono de un pedido para reservarlo. Los abonos
                    siguientes son libres: el cliente paga de a cuanto pueda hasta cerrar su saldo. En cero no se pide
                    anticipo.
                </p>

                <Form action="/settings" method="patch">
                    {({ errors, processing }) => (
                        <div className="grid gap-4 sm:max-w-xs">
                            <Field label="Anticipo mínimo (%)" error={errors.min_deposit_percent}>
                                <Input
                                    type="number"
                                    name="min_deposit_percent"
                                    min={0}
                                    max={100}
                                    step={1}
                                    inputMode="numeric"
                                    defaultValue={settings.min_deposit_percent}
                                    required
                                />
                            </Field>

                            <div>
                                <Button type="submit" variant="primary" disabled={processing}>
                                    {processing ? 'Guardando…' : 'Guardar'}
                                </Button>
                            </div>
                        </div>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}
