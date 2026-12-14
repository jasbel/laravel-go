import { useState } from 'react';
import { Form, Link, usePage } from '@inertiajs/react';
import { Check, Copy, MessageCircle } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, Input, PageHeader, Textarea, Thumb, useConfirm } from '@/components/ui';
import { agreementStatus, dateTime, money, orderCode, useAsset, whatsapp } from '@/lib/format';
import type { PriceAgreement } from '@/types';

type Props = {
    agreement: PriceAgreement;
    defaultHours: number;
};

export default function Show({ agreement, defaultHours }: Props) {
    const asset = useAsset();
    const { storefront } = usePage().props;
    const [copied, setCopied] = useState<'link' | 'code' | null>(null);
    const [counterPrice, setCounterPrice] = useState(
        agreement.proposed_total ?? agreement.agreed_total ?? agreement.original_total,
    );
    const confirmCancel = useConfirm('¿Cancelar este acuerdo? El enlace dejará de funcionar.');

    const items = agreement.items ?? [];
    const activeTotal = agreement.agreed_total ?? agreement.proposed_total ?? agreement.original_total;
    const cost = agreement.cost_total ? Number(agreement.cost_total) : null;
    const profit = cost !== null ? Number(activeTotal) - cost : null;
    const counterProfit = cost !== null && Number(counterPrice) > 0 ? Number(counterPrice) - cost : null;

    const isRedeemable =
        (agreement.status === 'approved' || agreement.status === 'countered') && Boolean(agreement.token);
    const shareUrl = isRedeemable && agreement.token ? `${storefront}/perfumes/acuerdo/${agreement.token}` : null;

    const waMessage = shareUrl
        ? `Hola${agreement.customer_name ? ` ${agreement.customer_name}` : ''}, aquí tienes tu precio acordado de ${money(activeTotal)} (código ${agreement.code}). Puedes confirmar tu entrega personal en Cochabamba aquí: ${shareUrl}`
        : `Hola${agreement.customer_name ? ` ${agreement.customer_name}` : ''}, sobre tu solicitud ${agreement.code} por ${money(activeTotal)}.`;
    const waHref = whatsapp(agreement.customer_phone, waMessage);

    async function copy(kind: 'link' | 'code', value: string) {
        try {
            await navigator.clipboard.writeText(value);
            setCopied(kind);
            window.setTimeout(() => setCopied(null), 2000);
        } catch {
            // Clipboard optional on restricted contexts.
        }
    }

    return (
        <AppLayout title={`Acuerdo ${agreement.code}`}>
            <PageHeader
                title={agreement.code}
                description={`Creado el ${dateTime(agreement.created_at)}`}
                actions={
                    <>
                        <Button href="/perfumes/agreements">Volver a acuerdos</Button>
                        {(agreement.status === 'pending' ||
                            agreement.status === 'approved' ||
                            agreement.status === 'countered') && (
                            <Form
                                action={`/perfumes/agreements/${agreement.id}`}
                                method="delete"
                                onBefore={confirmCancel}
                            >
                                {({ processing }) => (
                                    <Button type="submit" variant="danger" disabled={processing}>
                                        Cancelar acuerdo
                                    </Button>
                                )}
                            </Form>
                        )}
                    </>
                }
            />

            <div className="mb-6 flex flex-wrap items-center gap-3">
                <Badge tone={agreementStatus[agreement.status].tone}>{agreementStatus[agreement.status].label}</Badge>
                {agreement.auto_approved && <Badge tone="moss">Auto-aprobado por piso</Badge>}
                {agreement.expires_at && (
                    <span className="text-sm text-ink-soft">Vence: {dateTime(agreement.expires_at)}</span>
                )}
                {agreement.redeemed_order && (
                    <Link
                        href={`/perfumes/orders/${agreement.redeemed_order.id}`}
                        className="text-sm font-semibold text-thread-dark underline underline-offset-4"
                    >
                        Canjeado en {orderCode(agreement.redeemed_order.id)}
                    </Link>
                )}
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                <div className="space-y-6">
                    <Card title="Perfumes incluidos">
                        <ul className="divide-y divide-ink/10">
                            {items.map((item) => (
                                <li key={item.id} className="flex items-center gap-3 py-3 first:pt-0 last:pb-0">
                                    <Thumb
                                        src={asset(item.product?.images?.[0]?.path)}
                                        alt={item.product_name}
                                        className="size-14 shrink-0"
                                    />
                                    <div className="min-w-0 flex-1">
                                        <p className="font-semibold text-ink">{item.product_name}</p>
                                        <p className="text-xs text-ink-soft">
                                            {item.presentation} · {item.quantity} u. · Normal{' '}
                                            <span className="line-through">{money(item.regular_unit_price)}</span> →{' '}
                                            <strong className="text-ink">{money(item.agreed_unit_price)}</strong> c/u
                                        </p>
                                    </div>
                                    <p className="shrink-0 font-semibold tabular-nums">
                                        {money(Number(item.agreed_unit_price) * item.quantity)}
                                    </p>
                                </li>
                            ))}
                        </ul>

                        <dl className="mt-4 space-y-2 border-t border-ink/15 pt-4 text-sm">
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Precio normal ofrecido</dt>
                                <dd className="tabular-nums line-through">{money(agreement.original_total)}</dd>
                            </div>
                            {agreement.proposed_total && (
                                <div className="flex justify-between gap-4">
                                    <dt className="text-ink-soft">Propuesta del cliente</dt>
                                    <dd className="font-semibold tabular-nums">{money(agreement.proposed_total)}</dd>
                                </div>
                            )}
                            {agreement.agreed_total && (
                                <div className="flex justify-between gap-4">
                                    <dt className="font-semibold text-ink">Precio final acordado</dt>
                                    <dd className="font-display text-2xl font-bold tabular-nums">
                                        {money(agreement.agreed_total)}
                                    </dd>
                                </div>
                            )}
                            {cost !== null && (
                                <div className="flex justify-between gap-4 border-t border-ink/10 pt-2">
                                    <dt className="text-ink-soft">Tu costo / Ganancia</dt>
                                    <dd className="font-semibold tabular-nums">
                                        {money(cost)} ·{' '}
                                        <span
                                            className={
                                                profit !== null && profit >= 0 ? 'text-moss' : 'text-thread-dark'
                                            }
                                        >
                                            {profit !== null ? money(profit) : '—'}
                                        </span>
                                    </dd>
                                </div>
                            )}
                        </dl>
                    </Card>

                    {agreement.status === 'pending' && (
                        <Card title="Responder propuesta">
                            <Form
                                action={`/perfumes/agreements/${agreement.id}/approve`}
                                method="post"
                                className="space-y-4"
                            >
                                {({ errors, processing }) => (
                                    <>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field
                                                label="Aceptar o contraofertar total (Bs)"
                                                error={errors.agreed_total}
                                                hint="Deja el monto del cliente para aceptar tal cual, o cámbialo para contraofertar."
                                            >
                                                <Input
                                                    name="agreed_total"
                                                    type="text"
                                                    inputMode="decimal"
                                                    value={counterPrice}
                                                    onChange={(e) => setCounterPrice(e.target.value)}
                                                    required
                                                />
                                            </Field>
                                            <Field label="Vigencia (horas)" error={errors.expires_hours}>
                                                <Input
                                                    name="expires_hours"
                                                    type="number"
                                                    min="1"
                                                    max="720"
                                                    defaultValue={String(defaultHours)}
                                                    required
                                                />
                                            </Field>
                                        </div>

                                        {counterProfit !== null && (
                                            <p
                                                className={`border px-3 py-2 text-sm font-semibold ${
                                                    counterProfit < 0
                                                        ? 'border-thread bg-thread/10 text-thread-dark'
                                                        : 'border-moss/40 bg-moss/10 text-moss'
                                                }`}
                                            >
                                                {counterProfit < 0
                                                    ? `Alerta: con Bs ${counterPrice} quedas por debajo del costo (${money(counterProfit)}).`
                                                    : `Con Bs ${counterPrice} tu ganancia será de ${money(counterProfit)}.`}
                                            </p>
                                        )}

                                        <Field label="Mensaje para el cliente (opcional)" error={errors.seller_note}>
                                            <Textarea
                                                name="seller_note"
                                                rows={2}
                                                placeholder="Ej: Te lo puedo dejar en ese precio entregando en El Prado."
                                            />
                                        </Field>

                                        <Button type="submit" variant="primary" disabled={processing}>
                                            {processing
                                                ? 'Guardando…'
                                                : agreement.proposed_total &&
                                                    Number(counterPrice) !== Number(agreement.proposed_total)
                                                  ? `Enviar contraoferta (${money(counterPrice)})`
                                                  : `Aceptar propuesta (${money(counterPrice)})`}
                                        </Button>
                                    </>
                                )}
                            </Form>

                            <Form
                                action={`/perfumes/agreements/${agreement.id}/reject`}
                                method="post"
                                className="mt-6 border-t border-ink/15 pt-5"
                            >
                                {({ errors, processing }) => (
                                    <div className="space-y-3">
                                        <Field label="O rechazar la propuesta (motivo opcional)" error={errors.reason}>
                                            <Input
                                                name="reason"
                                                placeholder="Ej: Ese precio no cubre el costo de campaña."
                                            />
                                        </Field>
                                        <Button type="submit" variant="danger" size="sm" disabled={processing}>
                                            Rechazar propuesta
                                        </Button>
                                    </div>
                                )}
                            </Form>
                        </Card>
                    )}
                </div>

                <div className="space-y-6">
                    {shareUrl && (
                        <Card title="Compartir con el cliente">
                            <p className="text-sm text-ink-soft">
                                Envíale este enlace o el código <strong className="text-ink">{agreement.code}</strong>{' '}
                                por WhatsApp. Al abrirlo podrá confirmar su pedido en Cochabamba al precio acordado.
                            </p>
                            <div className="mt-3 border border-ink/15 bg-linen/60 p-3 font-mono text-xs break-all text-ink">
                                {shareUrl}
                            </div>
                            <div className="mt-4 flex flex-col gap-2">
                                {waHref && (
                                    <Button href={waHref} variant="primary" className="w-full">
                                        <MessageCircle className="size-4" aria-hidden />
                                        Enviar por WhatsApp
                                    </Button>
                                )}
                                <Button onClick={() => void copy('link', shareUrl)} className="w-full">
                                    {copied === 'link' ? (
                                        <Check className="size-4 text-moss" />
                                    ) : (
                                        <Copy className="size-4" />
                                    )}
                                    {copied === 'link' ? 'Enlace copiado' : 'Copiar enlace'}
                                </Button>
                                <Button
                                    onClick={() => void copy('code', agreement.code)}
                                    variant="ghost"
                                    className="w-full"
                                >
                                    {copied === 'code' ? (
                                        <Check className="size-4 text-moss" />
                                    ) : (
                                        <Copy className="size-4" />
                                    )}
                                    {copied === 'code' ? 'Código copiado' : `Copiar código ${agreement.code}`}
                                </Button>
                            </div>
                        </Card>
                    )}

                    <Card title="Cliente y notas">
                        <dl className="space-y-2 text-sm">
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">Nombre</dt>
                                <dd className="font-semibold">{agreement.customer_name || '—'}</dd>
                            </div>
                            <div className="flex justify-between gap-4">
                                <dt className="text-ink-soft">WhatsApp</dt>
                                <dd className="font-semibold">{agreement.customer_phone || '—'}</dd>
                            </div>
                        </dl>
                        {agreement.customer_note && (
                            <p className="mt-3 border-l-2 border-thread bg-linen/70 px-3 py-2 text-sm">
                                <span className="block text-xs font-semibold text-ink-soft uppercase">
                                    Nota del cliente
                                </span>
                                {agreement.customer_note}
                            </p>
                        )}
                        {agreement.seller_note && (
                            <p className="mt-3 border-l-2 border-denim bg-denim/8 px-3 py-2 text-sm">
                                <span className="block text-xs font-semibold text-ink-soft uppercase">Tu nota</span>
                                {agreement.seller_note}
                            </p>
                        )}
                        {!shareUrl && waHref && (
                            <Button href={waHref} variant="secondary" className="mt-4 w-full">
                                <MessageCircle className="size-4" aria-hidden />
                                Escribirle por WhatsApp
                            </Button>
                        )}
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}
