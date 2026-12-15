import { router } from '@inertiajs/react';
import { Search, Users } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, EmptyState, PageHeader } from '@/components/ui';
import { dateTime } from '@/lib/format';
import type { SalonClient } from '@/types';

type Props = {
    q: string;
    clients: SalonClient[];
};

export default function Index({ q, clients }: Props) {
    function goTo(search: string) {
        const query = new URLSearchParams();
        if (search) query.set('q', search);
        router.get(`/salon/clients?${query.toString()}`, {}, { preserveState: true, preserveScroll: true });
    }

    return (
        <AppLayout title="Clientas">
            <PageHeader
                title="Clientas"
                description="La base se arma sola con cada reserva: el celular es la llave. La ficha técnica guarda tintes, fórmulas y preferencias."
            />

            <Card className="mb-6">
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        const search = new FormData(event.currentTarget).get('q');
                        goTo(typeof search === 'string' ? search : '');
                    }}
                >
                    <label className="flex items-center gap-3">
                        <Search className="size-4 shrink-0 text-ink-soft" aria-hidden />
                        <input
                            type="search"
                            name="q"
                            defaultValue={q}
                            placeholder="Nombre o celular…"
                            className="w-full bg-transparent outline-none placeholder:text-ink-soft/70"
                        />
                    </label>
                </form>
            </Card>

            {clients.length === 0 ? (
                <Card>
                    <EmptyState
                        title={q ? 'Nadie coincide con la búsqueda' : 'Todavía no hay clientas'}
                        hint={
                            q
                                ? 'Prueba con otra palabra o los últimos dígitos del celular.'
                                : 'La primera reserva por la página pública crea la ficha automáticamente.'
                        }
                    />
                </Card>
            ) : (
                <Card>
                    <ul className="divide-y divide-ink/10">
                        {clients.map((client) => (
                            <li key={client.id} className="flex items-center justify-between gap-3 py-3">
                                <div className="min-w-0">
                                    <p className="font-semibold">{client.name}</p>
                                    <p className="mt-0.5 text-sm text-ink-soft tabular-nums">
                                        {client.phone} · {client.visits_count}{' '}
                                        {client.visits_count === 1 ? 'visita' : 'visitas'}
                                        {client.no_shows_count > 0 ? ` · no fue ${client.no_shows_count}×` : ''}
                                        {client.last_visit_at ? ` · última ${dateTime(client.last_visit_at)}` : ''}
                                    </p>
                                </div>
                                <Button size="sm" href={`/salon/clients/${client.id}`}>
                                    <Users className="size-4" aria-hidden />
                                    Ver ficha
                                </Button>
                            </li>
                        ))}
                    </ul>
                </Card>
            )}
        </AppLayout>
    );
}
