import { Form, Link, usePage } from '@inertiajs/react';
import { Plus, SlidersHorizontal, X } from 'lucide-react';
import { useState } from 'react';
import ClientSearch from '@/components/ClientSearch';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Select, Textarea } from '@/components/ui';
import { money } from '@/lib/format';
import { salonDay, sourceLabels } from '@/lib/salon';
import type { SalonClient, SalonPackage, SalonPackageBooking, SalonSource } from '@/types';

type Props = {
    bookings: SalonPackageBooking[];
    packages: SalonPackage[];
    clients: SalonClient[];
    sources: SalonSource[];
    today: string;
};

export default function Index({ bookings, packages, clients, sources, today }: Props) {
    const [creating, setCreating] = useState(false);
    const owner = usePage().props.auth.user?.admin_scope !== 'salon_cashier';
    const upcoming = bookings.filter((booking) => booking.status === 'booked' && booking.event_date >= today).reverse();
    const rest = bookings.filter((booking) => !upcoming.includes(booking));

    return (
        <AppLayout title="Paquetes">
            <PageHeader
                title="Paquetes"
                description="Bodas y eventos: la novia, sus acompañantes, sus fechas y lo que van pagando."
                actions={
                    <>
                        {owner && (
                            <Button href="/salon/package-catalog">
                                <SlidersHorizontal className="size-4" aria-hidden />
                                Catálogo
                            </Button>
                        )}
                        <Button variant={creating ? 'secondary' : 'primary'} onClick={() => setCreating(!creating)}>
                            {creating ? <X className="size-4" aria-hidden /> : <Plus className="size-4" aria-hidden />}
                            {creating ? 'Cerrar' : 'Nueva reserva'}
                        </Button>
                    </>
                }
            />

            {creating && <BookingForm packages={packages} clients={clients} sources={sources} today={today} />}

            <div className={`space-y-6 ${creating ? 'mt-6' : ''}`}>
                <BookingList title="Eventos que vienen" bookings={upcoming} />
                {rest.length > 0 && <BookingList title="Pasados y cancelados" bookings={rest} />}
            </div>
        </AppLayout>
    );
}

function BookingList({ title, bookings }: { title: string; bookings: SalonPackageBooking[] }) {
    return (
        <Card title={title}>
            {bookings.length === 0 ? (
                <EmptyState title="Sin reservas" hint="Cuando una clienta aparte un paquete, aparece aquí." />
            ) : (
                <ul className="divide-y divide-ink/10">
                    {bookings.map((booking) => (
                        <li key={booking.id}>
                            <Link
                                href={`/salon/packages/${booking.id}`}
                                className="flex items-start justify-between gap-3 py-3"
                            >
                                <span className="min-w-0">
                                    <span className="block font-semibold">{booking.client_name}</span>
                                    <span className="block text-sm text-ink-soft">
                                        {booking.package_name}
                                        {booking.companions > 0 && ` + ${booking.companions}`} ·{' '}
                                        {salonDay(booking.event_date)}
                                    </span>
                                </span>
                                <span className="shrink-0 text-right">
                                    <span className="block font-semibold tabular-nums">{money(booking.total)}</span>
                                    {booking.status === 'cancelled' ? (
                                        <Badge tone="ink">Cancelada</Badge>
                                    ) : Number(booking.balance) > 0 ? (
                                        <Badge tone="ochre">Falta {money(booking.balance)}</Badge>
                                    ) : (
                                        <Badge tone="moss">Pagado</Badge>
                                    )}
                                </span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </Card>
    );
}

function BookingForm({ packages, clients, sources, today }: Omit<Props, 'bookings'>) {
    const [client, setClient] = useState({ name: '', phone: '' });
    const [packageId, setPackageId] = useState(packages[0]?.id ?? 0);
    const [companions, setCompanions] = useState('0');
    const chosen = packages.find((option) => option.id === packageId);
    const total = Number(chosen?.base_price ?? 0) + Number(chosen?.person_price ?? 0) * (Number(companions) || 0);

    if (packages.length === 0) {
        return (
            <Card>
                <EmptyState title="Todavía no hay paquetes en el catálogo" hint="La dueña los crea en «Catálogo»." />
            </Card>
        );
    }

    return (
        <Card title="Nueva reserva">
            <Form action="/salon/packages" method="post">
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <ClientSearch
                            clients={clients}
                            value={client}
                            onChange={setClient}
                            errors={{ name: errors.name, phone: errors.phone }}
                            phoneRequired
                        />
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Paquete" error={errors.package_id}>
                                <Select
                                    name="package_id"
                                    value={String(packageId)}
                                    onChange={(event) => setPackageId(Number(event.target.value))}
                                >
                                    {packages.map((option) => (
                                        <option key={option.id} value={option.id}>
                                            {option.name} · {money(option.base_price)}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Field
                                label="Acompañantes"
                                error={errors.companions}
                                hint={chosen ? `${money(chosen.person_price)} cada una` : undefined}
                            >
                                <Input
                                    name="companions"
                                    type="number"
                                    inputMode="numeric"
                                    min="0"
                                    max="20"
                                    value={companions}
                                    onChange={(event) => setCompanions(event.target.value)}
                                />
                            </Field>
                            <Field label="Día del evento" error={errors.event_date}>
                                <Input name="event_date" type="date" min={today} required />
                            </Field>
                            <Field label="¿Cómo llegó?" error={errors.source}>
                                <Select name="source" defaultValue="whatsapp">
                                    {sources.map((source) => (
                                        <option key={source} value={source}>
                                            {sourceLabels[source]}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>
                        <Field label="Nota (opcional)" error={errors.notes}>
                            <Textarea name="notes" rows={2} maxLength={400} />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing}>
                            Reservar · {money(total)}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
