import { Form, Link } from '@inertiajs/react';
import { Plus, Trash2 } from 'lucide-react';
import { useMemo, useState } from 'react';
import ClientSearch from '@/components/ClientSearch';
import ProductSales, { salesTotal, type ProductSale } from '@/components/ProductSales';
import ProductUses, { type ProductUse } from '@/components/ProductUses';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Select, Stat } from '@/components/ui';
import { money } from '@/lib/format';
import { clock, methodLabels, productLabel, salonDay, sourceLabels } from '@/lib/salon';
import type {
    SalonAppointment,
    SalonClient,
    SalonMethod,
    SalonProduct,
    SalonSale,
    SalonService,
    SalonSource,
    SalonStylist,
} from '@/types';

type Totals = {
    count: number;
    total: string;
    cash: string;
    qr: string;
    transfer: string;
    card: string;
};

type Props = {
    today: string;
    attended: SalonAppointment[];
    sales: SalonSale[];
    totals: Totals;
    services: SalonService[];
    stylists: SalonStylist[];
    clients: SalonClient[];
    sources: SalonSource[];
    discountReasons: string[];
    methods: SalonMethod[];
    products: SalonProduct[];
};

/** Un servicio que se hizo: cuál, quién lo hizo y, si cambió, a cuánto se cobró. */
type Line = { serviceId: number; stylistId: number; price: string };

export default function Index({
    today,
    attended,
    sales,
    totals,
    services,
    stylists,
    clients,
    sources,
    discountReasons,
    methods,
    products,
}: Props) {
    return (
        <AppLayout title="Registro de clientas">
            <PageHeader
                title="Registro de clientas"
                description={`${salonDay(today)}. Anota a cada clienta al terminar: queda cobrada y suma a la caja del día.`}
            />

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Atendidas hoy" value={String(totals.count)} />
                <Stat label="Efectivo" value={money(totals.cash)} />
                <Stat label="QR y transferencia" value={money(Number(totals.qr) + Number(totals.transfer))} />
                <Stat label="Total cobrado" value={money(totals.total)} />
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-5">
                <div className="lg:col-span-3">
                    <WalkInForm
                        services={services}
                        stylists={stylists}
                        clients={clients}
                        sources={sources}
                        discountReasons={discountReasons}
                        methods={methods}
                        products={products}
                    />
                </div>
                <div className="lg:col-span-2">
                    <Attended attended={attended} sales={sales} />
                </div>
            </div>
        </AppLayout>
    );
}

