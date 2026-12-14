import { useEffect, useState } from 'react';
import { ArrowRight } from 'lucide-react';
import { knownOrders, myOrders, orderStatus } from '../../lib/client';
import { ApiError } from '../../lib/errors';
import { money, paymentLabels } from '../../lib/format';
import type { OrderCard, PaymentStatus } from '../../lib/types';

type Entry = {
    id: number;
    code: string;
    section: 'apparel' | 'perfumes';
    onDelivery: boolean;
    paid: boolean;
    /** Si el pedido ya llegó a las manos del cliente, que es donde termina. */
    delivered: boolean;
    total: string;
    /** Lo que el cliente ya abonó y lo que todavía debe de este pedido. */
    abonado: string;
    balance: string;
    cancelled: boolean;
    payment: PaymentStatus | null;
    placedAt: number;
    /** The secret link of an order this browser placed without an account. */
    token?: string;
    /** An order whose state could not be read, which is all that can be said about it. */
    unknown?: boolean;
};

function entryOf(card: OrderCard): Entry {
    return {
        id: card.id,
        code: card.kind === 'carryover' ? 'Saldo anterior' : card.code,
        section: card.section === 'perfumes' ? 'perfumes' : 'apparel',
        onDelivery: card.payment_mode === 'on_delivery',
        paid: card.status === 'paid',
        delivered: card.delivered_at !== null,
        total: card.total,
        abonado: card.paid,
        balance: card.balance,
        cancelled: card.status === 'cancelled',
        payment: card.payment?.status ?? null,
        placedAt: Date.parse(card.placed_at),
    };
}

/** Lo que falta pagar de un pedido, que es lo que se cobra. */
function owes(entry: Entry): number {
    return entry.cancelled || entry.unknown ? 0 : Number(entry.balance);
}

/**
 * The orders of the customer's account, and those this browser placed on its
 * own. Asking the API is what settles whether there is an account at all: the
 * session is a cookie this code can't read, and a 401 just means «a guest».
 */
async function history(): Promise<{ entries: Entry[]; signedIn: boolean }> {
    let entries: Entry[] = [];
    let signedIn = true;

    try {
        entries = (await myOrders()).orders.map(entryOf);
    } catch (error) {
        if (!(error instanceof ApiError) || error.status !== 401) {
            throw error;
        }
        signedIn = false;
    }

    const mine = new Set(entries.map((entry) => entry.id));

    const guests = await Promise.all(
        knownOrders()
            .filter((saved) => !mine.has(saved.id))
            .map(async (saved): Promise<Entry> => {
                try {
                    const order = await orderStatus(saved.id, saved.token);

                    return { ...entryOf({ ...order, units: 0 }), token: saved.token };
                } catch {
                    return {
                        id: saved.id,
                        code: saved.code,
                        section: 'apparel',
                        onDelivery: false,
                        paid: false,
                        delivered: false,
                        total: '0',
                        abonado: '0',
                        balance: '0',
                        cancelled: false,
                        payment: null,
                        placedAt: saved.at,
                        token: saved.token,
                        unknown: true,
                    };
                }
            }),
    );

    return { entries: [...entries, ...guests].sort((a, b) => b.placedAt - a.placedAt), signedIn };
}

function label(entry: Entry): string {
    if (entry.unknown) {
        return 'No pudimos consultar este pedido';
    }
    // Lo que debe manda sobre lo demás: es por lo que vuelve a esta página.
    if (owes(entry) > 0) {
        if (entry.onDelivery) {
            return `Contra entrega en Cochabamba · ${money(entry.balance)}`;
        }
        return Number(entry.abonado) > 0
            ? `Te falta ${money(entry.balance)} de ${money(entry.total)}`
            : `Falta pagar ${money(entry.total)}`;
    }
    if (entry.delivered) {
        return 'Entregado';
    }
    if (entry.cancelled) {
        return 'Cancelado';
    }

    return paymentLabels[entry.payment ?? 'pending'];
}

