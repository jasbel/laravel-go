import { Form, Link, usePage } from '@inertiajs/react';
import { Plus, SlidersHorizontal, X } from 'lucide-react';
import { useState } from 'react';
import ClientSearch from '@/components/ClientSearch';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Textarea } from '@/components/ui';
import { money } from '@/lib/format';
import { rentalStatus } from '@/lib/rentals';
import { salonDay } from '@/lib/salon';
import type { SalonClient, SalonRental, SalonRentalItem } from '@/types';

type Props = {
    rentals: SalonRental[];
    items: SalonRentalItem[];
    clients: SalonClient[];
    today: string;
};

export default function Index({ rentals, items, clients, today }: Props) {
    const [creating, setCreating] = useState(false);
    const owner = usePage().props.auth.user?.admin_scope !== 'salon_cashier';
    const late = rentals.filter((rental) => rental.late);
    const delivered = rentals.filter((rental) => rental.status === 'delivered' && !rental.late);
    const reserved = rentals.filter((rental) => rental.status === 'reserved');
    const closed = rentals.filter((rental) => rental.status === 'returned' || rental.status === 'cancelled');

    return (
        <AppLayout title="Alquiler">
            <PageHeader
                title="Alquiler"
                description="Vestidos y accesorios: qué está apartado, qué está afuera y qué tiene que volver."
                actions={
                    <>
                        {owner && (
                            <Button href="/salon/rental-items">
                                <SlidersHorizontal className="size-4" aria-hidden />
                                Catálogo
                            </Button>
                        )}
                        <Button variant={creating ? 'secondary' : 'primary'} onClick={() => setCreating(!creating)}>
                            {creating ? <X className="size-4" aria-hidden /> : <Plus className="size-4" aria-hidden />}
                            {creating ? 'Cerrar' : 'Nuevo alquiler'}
                        </Button>
                    </>
                }
            />

            {creating && <RentalForm items={items} clients={clients} today={today} />}

            <div className={`space-y-6 ${creating ? 'mt-6' : ''}`}>
                {late.length > 0 && <RentalList title="Atrasados" rentals={late} />}
                <RentalList title="Por entregar" rentals={reserved} />
                <RentalList title="Afuera" rentals={delivered} />
                {closed.length > 0 && <RentalList title="Cerrados" rentals={closed} />}
            </div>
        </AppLayout>
    );
}

