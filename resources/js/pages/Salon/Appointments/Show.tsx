import { Form } from '@inertiajs/react';
import { Check, MessageCircle, Pencil, Plus, Trash2, X } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, Input, PageHeader, Select, Stat, Textarea } from '@/components/ui';
import { money, dateTime, whatsapp } from '@/lib/format';
import {
    clock,
    duration,
    methodLabels,
    outingTeam,
    productLabel,
    quantity,
    salonDay,
    sourceLabels,
    statusLabels,
    statusTones,
    stockLabel,
    useSeesCommissions,
} from '@/lib/salon';
import { CorrectionHistory } from '@/components/SalonCorrections';
import ProductSales, { salesTotal, type ProductSale } from '@/components/ProductSales';
import ProductUses, { type ProductUse } from '@/components/ProductUses';
import SalonLines, {
    commissionsOf,
    linePrice,
    linesFromItems,
    newLine,
    recipeUses,
    syncUses,
    type ServiceLine,
} from '@/components/SalonLines';
import PackageSession from '@/components/PackageSession';
import type {
    AuditLog,
    SalonAppointment,
    SalonPackageBooking,
    SalonProduct,
    SalonRefund,
    SalonService,
    SalonServiceProduct,
    SalonSettings,
    SalonStockMovement,
    SalonStylist,
} from '@/types';

type Props = {
    appointment: SalonAppointment;
    stylists: SalonStylist[];
    services: SalonService[];
    settings: SalonSettings;
    discountReasons: string[];
    methods: string[];
    today: string;
    corrections: AuditLog[];
    /** Por qué esta persona no puede corregir la atención; vacío si puede. */
    correctionBlock: string;
    products: SalonProduct[];
    /** El producto que se gastó en la atención, ya descontado del stock. */
    used: SalonStockMovement[];
    serviceUses: SalonServiceProduct[];
    refunds: SalonRefund[];
    refundMethods: string[];
    /** La reserva, cuando la cita es una sesión de paquete. */
    packageBooking: SalonPackageBooking | null;
};

const COLLECTABLE = ['pending_deposit', 'pending', 'confirmed', 'in_progress'];

