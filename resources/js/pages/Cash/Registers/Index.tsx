import { useState } from 'react';
import { Form, router } from '@inertiajs/react';
import { Plus, Power, Trash2, Wallet } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, Input, PageHeader, useConfirm } from '@/components/ui';
import type { CashRegister } from '@/types';

type Props = { registers: CashRegister[] };

const sectionLabels: Record<string, string> = {
    apparel: 'Sección de la tienda',
    toys: 'Sección de la tienda',
    bazar: 'Sección de la tienda',
    perfumes: 'Perfumería',
    salon: 'Salón de belleza',
};

export default function Index({ registers }: Props) {
    const sections = registers.filter((register) => register.section !== null);
    const custom = registers.filter((register) => register.section === null);

    return (
        <AppLayout title="Módulos de caja">
            <PageHeader
                title="Módulos de caja"
                description="Prende o apaga la caja de cada negocio. Una caja apagada desaparece del panel, pero lo que se anotó en ella se guarda."
                actions={
                    <Button href="/cash">
                        <Wallet className="size-4" aria-hidden />
                        Ver cajas
                    </Button>
                }
            />

            <div className="grid items-start gap-6 lg:grid-cols-[1.4fr_1fr]">
                <div className="space-y-6">
                    <Card title="Secciones">
                        <p className="mb-3 text-sm text-ink-soft">
                            Las cajas de la tienda cuentan solas los abonos verificados de sus pedidos. Cuando un pedido
                            mezcla ropa, juguetes y Bazar, cada abono se reparte según lo que vendió cada sección.
                        </p>
                        <ul className="divide-y divide-ink/10">
                            {sections.map((register) => (
                                <RegisterRow key={register.id} register={register} />
                            ))}
                        </ul>
                    </Card>

                    <Card title="Otros negocios">
                        {custom.length === 0 ? (
                            <p className="text-sm text-ink-soft">
                                Todavía no creaste ninguno. Un negocio nuevo solo lleva caja: ingresos y egresos que se
                                anotan a mano, con su arqueo del día.
                            </p>
                        ) : (
                            <ul className="divide-y divide-ink/10">
                                {custom.map((register) => (
                                    <RegisterRow key={register.id} register={register} />
                                ))}
                            </ul>
                        )}
                    </Card>
                </div>

                <Card title="Agregar un negocio">
                    <Form action="/cashregisters" method="post" resetOnSuccess>
                        {({ errors, processing }) => (
                            <div className="space-y-4">
                                <Field label="Nombre" error={errors.name}>
                                    <Input name="name" required maxLength={60} placeholder="Kiosko de la feria" />
                                </Field>
                                <Button type="submit" variant="primary" disabled={processing}>
                                    <Plus className="size-4" aria-hidden />
                                    {processing ? 'Creando…' : 'Crear con caja prendida'}
                                </Button>
                            </div>
                        )}
                    </Form>
                </Card>
            </div>
        </AppLayout>
    );
}

function RegisterRow({ register }: { register: CashRegister }) {
    const [name, setName] = useState(register.name);
    const [error, setError] = useState<string | null>(null);
    const confirmDelete = useConfirm(`¿Eliminar la caja de «${register.name}»?`);
    const custom = register.section === null;

    function save(enabled: boolean) {
        router.patch(
            `/cashregisters/${register.id}`,
            { name, enabled },
            {
                preserveScroll: true,
                onError: (errors) => setError(errors.name ?? null),
                onSuccess: () => setError(null),
            },
        );
    }

    return (
        <li className="flex flex-wrap items-center justify-between gap-3 py-3">
            <div className="min-w-0 flex-1">
                {custom ? (
                    <Input
                        value={name}
                        maxLength={60}
                        aria-label="Nombre del negocio"
                        onChange={(event) => setName(event.target.value)}
                        onBlur={() => name.trim() !== register.name && name.trim() !== '' && save(register.enabled)}
                    />
                ) : (
                    <p className="font-semibold">{register.name}</p>
                )}
                <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                    <Badge tone={register.enabled ? 'moss' : 'ink'}>{register.enabled ? 'Prendida' : 'Apagada'}</Badge>
                    <span className="text-xs text-ink-soft">
                        {custom ? 'Negocio con caja propia' : (sectionLabels[register.section ?? ''] ?? '')}
                    </span>
                </div>
                {error && <p className="mt-1 text-xs font-semibold text-thread-dark">{error}</p>}
            </div>
            <div className="flex shrink-0 items-center gap-2">
                <Button
                    size="sm"
                    variant={register.enabled ? 'secondary' : 'primary'}
                    onClick={() => save(!register.enabled)}
                >
                    <Power className="size-4" aria-hidden />
                    {register.enabled ? 'Apagar' : 'Prender'}
                </Button>
                {custom && (
                    <Form
                        action={`/cashregisters/${register.id}`}
                        method="delete"
                        onBefore={confirmDelete}
                        options={{ preserveScroll: true }}
                        onError={(errors) => setError(errors.name ?? null)}
                    >
                        {({ processing }) => (
                            <Button type="submit" size="sm" variant="ghost" disabled={processing} aria-label="Eliminar">
                                <Trash2 className="size-4" aria-hidden />
                            </Button>
                        )}
                    </Form>
                )}
            </div>
        </li>
    );
}