function WalkInForm({
    services,
    stylists,
    clients,
    sources,
    discountReasons,
    methods,
    products,
}: Omit<Props, 'today' | 'attended' | 'sales' | 'totals'>) {
    const [client, setClient] = useState({ name: '', phone: '' });
    const [uses, setUses] = useState<ProductUse[]>([]);
    const [sold, setSold] = useState<ProductSale[]>([]);
    const [source, setSource] = useState<SalonSource>('walkin');
    const [stylistId, setStylistId] = useState(stylists[0]?.id ?? 0);
    const [lines, setLines] = useState<Line[]>([]);
    const [discount, setDiscount] = useState('');
    const [showDiscount, setShowDiscount] = useState(false);
    const [method, setMethod] = useState<SalonMethod>('cash');
    const [split, setSplit] = useState(false);
    const [amounts, setAmounts] = useState<Record<string, string>>({});

    const serviceById = useMemo(() => new Map(services.map((service) => [service.id, service])), [services]);

    const categories = useMemo(() => {
        const groups = new Map<string, SalonService[]>();
        for (const service of services) {
            groups.set(service.category, [...(groups.get(service.category) ?? []), service]);
        }

        return [...groups.entries()];
    }, [services]);

    const subtotal = lines.reduce(
        (sum, line) => sum + (line.price ? Number(line.price) : Number(serviceById.get(line.serviceId)?.price ?? 0)),
        0,
    );
    // El descuento es de los servicios; los productos se cobran a su precio.
    const total = Math.max(subtotal - (Number(discount) || 0), 0) + salesTotal(sold, products);
    const splitSum = methods.reduce((sum, option) => sum + (Number(amounts[option]) || 0), 0);
    const tenders = split
        ? methods.map((option) => ({ method: option, amount: amounts[option] ?? '' }))
        : [{ method, amount: total.toFixed(2) }];

    function updateLine(index: number, patch: Partial<Line>) {
        setLines((current) => current.map((line, i) => (i === index ? { ...line, ...patch } : line)));
    }

    function reset() {
        setClient({ name: '', phone: '' });
        setUses([]);
        setSold([]);
        setSource('walkin');
        setLines([]);
        setDiscount('');
        setShowDiscount(false);
        setMethod('cash');
        setSplit(false);
        setAmounts({});
    }

    return (
        <Card title="Nueva clienta">
            <Form action="/salon/walkins" method="post" onSuccess={reset} options={{ preserveScroll: true }}>
                {({ errors, processing }) => (
                    <div className="space-y-6">
                        <ClientSearch
                            clients={clients}
                            value={client}
                            onChange={setClient}
                            errors={{ name: errors.name, phone: errors.phone }}
                        />

                        <Chips
                            label="¿Cómo llegó?"
                            name="source"
                            value={source}
                            options={sources.filter((option) => option !== 'repeat')}
                            labelOf={(option) => sourceLabels[option]}
                            onChange={setSource}
                            error={errors.source}
                        />

                        <div>
                            <p className="mb-2 text-sm font-semibold">¿Quién atendió?</p>
                            <div className="flex flex-wrap gap-2">
                                {stylists.map((stylist) => (
                                    <ChipButton
                                        key={stylist.id}
                                        active={stylistId === stylist.id}
                                        onClick={() => setStylistId(stylist.id)}
                                    >
                                        <span
                                            className="size-2.5 rounded-full"
                                            style={{ backgroundColor: stylist.color }}
                                            aria-hidden
                                        />
                                        {stylist.name}
                                    </ChipButton>
                                ))}
                            </div>
                        </div>

                        <div>
                            <p className="mb-2 text-sm font-semibold">Toca lo que se hizo</p>
                            <div className="space-y-3">
                                {categories.map(([category, group]) => (
                                    <div key={category}>
                                        <p className="mb-1 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                            {category}
                                        </p>
                                        <div className="flex flex-wrap gap-2">
                                            {group.map((service) => (
                                                <button
                                                    key={service.id}
                                                    type="button"
                                                    onClick={() =>
                                                        setLines((current) => [
                                                            ...current,
                                                            { serviceId: service.id, stylistId, price: '' },
                                                        ])
                                                    }
                                                    className="flex min-h-11 items-center gap-2 border border-ink/25 px-3 py-2 text-left text-sm hover:border-ink hover:bg-linen"
                                                >
                                                    <Plus className="size-4 shrink-0" aria-hidden />
                                                    <span className="font-semibold">{service.name}</span>
                                                    <span className="text-ink-soft tabular-nums">
                                                        {money(service.price)}
                                                    </span>
                                                </button>
                                            ))}
                                        </div>
                                    </div>
                                ))}
                            </div>
                        </div>

                        {lines.length > 0 && (
                            <ul className="divide-y divide-ink/10 border-y border-ink/15">
                                {lines.map((line, index) => {
                                    const service = serviceById.get(line.serviceId);

                                    return (
                                        <li
                                            key={index}
                                            className="grid items-end gap-2 py-3 sm:grid-cols-[1fr_10rem_6rem_auto]"
                                        >
                                            <input
                                                type="hidden"
                                                name={`items[${index}][service_id]`}
                                                value={line.serviceId}
                                            />
                                            <p className="self-center font-semibold">{service?.name}</p>
                                            <Select
                                                aria-label="Especialista"
                                                name={`items[${index}][stylist_id]`}
                                                value={String(line.stylistId)}
                                                onChange={(event) =>
                                                    updateLine(index, { stylistId: Number(event.target.value) })
                                                }
                                            >
                                                {stylists.map((stylist) => (
                                                    <option key={stylist.id} value={stylist.id}>
                                                        {stylist.name}
                                                    </option>
                                                ))}
                                            </Select>
                                            <Input
                                                aria-label="Precio cobrado"
                                                type="number"
                                                inputMode="decimal"
                                                min="0"
                                                step="0.01"
                                                name={line.price ? `items[${index}][price]` : undefined}
                                                value={line.price}
                                                onChange={(event) => updateLine(index, { price: event.target.value })}
                                                placeholder={service?.price}
                                            />
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                aria-label={`Quitar ${service?.name ?? 'servicio'}`}
                                                onClick={() =>
                                                    setLines((current) => current.filter((_, i) => i !== index))
                                                }
                                            >
                                                <Trash2 className="size-4" aria-hidden />
                                            </Button>
                                        </li>
                                    );
                                })}
                            </ul>
                        )}
                        {errors.items && <p className="text-xs font-semibold text-thread-dark">{errors.items}</p>}

                        <ProductUses products={products} value={uses} onChange={setUses} error={errors.uses} />

                        <ProductSales products={products} value={sold} onChange={setSold} error={errors.sales} />

                        {showDiscount ? (
                            <div className="grid gap-4 sm:grid-cols-[8rem_1fr]">
                                <Field label="Descuento (Bs)" error={errors.discount}>
                                    <Input
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        name="discount"
                                        value={discount}
                                        onChange={(event) => setDiscount(event.target.value)}
                                    />
                                </Field>
                                <Field label="Motivo" error={errors.discount_reason}>
                                    <Input
                                        name="discount_reason"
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
                        ) : (
                            <Button size="sm" variant="ghost" onClick={() => setShowDiscount(true)}>
                                <Plus className="size-4" aria-hidden />
                                Agregar descuento
                            </Button>
                        )}

                        <div>
                            <div className="mb-2 flex items-center justify-between gap-3">
                                <p className="text-sm font-semibold">¿Cómo pagó?</p>
                                <button
                                    type="button"
                                    className="text-sm font-semibold text-denim underline"
                                    onClick={() => setSplit((current) => !current)}
                                >
                                    {split ? 'Un solo pago' : 'Pagó de dos formas'}
                                </button>
                            </div>
                            {split ? (
                                <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                                    {methods.map((option) => (
                                        <Field key={option} label={methodLabels[option]}>
                                            <Input
                                                type="number"
                                                inputMode="decimal"
                                                min="0"
                                                step="0.01"
                                                value={amounts[option] ?? ''}
                                                onChange={(event) =>
                                                    setAmounts((current) => ({
                                                        ...current,
                                                        [option]: event.target.value,
                                                    }))
                                                }
                                                placeholder="0"
                                            />
                                        </Field>
                                    ))}
                                </div>
                            ) : (
                                <div className="flex flex-wrap gap-2">
                                    {methods.map((option) => (
                                        <ChipButton
                                            key={option}
                                            active={method === option}
                                            onClick={() => setMethod(option)}
                                        >
                                            {methodLabels[option]}
                                        </ChipButton>
                                    ))}
                                </div>
                            )}
                            {tenders.map((tender, index) => (
                                <span key={tender.method}>
                                    <input type="hidden" name={`payments[${index}][method]`} value={tender.method} />
                                    <input
                                        type="hidden"
                                        name={`payments[${index}][amount]`}
                                        value={tender.amount || '0'}
                                    />
                                </span>
                            ))}
                            {split && Math.abs(splitSum - total) > 0.009 && (
                                <p className="mt-2 text-sm font-semibold text-ochre">
                                    Los pagos suman {money(splitSum)} y la cuenta es {money(total)}.
                                </p>
                            )}
                            {errors.payments && (
                                <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.payments}</p>
                            )}
                        </div>

                        <Button
                            type="submit"
                            variant="primary"
                            className="w-full text-base"
                            disabled={processing || (lines.length === 0 && sold.length === 0)}
                        >
                            {processing ? 'Guardando…' : `Guardar y cobrar ${money(total)}`}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}

function Attended({ attended, sales }: { attended: SalonAppointment[]; sales: SalonSale[] }) {
    return (
        <Card title="Atendidas hoy">
            {attended.length === 0 && sales.length === 0 ? (
                <EmptyState title="Todavía nadie" hint="Cada clienta que registres aparece aquí con lo que pagó." />
            ) : (
                <ul className="divide-y divide-ink/10">
                    {attended.map((appointment) => (
                        <li key={appointment.id}>
                            <Link
                                href={`/salon/appointments/${appointment.id}`}
                                className="flex items-start justify-between gap-3 py-3 hover:bg-linen"
                            >
                                <div className="min-w-0">
                                    <p className="font-semibold">
                                        <span className="text-ink-soft tabular-nums">{clock(appointment.end_min)}</span>{' '}
                                        {appointment.client_name}
                                    </p>
                                    <p className="mt-0.5 text-sm text-ink-soft">
                                        {(appointment.items ?? [])
                                            .map((item) => `${item.service_name} (${item.stylist?.name ?? '—'})`)
                                            .join(', ')}
                                    </p>
                                    <div className="mt-1 flex flex-wrap gap-1">
                                        {(appointment.payments ?? [])
                                            .filter((payment) => payment.status === 'paid')
                                            .map((payment) => (
                                                <Badge
                                                    key={payment.id}
                                                    tone={payment.method === 'cash' ? 'moss' : 'denim'}
                                                >
                                                    {methodLabels[payment.method]} {money(payment.amount)}
                                                </Badge>
                                            ))}
                                    </div>
                                </div>
                                <span className="shrink-0 font-display text-lg font-bold tabular-nums">
                                    {money(appointment.total)}
                                </span>
                            </Link>
                        </li>
                    ))}
                    {sales.map((sale) => (
                        <li key={`sale-${sale.id}`} className="flex items-start justify-between gap-3 py-3">
                            <div className="min-w-0">
                                <p className="font-semibold">
                                    <Badge tone="ochre">Venta</Badge> {sale.client_name ?? 'Clienta de paso'}
                                </p>
                                <p className="mt-0.5 text-sm text-ink-soft">
                                    {(sale.lines ?? [])
                                        .map((line) => (line.product ? productLabel(line.product) : ''))
                                        .join(', ')}
                                </p>
                                <div className="mt-1 flex flex-wrap gap-1">
                                    {(sale.payments ?? []).map((payment) => (
                                        <Badge key={payment.id} tone={payment.method === 'cash' ? 'moss' : 'denim'}>
                                            {methodLabels[payment.method]} {money(payment.amount)}
                                        </Badge>
                                    ))}
                                </div>
                            </div>
                            <div className="flex shrink-0 flex-col items-end gap-1">
                                <span className="font-display text-lg font-bold tabular-nums">{money(sale.total)}</span>
                                <SaleVoid sale={sale} />
                            </div>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

function Chips<T extends string>({
    label,
    name,
    value,
    options,
    labelOf,
    onChange,
    error,
}: {
    label: string;
    name: string;
    value: T;
    options: T[];
    labelOf: (option: T) => string;
    onChange: (option: T) => void;
    error?: string;
}) {
    return (
        <div>
            <p className="mb-2 text-sm font-semibold">{label}</p>
            <input type="hidden" name={name} value={value} />
            <div className="flex flex-wrap gap-2">
                {options.map((option) => (
                    <ChipButton key={option} active={value === option} onClick={() => onChange(option)}>
                        {labelOf(option)}
                    </ChipButton>
                ))}
            </div>
            {error && <p className="mt-1 text-xs font-semibold text-thread-dark">{error}</p>}
        </div>
    );
}

function ChipButton({
    active,
    onClick,
    children,
}: {
    active: boolean;
    onClick: () => void;
    children: React.ReactNode;
}) {
    return (
        <button
            type="button"
            aria-pressed={active}
            onClick={onClick}
            className={`inline-flex min-h-11 items-center gap-2 border px-3 py-2 text-sm font-semibold ${
                active ? 'border-denim bg-denim text-paper' : 'border-ink/25 text-ink hover:border-ink'
            }`}
        >
            {children}
        </button>
    );
}

/** Anula una venta de mostrador mal anotada; pide el motivo para la bitácora. */
function SaleVoid({ sale }: { sale: SalonSale }) {
    const [open, setOpen] = useState(false);

    if (!open) {
        return (
            <button
                type="button"
                className="text-xs font-semibold text-ink-soft underline hover:text-thread-dark"
                onClick={() => setOpen(true)}
            >
                Anular
            </button>
        );
    }

    return (
        <Form
            action={`/salon/sales/${sale.id}/void`}
            method="post"
            options={{ preserveScroll: true }}
            className="mt-1 w-56 space-y-2"
        >
            {({ errors, processing }) => (
                <>
                    <Field label="¿Por qué la anulas?" error={errors.reason}>
                        <Input name="reason" placeholder="Anoté el tono equivocado" required autoFocus />
                    </Field>
                    <div className="flex justify-end gap-2">
                        <Button size="sm" variant="ghost" onClick={() => setOpen(false)}>
                            No
                        </Button>
                        <Button size="sm" variant="danger" type="submit" disabled={processing}>
                            Anular venta
                        </Button>
                    </div>
                </>
            )}
        </Form>
    );
}