export default function Show({
    appointment,
    stylists,
    services,
    settings,
    discountReasons,
    methods,
    today,
    corrections,
    correctionBlock,
    products,
    used,
    serviceUses,
    refunds,
    refundMethods,
    packageBooking,
}: Props) {
    const [correcting, setCorrecting] = useState(false);
    const spent = used.filter((movement) => movement.kind === 'use');
    const sold = used.filter((movement) => movement.kind === 'sale');
    const payments = appointment.payments ?? [];
    const deposit = payments.find((payment) => payment.is_deposit && payment.status === 'review');
    const chat = whatsapp(
        appointment.client_phone,
        `Hola ${appointment.client_name}, te escribimos de ${settings.name} por tu cita ${appointment.code}.`,
    );
    const collectable = COLLECTABLE.includes(appointment.status);
    // Antes del día de la cita solo se recibe plata a cuenta: la atención se cobra
    // el día que se hace, que es cuando entra a las ventas.
    const upcoming = collectable && appointment.appointment_date > today;
    const balance = Math.max(Number(appointment.total) - Number(appointment.paid_amount), 0);

    return (
        <AppLayout title={`Cita ${appointment.code}`}>
            <PageHeader
                title={appointment.client_name}
                description={`${appointment.code} · ${salonDay(appointment.appointment_date)} · ${clock(
                    appointment.start_min,
                )}–${clock(appointment.end_min)}`}
                actions={
                    <>
                        {chat && (
                            <Button href={chat}>
                                <MessageCircle className="size-4" aria-hidden />
                                WhatsApp
                            </Button>
                        )}
                        <Button href={`/salon/agenda?date=${appointment.appointment_date}`}>Volver a la agenda</Button>
                    </>
                }
            />

            {!packageBooking && (
                <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                    <Stat label="Total" value={money(appointment.total)} />
                    <Stat label="Cobrado" value={money(appointment.paid_amount)} />
                    <Stat label="Saldo" value={money(balance)} />
                    <Stat label="Seña pedida" value={money(appointment.deposit_required)} />
                </div>
            )}

            <div className="grid items-start gap-6 lg:grid-cols-3">
                <div className="space-y-6 lg:col-span-2">
                    {appointment.outing && (
                        <Card title="A domicilio">
                            <p className="text-sm font-semibold">{appointment.outing.address}</p>
                            <p className="text-sm text-ink-soft">
                                Van {outingTeam(appointment.outing)} · fuera {clock(appointment.outing.from_min)}–
                                {clock(appointment.outing.to_min)}
                            </p>
                        </Card>
                    )}

                    {packageBooking && (
                        <PackageSession
                            appointment={appointment}
                            booking={packageBooking}
                            stylists={stylists}
                            products={products}
                            used={used}
                            serviceUses={serviceUses}
                            today={today}
                        />
                    )}

                    {packageBooking ? null : (collectable && !upcoming) || correcting ? (
                        <CheckoutCard
                            key={correcting ? 'correction' : 'checkout'}
                            appointment={appointment}
                            stylists={stylists}
                            services={services}
                            settings={settings}
                            discountReasons={discountReasons}
                            methods={methods}
                            correction={correcting}
                            onCancel={() => setCorrecting(false)}
                            products={products}
                            used={used}
                            serviceUses={serviceUses}
                        />
                    ) : (
                        <>
                            <ItemsCard appointment={appointment} />
                            {sold.length > 0 && (
                                <Card title="Productos vendidos">
                                    <ul className="divide-y divide-ink/10 text-sm">
                                        {sold.map((movement) =>
                                            movement.product ? (
                                                <li key={movement.id} className="flex justify-between gap-3 py-2">
                                                    <span className="font-semibold">
                                                        {productLabel(movement.product)}
                                                    </span>
                                                    <span className="tabular-nums">
                                                        {stockLabel({
                                                            ...movement.product,
                                                            stock: String(-Number(movement.quantity)),
                                                        })}{' '}
                                                        · {money(movement.amount)}
                                                    </span>
                                                </li>
                                            ) : null,
                                        )}
                                    </ul>
                                </Card>
                            )}
                            {spent.length > 0 && (
                                <Card title="Producto usado">
                                    <ul className="divide-y divide-ink/10 text-sm">
                                        {spent.map((movement) =>
                                            movement.product ? (
                                                <li key={movement.id} className="flex justify-between gap-3 py-2">
                                                    <span className="font-semibold">
                                                        {productLabel(movement.product)}
                                                        <span className="block text-xs font-normal text-ink-soft">
                                                            {movement.stylist?.name}
                                                            {movement.expected_quantity != null &&
                                                                -Number(movement.quantity) >
                                                                    Number(movement.expected_quantity) &&
                                                                ` · ${quantity(
                                                                    -Number(movement.quantity) -
                                                                        Number(movement.expected_quantity),
                                                                    movement.product.unit,
                                                                )} de más`}
                                                        </span>
                                                    </span>
                                                    <span className="tabular-nums">
                                                        {quantity(-Number(movement.quantity), movement.product.unit)}
                                                        {Number(movement.unit_cost) > 0 &&
                                                            ` · ${money(-Number(movement.quantity) * Number(movement.unit_cost))}`}
                                                    </span>
                                                </li>
                                            ) : null,
                                        )}
                                    </ul>
                                </Card>
                            )}
                        </>
                    )}

                    {!packageBooking && appointment.status === 'completed' && !correcting && (
                        <Card title="¿Se cobró mal?">
                            {correctionBlock ? (
                                <p className="text-sm text-ink-soft">{correctionBlock}</p>
                            ) : (
                                <div className="flex flex-wrap items-center justify-between gap-3">
                                    <p className="text-sm text-ink-soft">
                                        Corrige servicios, precios, descuento o pagos. Queda registrado quién lo hizo y
                                        por qué.
                                    </p>
                                    <Button onClick={() => setCorrecting(true)}>
                                        <Pencil className="size-4" aria-hidden />
                                        Corregir la atención
                                    </Button>
                                </div>
                            )}
                        </Card>
                    )}

                    {corrections.length > 0 && <CorrectionHistory corrections={corrections} />}

                    {collectable && <RescheduleCard appointment={appointment} stylists={stylists} today={today} />}

                    {(appointment.status === 'cancelled' || appointment.status === 'no_show') &&
                        (Number(appointment.paid_amount) > 0 || refunds.length > 0) && (
                            <RefundCard appointment={appointment} refunds={refunds} methods={refundMethods} />
                        )}

                    {!packageBooking && upcoming && (
                        <AdvanceCard appointmentId={appointment.id} balance={balance} methods={methods} />
                    )}

                    {deposit && <DepositReview paymentId={deposit.id} amount={deposit.amount} />}

                    <Card title="Pagos de esta cita" className={packageBooking ? 'hidden' : ''}>
                        {payments.length === 0 ? (
                            <p className="text-sm text-ink-soft">Todavía no entró nada por esta cita.</p>
                        ) : (
                            <ul className="divide-y divide-ink/10">
                                {payments.map((payment) => (
                                    <li key={payment.id} className="flex items-start justify-between gap-3 py-3">
                                        <div className="min-w-0">
                                            <p className="font-semibold">
                                                {money(payment.amount)} ·{' '}
                                                {methodLabels[payment.method] ?? payment.method}
                                            </p>
                                            <p className="mt-0.5 text-sm text-ink-soft">
                                                {payment.is_deposit ? 'Seña' : 'Cobro en caja'} · caja del{' '}
                                                {payment.paid_date}
                                                {payment.paid_at ? ` · ${dateTime(payment.paid_at)}` : ''}
                                                {payment.created_by ? ` · cobró ${payment.created_by.name}` : ''}
                                            </p>
                                            {payment.rejection_reason && (
                                                <p className="mt-0.5 text-xs font-semibold text-thread-dark">
                                                    Rechazado: {payment.rejection_reason}
                                                </p>
                                            )}
                                        </div>
                                        <Badge
                                            tone={
                                                payment.status === 'paid'
                                                    ? 'moss'
                                                    : payment.status === 'review'
                                                      ? 'ochre'
                                                      : 'ink'
                                            }
                                        >
                                            {payment.status === 'paid'
                                                ? 'Verificado'
                                                : payment.status === 'review'
                                                  ? 'Por revisar'
                                                  : 'Rechazado'}
                                        </Badge>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </div>

                <div className="space-y-6">
                    <Card title="La cita">
                        <dl className="space-y-2 text-sm">
                            <Row label="Estado">
                                <Badge tone={statusTones[appointment.status]}>{statusLabels[appointment.status]}</Badge>
                            </Row>
                            <Row label="Especialista">{appointment.stylist?.name ?? '—'}</Row>
                            <Row label="Cómo llegó">{sourceLabels[appointment.source]}</Row>
                            {appointment.campaign && <Row label="Campaña">{appointment.campaign}</Row>}
                            <Row label="WhatsApp">{appointment.client_phone}</Row>
                            {appointment.deposit_expires_at && (
                                <Row label="La seña vence">{dateTime(appointment.deposit_expires_at)}</Row>
                            )}
                        </dl>

                        {appointment.notes && (
                            <p className="mt-4 border-t border-ink/15 pt-3 text-sm text-ink-soft">
                                {appointment.notes}
                            </p>
                        )}
                    </Card>

                    {appointment.client && (
                        <Card title="La clienta">
                            <dl className="space-y-2 text-sm">
                                <Row label="Visitas">{appointment.client.visits_count}</Row>
                                <Row label="No asistió">{appointment.client.no_shows_count} veces</Row>
                                {appointment.client.last_visit_at && (
                                    <Row label="Última visita">{dateTime(appointment.client.last_visit_at)}</Row>
                                )}
                            </dl>

                            {appointment.client.notes && (
                                <p className="mt-4 border-t border-ink/15 pt-3 text-sm whitespace-pre-line text-ink-soft">
                                    {appointment.client.notes}
                                </p>
                            )}
                        </Card>
                    )}
                </div>
            </div>
        </AppLayout>
    );
}

function ItemsCard({ appointment }: { appointment: SalonAppointment }) {
    const items = appointment.items ?? [];

    return (
        <Card title="Servicios de la atención">
            <ul className="divide-y divide-ink/10">
                {items.map((item) => (
                    <li key={item.id} className="flex items-start justify-between gap-3 py-3">
                        <div className="min-w-0">
                            <p className="font-semibold">
                                {item.service_name} {item.is_model && <Badge tone="ochre">Modelo</Badge>}
                                {item.is_assistant && <Badge tone="denim">Asistente</Badge>}
                            </p>
                            <p className="mt-0.5 text-sm text-ink-soft">
                                {item.stylist?.name ?? 'Sin especialista'}
                                {!item.is_assistant && ` · ${duration(item.duration_minutes)}`}
                            </p>
                        </div>
                        <div className="shrink-0 text-right">
                            <p className="font-display text-lg font-bold tabular-nums">{money(item.net_price)}</p>
                            {Number(item.commission_amount) > 0 && (
                                <p className="text-xs text-ink-soft">
                                    Comisión {money(item.commission_amount)}
                                    {item.commission_fixed == null && ` (${Number(item.commission_rate)} %)`}
                                </p>
                            )}
                        </div>
                    </li>
                ))}
            </ul>

            {Number(appointment.discount_amount) > 0 && (
                <p className="mt-4 border-t border-ink/15 pt-3 text-sm text-ink-soft">
                    Descuento de {money(appointment.discount_amount)} —{' '}
                    {appointment.discount_reason ?? 'sin motivo anotado'}
                </p>
            )}
        </Card>
    );
}

function AdvanceCard({
    appointmentId,
    balance,
    methods,
}: {
    appointmentId: number;
    balance: number;
    methods: string[];
}) {
    return (
        <Card title="Pago a cuenta">
            <p className="mb-4 text-sm text-ink-soft">
                La atención se cobra el día de la cita. Si la clienta adelanta plata —la seña, una parte o el total—
                regístrala aquí: entra a la caja de hoy y el día de la cita solo se cobra lo que falte.
            </p>

            {balance <= 0 ? (
                <Badge tone="moss">Ya pagó todo: el día de la cita solo se marca como atendida.</Badge>
            ) : (
                <Form action={`/salon/appointments/${appointmentId}/payments`} method="post" resetOnSuccess>
                    {({ errors, processing }) => (
                        <div className="grid items-end gap-4 sm:grid-cols-[1fr_1fr_auto]">
                            <Field label="Monto (Bs)" error={errors.amount}>
                                <Input
                                    name="amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0.01"
                                    max={balance.toFixed(2)}
                                    step="0.01"
                                    required
                                    defaultValue={balance.toFixed(2)}
                                />
                            </Field>
                            <Field label="Cómo pagó" error={errors.method}>
                                <Select name="method" defaultValue="cash" required>
                                    {methods.map((method) => (
                                        <option key={method} value={method}>
                                            {methodLabels[method as keyof typeof methodLabels] ?? method}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Button type="submit" variant="primary" disabled={processing}>
                                {processing ? 'Guardando…' : 'Registrar pago'}
                            </Button>
                        </div>
                    )}
                </Form>
            )}
        </Card>
    );
}

function Row({ label, children }: { label: string; children: React.ReactNode }) {
    return (
        <div className="flex items-start justify-between gap-3">
            <dt className="text-ink-soft">{label}</dt>
            <dd className="text-right font-semibold">{children}</dd>
        </div>
    );
}

/** Una forma de pago de la clienta: efectivo, QR, transferencia… */
type Tender = {
    /** El pago que ya estaba, cuando se corrige. */
    id?: number;
    method: string;
    amount: string;
    paidDate?: string;
};

function CheckoutCard({
    appointment,
    stylists,
    services,
    settings,
    discountReasons,
    methods,
    correction = false,
    onCancel,
    products,
    used,
    serviceUses,
}: {
    appointment: SalonAppointment;
    stylists: SalonStylist[];
    services: SalonService[];
    settings: SalonSettings;
    discountReasons: string[];
    methods: string[];
    /** Corrige una atención ya cobrada en vez de cobrarla. */
    correction?: boolean;
    onCancel?: () => void;
    products: SalonProduct[];
    used: SalonStockMovement[];
    serviceUses: SalonServiceProduct[];
}) {
    const owner = useSeesCommissions();
    const items = appointment.items ?? [];
    const paidPayments = (appointment.payments ?? []).filter((payment) => payment.status === 'paid');
    const [lines, setLines] = useState<ServiceLine[]>(() => linesFromItems(items, correction));

    // Al corregir se parte de lo que ya quedó anotado; al cobrar, de lo que
    // prevé cada servicio.
    const [uses, setUses] = useState<ProductUse[]>(() =>
        correction
            ? used
                  .filter((movement) => movement.kind === 'use')
                  .map((movement) => ({
                      productId: movement.product_id,
                      quantity: String(-Number(movement.quantity)),
                      stylistId: movement.stylist_id ?? 0,
                  }))
            : lines.flatMap((line) => recipeUses(line, serviceUses)),
    );
    const [sales, setSales] = useState<ProductSale[]>(() =>
        correction
            ? used
                  .filter((movement) => movement.kind === 'sale' && movement.product)
                  .map((movement) => {
                      const size = Number(movement.product?.package_size) || 1;
                      const packages = -Number(movement.quantity) / size;
                      const price = Number(movement.amount) / (packages || 1);

                      return {
                          productId: movement.product_id,
                          packages: String(packages),
                          price: price === Number(movement.product?.package_price) ? '' : String(price),
                          stylistId: movement.stylist_id ?? 0,
                      };
                  })
            : [],
    );

    // La caja elige entre los servicios activos, más los que ya estaban en la
    // cita aunque se hayan desactivado después de reservar.
    const catalog = [...services];
    for (const item of items) {
        if (item.service && !catalog.some((service) => service.id === item.service_id)) {
            catalog.push(item.service);
        }
    }
    const crew = [...stylists];
    for (const stylist of [appointment.stylist, ...items.map((item) => item.stylist)]) {
        if (stylist && !crew.some((member) => member.id === stylist.id)) {
            crew.push(stylist);
        }
    }
    const serviceById = new Map(catalog.map((service) => [service.id, service]));
    const stylistById = new Map(crew.map((stylist) => [stylist.id, stylist]));

    const [tenders, setTenders] = useState<Tender[]>(() =>
        correction
            ? paidPayments.map((payment) => ({
                  id: payment.id,
                  method: payment.method,
                  amount: String(Number(payment.amount)),
                  paidDate: payment.paid_date,
              }))
            : [
                  {
                      method: 'cash',
                      amount: String(Math.max(Number(appointment.total) - Number(appointment.paid_amount), 0)),
                  },
              ],
    );
    const [discount, setDiscount] = useState(
        correction && Number(appointment.discount_amount) > 0 ? String(Number(appointment.discount_amount)) : '',
    );

    const subtotal = lines.reduce((sum, line) => sum + linePrice(line, serviceById.get(line.serviceId)), 0);
    const rebaja = Number(discount) || 0;
    const productos = salesTotal(sales, products);
    const total = Math.max(subtotal - rebaja, 0) + productos;
    // Al corregir, todos los pagos están en la lista: ninguno viene ya descontado.
    const verified = correction ? 0 : Number(appointment.paid_amount);
    const saldo = Math.max(total - verified, 0);
    const fresh = tenders.reduce((sum, tender) => sum + (Number(tender.amount) || 0), 0);

    // La comisión se congela al cobrar: esto es lo que verá la especialista.
    const commissions = commissionsOf(lines, serviceById, stylistById, {
        gross: settings.commission_base === 'gross',
        discount: rebaja,
        modelCommission: Number(settings.model_commission),
    });

    function changeLines(next: ServiceLine[]) {
        setUses((current) => syncUses(current, lines, next, serviceUses));
        setLines(next);
    }

    function updateTender(index: number, patch: Partial<Tender>) {
        setTenders((current) => current.map((tender, i) => (i === index ? { ...tender, ...patch } : tender)));
    }

    return (
        <Card title={correction ? 'Corregir la atención' : 'Cobrar la atención'}>
            <p className="mb-4 text-sm text-ink-soft">
                {correction
                    ? 'Deja la atención como debió quedar. Las comisiones se recalculan, y si alguna ya se pagó la diferencia queda en el saldo de la especialista. Si el día ya se cerró, hay que volver a cerrarlo.'
                    : 'Confirmá los servicios que se hicieron, cambiá a la especialista que los hizo y anotá con qué pagó la clienta. '}
            </p>

            <Form
                action={`/salon/appointments/${appointment.id}/${correction ? 'correction' : 'checkout'}`}
                method="post"
                className="space-y-6"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="space-y-2">
                            <SalonLines
                                lines={lines}
                                onChange={changeLines}
                                services={catalog}
                                stylists={crew}
                                modelCommission={settings.model_commission}
                                pickService
                                editRate
                            />
                            <Button
                                size="sm"
                                onClick={() => changeLines([...lines, newLine(0, appointment.stylist_id)])}
                            >
                                <Plus className="size-4" aria-hidden />
                                Agregar servicio
                            </Button>
                            {errors.items && <p className="text-xs font-semibold text-thread-dark">{errors.items}</p>}
                            {correction && <input type="hidden" name="stock" value="1" />}
                            <div className="space-y-4 pt-4">
                                <ProductUses
                                    stylists={crew}
                                    products={products}
                                    value={uses}
                                    onChange={setUses}
                                    error={errors.uses}
                                />
                                <ProductSales
                                    stylists={crew}
                                    products={products}
                                    value={sales}
                                    onChange={setSales}
                                    error={errors.sales}
                                />
                            </div>
                        </div>

                        <div className="grid gap-4 sm:grid-cols-[8rem_1fr]">
                            <Field label="Descuento (Bs)" error={errors.discount}>
                                <Input
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    value={discount}
                                    onChange={(event) => setDiscount(event.target.value)}
                                    name="discount"
                                    placeholder="0.00"
                                />
                            </Field>
                            <Field
                                label="Motivo del descuento"
                                error={errors.discount_reason}
                                hint="Obligatorio si hay descuento."
                            >
                                <Input
                                    name="discount_reason"
                                    defaultValue={correction ? (appointment.discount_reason ?? '') : undefined}
                                    maxLength={100}
                                    list="salon-discount-reasons"
                                    placeholder="Clienta fija, promo TikTok…"
                                />
                                <datalist id="salon-discount-reasons">
                                    {discountReasons.map((reason) => (
                                        <option key={reason} value={reason} />
                                    ))}
                                </datalist>
                            </Field>
                        </div>

                        <div>
                            <p className="mb-2 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                Con qué pagó
                            </p>
                            <div className="space-y-2">
                                {tenders.map((tender, index) => (
                                    <div key={index} className="grid items-end gap-3 sm:grid-cols-[1fr_8rem_auto]">
                                        {tender.id && (
                                            <input type="hidden" name={`payments[${index}][id]`} value={tender.id} />
                                        )}
                                        <Field
                                            label="Forma de pago"
                                            hint={
                                                tender.paidDate
                                                    ? `Entró en la caja del ${salonDay(tender.paidDate)}.`
                                                    : undefined
                                            }
                                        >
                                            <Select
                                                value={tender.method}
                                                onChange={(event) =>
                                                    updateTender(index, { method: event.target.value })
                                                }
                                                name={`payments[${index}][method]`}
                                            >
                                                {methods.map((method) => (
                                                    <option key={method} value={method}>
                                                        {methodLabels[method as keyof typeof methodLabels] ?? method}
                                                    </option>
                                                ))}
                                            </Select>
                                        </Field>
                                        <Field label="Monto (Bs)">
                                            <Input
                                                type="number"
                                                inputMode="decimal"
                                                min="0"
                                                step="0.01"
                                                value={tender.amount}
                                                onChange={(event) =>
                                                    updateTender(index, { amount: event.target.value })
                                                }
                                                name={`payments[${index}][amount]`}
                                                required
                                                placeholder="0.00"
                                            />
                                        </Field>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() =>
                                                setTenders((current) => current.filter((_, i) => i !== index))
                                            }
                                            disabled={!correction && tenders.length === 1}
                                            aria-label="Quitar pago"
                                        >
                                            <Trash2 className="size-4" aria-hidden />
                                        </Button>
                                    </div>
                                ))}
                            </div>
                            <Button
                                size="sm"
                                className="mt-2"
                                onClick={() => setTenders((current) => [...current, { method: 'qr', amount: '' }])}
                            >
                                <Plus className="size-4" aria-hidden />
                                Otra forma de pago
                            </Button>
                            {errors.payments && (
                                <p className="mt-1 text-xs font-semibold text-thread-dark">{errors.payments}</p>
                            )}
                        </div>

                        <div className="grid gap-6 lg:grid-cols-2">
                            <div className="space-y-2 border-t border-ink/15 pt-4 text-sm">
                                <Row label="Servicios">{money(subtotal.toFixed(2))}</Row>
                                {rebaja > 0 && <Row label="Descuento">−{money(rebaja.toFixed(2))}</Row>}
                                {productos > 0 && <Row label="Productos">{money(productos.toFixed(2))}</Row>}
                                <Row label="Total">
                                    <span className="font-display text-base font-bold">{money(total.toFixed(2))}</span>
                                </Row>
                                {verified > 0 && <Row label="Seña ya verificada">{money(verified.toFixed(2))}</Row>}
                                <Row label={correction ? 'Deben sumar los pagos' : 'Por cobrar ahora'}>
                                    {money(saldo.toFixed(2))}
                                </Row>
                                {fresh !== saldo && (
                                    <p className="text-xs font-semibold text-thread-dark">
                                        {fresh < saldo
                                            ? `Faltan ${money((saldo - fresh).toFixed(2))} para cubrir la cuenta.`
                                            : `Estás cobrando ${money((fresh - saldo).toFixed(2))} de más.`}
                                    </p>
                                )}
                            </div>

                            {owner && (
                                <div className="border-t border-ink/15 pt-4">
                                    <p className="mb-2 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                        Lo que gana cada especialista
                                    </p>
                                    <ul className="space-y-1 text-sm">
                                        {commissions.map((commission) => (
                                            <li key={commission.id} className="flex justify-between gap-3">
                                                <span>{commission.name}</span>
                                                <span className="font-semibold tabular-nums">
                                                    {money(commission.amount.toFixed(2))}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                </div>
                            )}
                        </div>

                        <Field label="Nota de la atención (opcional)" error={errors.notes}>
                            <Textarea name="notes" maxLength={400} defaultValue={appointment.notes ?? ''} rows={3} />
                        </Field>

                        {correction && (
                            <Field
                                label="¿Por qué corriges?"
                                error={errors.reason}
                                hint="Obligatorio. Queda en la bitácora con tu nombre, la hora y desde dónde lo hiciste."
                            >
                                <Textarea
                                    name="reason"
                                    required
                                    minLength={5}
                                    maxLength={400}
                                    rows={2}
                                    placeholder="Se cobró en efectivo pero pagó por QR"
                                />
                            </Field>
                        )}

                        <div className="flex flex-wrap gap-2">
                            <Button type="submit" variant="primary" disabled={processing}>
                                <Check className="size-4" aria-hidden />
                                {correction
                                    ? processing
                                        ? 'Guardando…'
                                        : 'Guardar corrección'
                                    : processing
                                      ? 'Cobrando…'
                                      : 'Cobrar y terminar'}
                            </Button>
                            {correction && onCancel && <Button onClick={onCancel}>Cancelar</Button>}
                        </div>
                    </>
                )}
            </Form>
        </Card>
    );
}

function RescheduleCard({
    appointment,
    stylists,
    today,
}: {
    appointment: SalonAppointment;
    stylists: SalonStylist[];
    today: string;
}) {
    const [open, setOpen] = useState(false);

    return (
        <Card title="Reagendar">
            {!open ? (
                <div className="flex flex-wrap items-center justify-between gap-3">
                    <p className="text-sm text-ink-soft">
                        Cambia el día, la hora o la especialista. El anticipo queda.
                    </p>
                    <Button onClick={() => setOpen(true)}>Mover la cita</Button>
                </div>
            ) : (
                <Form
                    action={`/salon/appointments/${appointment.id}/reschedule`}
                    method="post"
                    onSuccess={() => setOpen(false)}
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <div className="space-y-4">
                            <div className="grid gap-4 sm:grid-cols-3">
                                <Field label="Día" error={errors.date}>
                                    <Input
                                        type="date"
                                        name="date"
                                        min={today}
                                        defaultValue={appointment.appointment_date}
                                        required
                                    />
                                </Field>
                                <Field label="Hora" error={errors.start}>
                                    <Input
                                        type="time"
                                        name="start"
                                        defaultValue={clock(appointment.start_min)}
                                        required
                                    />
                                </Field>
                                <Field label="Especialista" error={errors.stylist_id}>
                                    <Select name="stylist_id" defaultValue={String(appointment.stylist_id)}>
                                        {stylists.map((stylist) => (
                                            <option key={stylist.id} value={stylist.id}>
                                                {stylist.name}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                            </div>
                            <div className="flex gap-2">
                                <Button type="submit" variant="primary" disabled={processing}>
                                    {processing ? 'Moviendo…' : 'Guardar nuevo horario'}
                                </Button>
                                <Button onClick={() => setOpen(false)}>No mover</Button>
                            </div>
                        </div>
                    )}
                </Form>
            )}
        </Card>
    );
}

function RefundCard({
    appointment,
    refunds,
    methods,
}: {
    appointment: SalonAppointment;
    refunds: SalonRefund[];
    methods: string[];
}) {
    const left = Math.max(Number(appointment.paid_amount) - Number(appointment.refunded_amount), 0);

    return (
        <Card title="Devolver anticipo">
            <p className="mb-4 text-sm text-ink-soft">
                Pagó {money(appointment.paid_amount)}. Lo que no devuelvas queda para el salón. Sale de la caja de hoy.
            </p>
            {refunds.length > 0 && (
                <ul className="mb-4 divide-y divide-ink/10 text-sm">
                    {refunds.map((refund) => (
                        <li key={refund.id} className="py-2">
                            <span className="font-semibold">{money(refund.amount)}</span> ·{' '}
                            {methodLabels[refund.method]} · {salonDay(refund.refund_date)}
                            {refund.created_by ? ` · ${refund.created_by.name}` : ''}
                            <span className="block text-ink-soft">{refund.reason}</span>
                        </li>
                    ))}
                </ul>
            )}
            {left > 0 && (
                <Form
                    action={`/salon/appointments/${appointment.id}/refunds`}
                    method="post"
                    resetOnSuccess
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <div className="grid items-end gap-4 sm:grid-cols-2">
                            <Field label="Cuánto se devuelve (Bs)" error={errors.amount}>
                                <Input
                                    name="amount"
                                    type="number"
                                    inputMode="decimal"
                                    min="0.01"
                                    max={left.toFixed(2)}
                                    step="0.01"
                                    required
                                    defaultValue={left.toFixed(2)}
                                />
                            </Field>
                            <Field label="Cómo" error={errors.method}>
                                <Select name="method" defaultValue="cash">
                                    {methods.map((method) => (
                                        <option key={method} value={method}>
                                            {methodLabels[method as keyof typeof methodLabels] ?? method}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Field label="Motivo" error={errors.reason} className="sm:col-span-2">
                                <Input name="reason" required minLength={5} maxLength={255} />
                            </Field>
                            <Button type="submit" variant="danger" disabled={processing}>
                                {processing ? 'Guardando…' : 'Registrar devolución'}
                            </Button>
                        </div>
                    )}
                </Form>
            )}
        </Card>
    );
}

function DepositReview({ paymentId, amount }: { paymentId: number; amount: string }) {
    return (
        <Card title="Comprobante de la seña">
            <p className="mb-4 text-sm text-ink-soft">
                La clienta dice haber pagado {money(amount)}. Mientras no lo revises, su horario sigue reservado.
            </p>

            <a
                href={`/salon/payments/${paymentId}/voucher`}
                target="_blank"
                rel="noreferrer"
                className="block border border-ink/15 bg-linen p-2"
            >
                <img
                    src={`/salon/payments/${paymentId}/voucher`}
                    alt="Comprobante de la seña"
                    className="mx-auto max-h-96 w-auto object-contain"
                />
            </a>

            <div className="mt-4 grid items-start gap-4 sm:grid-cols-2">
                <Form action={`/salon/payments/${paymentId}/verification`} method="post">
                    {({ processing }) => (
                        <Button type="submit" variant="primary" disabled={processing} className="w-full">
                            <Check className="size-4" aria-hidden />
                            {processing ? 'Verificando…' : 'Verificar y confirmar'}
                        </Button>
                    )}
                </Form>

                <Form action={`/salon/payments/${paymentId}/rejection`} method="post">
                    {({ errors, processing }) => (
                        <div className="space-y-2">
                            <Field label="Rechazar con motivo" error={errors.reason}>
                                <Input name="reason" maxLength={255} placeholder="El monto no coincide" required />
                            </Field>
                            <Button type="submit" variant="danger" disabled={processing} className="w-full">
                                <X className="size-4" aria-hidden />
                                {processing ? 'Rechazando…' : 'Rechazar'}
                            </Button>
                        </div>
                    )}
                </Form>
            </div>
        </Card>
    );
}