function RentalList({ title, rentals }: { title: string; rentals: SalonRental[] }) {
    return (
        <Card title={title}>
            {rentals.length === 0 ? (
                <p className="text-sm text-ink-soft">Nada por aquí.</p>
            ) : (
                <ul className="divide-y divide-ink/10">
                    {rentals.map((rental) => (
                        <li key={rental.id}>
                            <Link href={`/salon/rentals/${rental.id}`} className="flex justify-between gap-3 py-3">
                                <span className="min-w-0">
                                    <span className="block font-semibold">{rental.client_name}</span>
                                    <span className="block text-sm text-ink-soft">
                                        {rental.lines?.map((line) => line.item_name).join(', ')}
                                    </span>
                                    <span className="block text-sm text-ink-soft">
                                        {salonDay(rental.pickup_date)} → {salonDay(rental.due_date)}
                                    </span>
                                </span>
                                <span className="shrink-0 text-right">
                                    <span className="block font-semibold tabular-nums">{money(rental.total)}</span>
                                    {rental.late ? (
                                        <Badge tone="thread">Atrasado</Badge>
                                    ) : (
                                        <Badge tone={rentalStatus[rental.status].tone}>
                                            {rentalStatus[rental.status].label}
                                        </Badge>
                                    )}
                                    {Number(rental.balance) > 0 && (
                                        <span className="mt-1 block text-sm text-ink-soft">
                                            Falta {money(rental.balance)}
                                        </span>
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

type Chosen = { quantity: string; price: string };

function RentalForm({ items, clients, today }: Omit<Props, 'rentals'>) {
    const [client, setClient] = useState({ name: '', phone: '' });
    const [chosen, setChosen] = useState<Record<number, Chosen>>({});
    const picked = items.filter((item) => chosen[item.id]);
    const linePrice = (item: SalonRentalItem) =>
        chosen[item.id].price === ''
            ? Number(item.price) * (Number(chosen[item.id].quantity) || 0)
            : Number(chosen[item.id].price);
    const total = picked.reduce((sum, item) => sum + linePrice(item), 0);

    if (items.length === 0) {
        return (
            <Card>
                <EmptyState title="Todavía no hay nada para alquilar" hint="La dueña lo carga en «Catálogo»." />
            </Card>
        );
    }

    const toggle = (id: number) => {
        const next = { ...chosen };
        if (next[id]) {
            delete next[id];
        } else {
            next[id] = { quantity: '1', price: '' };
        }
        setChosen(next);
    };

    return (
        <Card title="Nuevo alquiler">
            <Form action="/salon/rentals" method="post">
                {({ errors, processing }) => (
                    <div className="space-y-4">
                        <ClientSearch
                            clients={clients}
                            value={client}
                            onChange={setClient}
                            errors={{ name: errors.name, phone: errors.phone }}
                            phoneRequired
                        />
                        <div className="grid grid-cols-2 gap-4">
                            <Field label="Se lleva el" error={errors.pickup_date}>
                                <Input name="pickup_date" type="date" min={today} defaultValue={today} required />
                            </Field>
                            <Field label="Devuelve el" error={errors.due_date}>
                                <Input name="due_date" type="date" min={today} required />
                            </Field>
                        </div>

                        <ul className="divide-y divide-ink/10 border-y border-ink/15">
                            {items.map((item) => (
                                <li key={item.id} className="py-2">
                                    <label className="flex min-h-11 items-center gap-3">
                                        <input
                                            type="checkbox"
                                            className="size-5 shrink-0"
                                            checked={Boolean(chosen[item.id])}
                                            onChange={() => toggle(item.id)}
                                        />
                                        {item.image_url && (
                                            <img
                                                src={item.image_url}
                                                alt=""
                                                className="size-12 shrink-0 object-cover"
                                            />
                                        )}
                                        <span className="min-w-0">
                                            <span className="block text-sm font-semibold">{item.name}</span>
                                            <span className="block text-xs text-ink-soft">{item.category}</span>
                                        </span>
                                        <span className="ml-auto shrink-0 text-sm tabular-nums">
                                            {money(item.price)}
                                        </span>
                                    </label>
                                    {chosen[item.id] && (
                                        <div className="grid grid-cols-2 gap-3 pt-2 pl-8">
                                            <Field label={`Cantidad (hay ${item.units})`}>
                                                <Input
                                                    type="number"
                                                    inputMode="numeric"
                                                    min="1"
                                                    max={item.units}
                                                    value={chosen[item.id].quantity}
                                                    onChange={(event) =>
                                                        setChosen({
                                                            ...chosen,
                                                            [item.id]: {
                                                                ...chosen[item.id],
                                                                quantity: event.target.value,
                                                            },
                                                        })
                                                    }
                                                />
                                            </Field>
                                            <Field label="Precio (Bs)">
                                                <Input
                                                    type="number"
                                                    inputMode="decimal"
                                                    min="0"
                                                    step="0.01"
                                                    value={chosen[item.id].price}
                                                    placeholder={String(
                                                        Number(item.price) * (Number(chosen[item.id].quantity) || 0),
                                                    )}
                                                    onChange={(event) =>
                                                        setChosen({
                                                            ...chosen,
                                                            [item.id]: {
                                                                ...chosen[item.id],
                                                                price: event.target.value,
                                                            },
                                                        })
                                                    }
                                                />
                                            </Field>
                                        </div>
                                    )}
                                </li>
                            ))}
                        </ul>
                        {picked.map((item, index) => (
                            <span key={item.id}>
                                <input type="hidden" name={`lines[${index}][item_id]`} value={item.id} />
                                <input
                                    type="hidden"
                                    name={`lines[${index}][quantity]`}
                                    value={chosen[item.id].quantity}
                                />
                                {chosen[item.id].price !== '' && (
                                    <input
                                        type="hidden"
                                        name={`lines[${index}][price]`}
                                        value={chosen[item.id].price}
                                    />
                                )}
                            </span>
                        ))}
                        {errors.lines && <p className="text-xs font-semibold text-thread-dark">{errors.lines}</p>}

                        <Field label="Nota (opcional)" error={errors.notes}>
                            <Textarea name="notes" rows={2} maxLength={400} />
                        </Field>
                        <Button type="submit" variant="primary" disabled={processing || picked.length === 0}>
                            Reservar · {money(total)}
                        </Button>
                    </div>
                )}
            </Form>
        </Card>
    );
}