function link(entry: Entry): string {
    return entry.token ? `/pago/${entry.id}?token=${encodeURIComponent(entry.token)}` : `/pago/${entry.id}`;
}

export default function OrderHistory() {
    const [entries, setEntries] = useState<Entry[] | null>(null);
    const [signedIn, setSignedIn] = useState(false);

    useEffect(() => {
        let wanted = true;

        history()
            .then((found) => {
                if (wanted) {
                    setEntries(found.entries);
                    setSignedIn(found.signedIn);
                }
            })
            .catch(() => wanted && setEntries([]));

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
                <p className="mt-3 text-ink-soft">
                    {signedIn
                        ? 'Cuando compres, tu pedido aparece en tu cuenta.'
                        : 'Cuando compres, tu pedido aparece en este navegador. Si compraste desde otro teléfono, búscalo con tu número.'}
                </p>
                <div className="mt-8 flex flex-wrap justify-center gap-3">
                    <a href="/productos" className="btn btn-primary w-full sm:w-auto">
                        Ver la tienda
                    </a>
                    {!signedIn && (
                        <a href="/pedidos/buscar" className="btn btn-secondary w-full sm:w-auto">
                            Buscar mi pedido
                        </a>
                    )}
                </div>
            </div>
        );
    }

    // Lo que debe en total, sumando los pedidos de su cuenta y los de este
    // navegador: es lo primero que el cliente quiere saber al entrar.
    const owing = entries.filter((entry) => owes(entry) > 0).length;
    const debt = entries.reduce((total, entry) => total + owes(entry), 0);

    return (
        <div className="mx-auto max-w-3xl px-6 py-12">
            <h1 className="font-display text-4xl font-extrabold tracking-tight">Mis pedidos</h1>
            {debt > 0 && (
                <div className="mt-5 border border-ochre/40 bg-ochre/8 p-4 sm:p-5">
                    <p className="text-xs font-semibold tracking-wider text-ink-soft uppercase">Tu saldo</p>
                    <p className="font-display text-3xl font-extrabold tracking-tight tabular-nums">{money(debt)}</p>
                    <p className="mt-1 text-sm text-ink-soft">
                        En {owing === 1 ? 'un pedido' : `${owing} pedidos`}. Abónalo de una vez o por partes, desde cada
                        pedido.
                    </p>
                </div>
            )}
            {!signedIn && (
                <p className="mt-3 text-sm text-ink-soft">
                    Estos son los pedidos de este navegador. ¿Falta alguno?{' '}
                    <a href="/pedidos/buscar" className="font-semibold underline underline-offset-4 hover:text-thread-dark">
                        Búscalo con tu número
                    </a>
                    .
                </p>
            )}
            <ul className="mt-6 divide-y divide-ink/15 border-y border-ink/15">
                {entries.map((entry) => (
                    <li key={entry.id} className="flex flex-wrap items-center gap-4 py-4">
                        <div className="min-w-0 flex-1">
                            <p className="flex flex-wrap items-center gap-2 font-display text-lg font-semibold">
                                <span>{entry.code}</span>
                                {entry.section === 'perfumes' && (
                                    <span className="tag border-thread/40 bg-thread/10 text-thread-dark">Perfumes</span>
                                )}
                            </p>
                            <p className="text-sm text-ink-soft">
                                {label(entry)}
                                {entry.paid && ` · ${money(entry.total)}`}
                            </p>
                        </div>
                        <a
                            href={link(entry)}
                            className={`btn px-4 py-2 ${owes(entry) > 0 && !entry.onDelivery ? 'btn-primary' : 'btn-secondary'}`}
                        >
                            {owes(entry) > 0 && !entry.onDelivery ? 'Abonar' : 'Ver pedido'}
                            <ArrowRight className="size-4" aria-hidden />
                        </a>
                    </li>
                ))}
            </ul>
        </div>
    );
}
