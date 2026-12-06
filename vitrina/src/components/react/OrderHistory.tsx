import { useEffect, useState } from 'react';
import { ArrowRight } from 'lucide-react';
import { knownOrders, orderStatus, type SavedOrder } from '../../lib/client';
import { money, paymentLabels } from '../../lib/format';
import type { Order } from '../../lib/types';

type Entry = { saved: SavedOrder; order?: Order };

/** The orders this browser placed, through the secret link each one was given. */
export default function OrderHistory() {
    const [entries, setEntries] = useState<Entry[] | null>(null);

    useEffect(() => {
        let wanted = true;

        Promise.all(
            knownOrders().map(async (saved) => {
                try {
                    return { saved, order: await orderStatus(saved.id, saved.token) };
                } catch {
                    return { saved };
                }
            }),
        ).then((found) => wanted && setEntries(found));

        return () => {
            wanted = false;
        };
    }, []);

    if (entries === null) {
        return <p className="px-6 py-24 text-center text-ink-soft">Buscando tus pedidos…</p>;
    }

    if (entries.length === 0) {
        return (
            <div className="mx-auto max-w-xl px-6 py-24 text-center">
                <h1 className="font-display text-4xl font-extrabold tracking-tight">Aún no tienes pedidos aquí</h1>
                <p className="mt-3 text-ink-soft">Cuando compres, tu pedido aparece en este navegador.</p>
                <a href="/productos" className="btn btn-primary mt-8">
                    Ver la tienda
                </a>
            </div>
        );
    }

    return (
        <div className="mx-auto max-w-3xl px-6 py-12">
            <h1 className="font-display text-4xl font-extrabold tracking-tight">Mis pedidos</h1>
            <ul className="mt-6 divide-y divide-ink/15 border-y border-ink/15">
                {entries.map(({ saved, order }) => (
                    <li key={saved.id} className="flex flex-wrap items-center gap-4 py-4">
                        <div className="min-w-0 flex-1">
                            <p className="font-display text-lg font-semibold">{saved.code}</p>
                            <p className="text-sm text-ink-soft">
                                {order ? paymentLabels[order.payment?.status ?? 'pending'] : 'No pudimos consultar este pedido'}
                                {order?.status === 'paid' && ` · ${money(order.total)}`}
                            </p>
                        </div>
                        <a href={`/pago/${saved.id}?token=${encodeURIComponent(saved.token)}`} className="btn btn-secondary px-4 py-2">
                            {order?.status === 'paid' ? 'Ver pedido' : 'Pagar o ver estado'}
                            <ArrowRight className="size-4" aria-hidden />
                        </a>
                    </li>
                ))}
            </ul>
        </div>
    );
}
