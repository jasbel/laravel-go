import { Form } from '@inertiajs/react';
import { MessageCircle } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, Input, PageHeader, Select, Stat, useConfirm } from '@/components/ui';
import { money, whatsapp } from '@/lib/format';
import { rentalPaymentLabels, rentalStatus } from '@/lib/rentals';
import { methodLabels, salonDay } from '@/lib/salon';
import type { SalonMethod, SalonRental } from '@/types';

type Props = {
    rental: SalonRental;
    suggestedDeposit: string;
    methods: SalonMethod[];
    refundMethods: SalonMethod[];
};

export default function Show({ rental, suggestedDeposit, methods, refundMethods }: Props) {
    const confirmCancel = useConfirm('¿Cancelar el alquiler? Las piezas quedan libres.');
    const base = `/salon/rentals/${rental.id}`;
    const payments = rental.payments ?? [];
    const refundable = Math.max(Number(rental.paid_amount) - Number(rental.refunded_amount), 0);
    const chat = whatsapp(
        rental.client_phone,
        rental.late
            ? `Hola ${rental.client_name}, te recordamos devolver lo alquilado (${rental.code}).`
            : `Hola ${rental.client_name}, sobre tu alquiler ${rental.code}.`,
    );

    return (
        <AppLayout title={rental.code}>
            <PageHeader
                title={rental.client_name}
                description={`${rental.code} · ${salonDay(rental.pickup_date)} → ${salonDay(rental.due_date)}`}
                actions={
                    <>
                        {chat && (
                            <Button href={chat}>
                                <MessageCircle className="size-4" aria-hidden />
                                WhatsApp
                            </Button>
                        )}
                        <Button href="/salon/rentals">Volver</Button>
                    </>
                }
            />

            <p className="mb-4 flex flex-wrap gap-2">
                <Badge tone={rentalStatus[rental.status].tone}>{rentalStatus[rental.status].label}</Badge>
                {rental.late && <Badge tone="thread">Atrasado</Badge>}
            </p>

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Alquiler" value={money(rental.total)} />
                <Stat label="Pagado" value={money(rental.paid_amount)} />
                <Stat label="Falta" value={money(rental.balance)} />
                <Stat label="Garantía" value={money(rental.deposit_received)} />
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-3">
                <div className="space-y-6 lg:col-span-2">
                    <Card title="Qué lleva">
                        <ul className="divide-y divide-ink/10 text-sm">
                            {(rental.lines ?? []).map((line) => (
                                <li key={line.id} className="flex justify-between gap-3 py-2">
                                    <span>
                                        {line.quantity > 1 && `${line.quantity} × `}
                                        {line.item_name}
                                    </span>
                                    <span className="tabular-nums">{money(line.price)}</span>
                                </li>
                            ))}
                        </ul>
                        {rental.notes && (
                            <p className="mt-3 text-sm whitespace-pre-line text-ink-soft">{rental.notes}</p>
                        )}
                    </Card>

                    {rental.status === 'reserved' && (
                        <DeliveryForm rental={rental} suggestedDeposit={suggestedDeposit} methods={methods} />
                    )}
                    {rental.status === 'delivered' && <ReturnForm rental={rental} methods={refundMethods} />}
                    {rental.status === 'returned' && (
                        <Card title="Devuelto">
                            <p className="text-sm">
                                {rental.returned_date && salonDay(rental.returned_date)} · se le devolvió{' '}
                                {money(rental.deposit_returned)} de garantía
                                {Number(rental.retained_amount) > 0 &&
                                    ` y se retuvo ${money(rental.retained_amount)}: ${rental.retained_reason}`}
                                .
                            </p>
                        </Card>
                    )}
                </div>

                <div className="space-y-6">
                    {Number(rental.balance) > 0 && (
                        <MoneyForm
                            title={rental.status === 'reserved' ? 'Pago a cuenta' : 'Anotar un pago'}
                            action={`${base}/payments`}
                            methods={methods}
                            amount={rental.balance}
                            button="Registrar pago"
                        />
                    )}
                    {rental.status === 'cancelled' && refundable > 0 && (
                        <MoneyForm
                            title="Devolver dinero"
                            action={`${base}/refunds`}
                            methods={refundMethods}
                            amount={refundable.toFixed(2)}
                            button="Registrar devolución"
                            reason
                        />
                    )}

                    <Card title="Movimientos">
                        {payments.length === 0 ? (
                            <p className="text-sm text-ink-soft">Todavía no hay dinero anotado.</p>
                        ) : (
                            <ul className="divide-y divide-ink/10 text-sm">
                                {payments.map((payment) => (
                                    <li key={payment.id} className="py-2">
                                        <p className="font-semibold">
                                            {rentalPaymentLabels[payment.kind]} · {money(payment.amount)}
                                        </p>
                                        <p className="text-ink-soft">
                                            {payment.paid_date} · {methodLabels[payment.method]}
                                            {payment.created_by ? ` · ${payment.created_by.name}` : ''}
                                            {payment.note ? ` · ${payment.note}` : ''}
                                        </p>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>

                    {rental.status === 'reserved' && (
                        <Form action={`${base}/cancellation`} method="post" onBefore={confirmCancel}>
                            {({ processing }) => (
                                <Button type="submit" variant="ghost" disabled={processing}>
                                    Cancelar el alquiler
                                </Button>
                            )}
                        </Form>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}

function MethodSelect({ name, methods, label }: { name: string; methods: SalonMethod[]; label: string }) {
    return (
        <Select name={name} aria-label={label} defaultValue={methods[0]}>
            {methods.map((method) => (
                <option key={method} value={method}>
                    {methodLabels[method]}
                </option>
            ))}
        </Select>
    );
}

function DeliveryForm({
    rental,
    suggestedDeposit,
    methods,
}: {
    rental: SalonRental;
    suggestedDeposit: string;
    methods: SalonMethod[];
}) {
    return (
        <Card title="Entregar">
            <Form
                key={rental.balance}
                action={`/salon/rentals/${rental.id}/delivery`}
                method="post"
                options={{ preserveScroll: true }}
            >
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        {Number(rental.balance) > 0 && (
                            <div className="grid grid-cols-2 gap-3">
                                <Field label="Cobra ahora (Bs)" error={errors.amount}>
                                    <Input
                                        name="amount"
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        defaultValue={rental.balance}
                                    />
                                </Field>
                                <Field label="Cómo" error={errors.method}>
                                    <MethodSelect name="method" methods={methods} label="Cómo pagó" />
                                </Field>
                            </div>
                        )}
                        <div className="grid grid-cols-2 gap-3">
                            <Field label="Garantía (Bs)" error={errors.deposit_amount}>
                                <Input
                                    name="deposit_amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={suggestedDeposit}
                                />
                            </Field>
                            <Field label="Cómo la deja" error={errors.deposit_method}>
                                <MethodSelect name="deposit_method" methods={methods} label="Cómo deja la garantía" />
                            </Field>
                        </div>
                        {errors.delivery && <p className="text-xs font-semibold text-thread-dark">{errors.delivery}</p>}
                        <Button type="submit" variant="primary" disabled={processing}>
                            Entregar
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function ReturnForm({ rental, methods }: { rental: SalonRental; methods: SalonMethod[] }) {
    const [retained, setRetained] = useState('0');
    const held = Number(rental.deposit_received);
    const back = Math.max(held - (Number(retained) || 0), 0);

    return (
        <Card title="Recibir de vuelta">
            <Form action={`/salon/rentals/${rental.id}/return`} method="post" options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        {held > 0 && (
                            <>
                                <Field label="Retener por daño o atraso (Bs)" error={errors.retained}>
                                    <Input
                                        name="retained"
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        max={held}
                                        step="0.01"
                                        value={retained}
                                        onChange={(event) => setRetained(event.target.value)}
                                    />
                                </Field>
                                {Number(retained) > 0 && (
                                    <Field label="Motivo" error={errors.reason}>
                                        <Input name="reason" maxLength={255} required />
                                    </Field>
                                )}
                                {back > 0 && (
                                    <Field label={`Devolver ${money(back)} en`} error={errors.method}>
                                        <MethodSelect name="method" methods={methods} label="Cómo se le devuelve" />
                                    </Field>
                                )}
                            </>
                        )}
                        <Button type="submit" variant="primary" disabled={processing}>
                            Marcar devuelto
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function MoneyForm({
    title,
    action,
    methods,
    amount,
    button,
    reason = false,
}: {
    title: string;
    action: string;
    methods: SalonMethod[];
    amount: string;
    button: string;
    reason?: boolean;
}) {
    return (
        <Card title={title}>
            <Form key={amount} action={action} method="post" options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="space-y-3">
                        <Field label="Monto (Bs)" error={errors.amount}>
                            <Input
                                name="amount"
                                type="number"
                                inputMode="decimal"
                                min="0.01"
                                step="0.01"
                                defaultValue={amount}
                                required
                            />
                        </Field>
                        <Field label="Cómo" error={errors.method}>
                            <MethodSelect name="method" methods={methods} label="Cómo" />
                        </Field>
                        <Field label={reason ? 'Motivo' : 'Nota (opcional)'} error={errors.note}>
                            <Input name="note" maxLength={255} required={reason} />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing}>
                            {button}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
