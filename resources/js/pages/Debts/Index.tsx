import { Form, Link, usePage } from '@inertiajs/react';
import { HandCoins, MessageCircle } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    List,
    PageHeader,
    Select,
    Stat,
    Textarea,
    type Column,
} from '@/components/ui';
import { dateTime, money, whatsapp } from '@/lib/format';
import type { Debt } from '@/types';

type Props = { debts: Debt[]; balance: string; cities: string[] };

export default function Index({ debts, balance, cities }: Props) {
    // El enlace de una deuda recién cargada: el token se entrega una sola vez,
    // así que se muestra ahora para mandárselo al cliente por WhatsApp.
    const link = usePage().flash.link;

    return (
        <AppLayout title="Deudas">
            <PageHeader
                title="Deudas"
                description="Lo que cada cliente debe, sumando todos sus pedidos con saldo. Los clientes pagan por partes: el saldo queda vivo aunque el pedido ya se haya entregado."
            />

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Por cobrar" value={money(balance)} />
                <Stat label="Clientes" value={debts.length} />
            </div>

            {link && (
                <Card title="Enlace de la deuda cargada" className="mb-6">
                    <p className="text-sm text-ink-soft">
                        Mándale este enlace al cliente: con él abre su deuda y la abona desde la vitrina. Es la única
                        vez que se muestra.
                    </p>
                    <p className="mt-2 border border-ink/15 bg-linen px-3 py-2 font-mono text-xs break-all">{link}</p>
                </Card>
            )}

            {debts.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState
                        title="Nadie te debe nada"
                        hint="Cuando un pedido quede con saldo, el cliente aparece acá."
                    />
                </div>
            ) : (
                <Card title="Quién te debe" className="mb-6">
                    <div className="-mx-4 -mt-4 md:m-0">
                        <List items={debts} columns={columns()} itemKey={(debt) => debt.phone} />
                    </div>
                </Card>
            )}

            <DebtForm cities={cities} />
        </AppLayout>
    );
}

function columns(): Column<Debt>[] {
    return [
        {
            label: 'Cliente',
            slot: 'title',
            cell: (debt) => (
                <>
                    {debt.name}
                    <span className="block text-xs font-normal text-ink-soft">
                        {debt.phone}
                        {debt.city ? ` · ${debt.city}` : ''}
                        {debt.user_id === null ? ' · sin cuenta' : ''}
                    </span>
                </>
            ),
        },
        {
            label: 'Pedidos',
            slot: 'meta',
            className: 'tabular-nums',
            cell: (debt) => (
                <Link
                    href={`/orders?balance=with&phone=${encodeURIComponent(debt.phone)}`}
                    className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                >
                    {debt.orders} con saldo
                </Link>
            ),
        },
        {
            label: 'Abonado',
            slot: 'meta',
            className: 'tabular-nums',
            cell: (debt) => (
                <>
                    <span className="md:hidden">Abonado: </span>
                    {money(debt.paid)}
                </>
            ),
        },
        {
            label: 'Último abono',
            slot: 'meta',
            cell: (debt) =>
                debt.last_payment_at ? (
                    <>
                        <span className="md:hidden">Último abono: </span>
                        {dateTime(debt.last_payment_at)}
                    </>
                ) : (
                    'Nunca abonó'
                ),
        },
        {
            label: 'Saldo',
            slot: 'amount',
            className: 'tabular-nums font-semibold',
            cell: (debt) => money(debt.balance),
        },
        {
            label: 'Cobrar',
            slot: 'actions',
            cell: (debt) => {
                const chat = whatsapp(
                    debt.phone,
                    `Hola ${debt.name}, te escribo de Hilo. Tienes un saldo de Bs ${debt.balance} de ${debt.orders === 1 ? 'tu pedido' : `tus ${debt.orders} pedidos`}. ¿Cuándo lo abonas?`,
                );

                return chat ? (
                    <Button href={chat} size="sm" variant="secondary">
                        <MessageCircle className="size-4" aria-hidden />
                        Cobrar
                    </Button>
                ) : (
                    <span className="text-xs text-ink-soft">Sin WhatsApp</span>
                );
            },
        },
    ];
}

/** Las deudas que el cliente ya traía de antes del sistema: sin prendas, solo
    el monto que queda por cobrar. */
function DebtForm({ cities }: { cities: string[] }) {
    return (
        <Card title="Cargar una deuda anterior">
            <p className="mb-4 text-sm text-ink-soft">
                Para lo que un cliente ya te debía antes de usar el sistema. Queda como una deuda entregada: no toca el
                stock y se abona como cualquier pedido.
            </p>

            <Form action="/debts" method="post" resetOnSuccess>
                {({ errors, processing }) => (
                    <div className="grid gap-4">
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Nombre del cliente" error={errors.name}>
                                <Input name="name" maxLength={255} required placeholder="Ej: Rosa Quispe" />
                            </Field>

                            <Field label="WhatsApp" error={errors.phone} hint="Ocho dígitos. Es con lo que se cobra.">
                                <Input name="phone" inputMode="numeric" required placeholder="70712345" />
                            </Field>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Ciudad" error={errors.city}>
                                <Select name="city" defaultValue="">
                                    <option value="">Sin ciudad</option>
                                    {cities.map((city) => (
                                        <option key={city} value={city}>
                                            {city}
                                        </option>
                                    ))}
                                </Select>
                            </Field>

                            <Field label="Cuánto te debe" error={errors.amount}>
                                <Input
                                    type="number"
                                    name="amount"
                                    min="1"
                                    step="0.01"
                                    inputMode="decimal"
                                    required
                                    placeholder="500.00"
                                />
                            </Field>
                        </div>

                        <Field label="De qué era" error={errors.note} hint="Opcional. Lo que te ayude a reconocerla.">
                            <Textarea
                                name="note"
                                rows={2}
                                maxLength={200}
                                placeholder="Ej: Dos docenas de camisas de octubre"
                            />
                        </Field>

                        <div>
                            <Button type="submit" variant="primary" disabled={processing}>
                                <HandCoins className="size-4" aria-hidden />
                                {processing ? 'Cargando…' : 'Cargar la deuda'}
                            </Button>
                        </div>
                    </div>
                )}
            </Form>
        </Card>
    );
}
