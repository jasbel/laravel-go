import { Link } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, EmptyState, List, PageHeader, Tabs, type Column } from '@/components/ui';
import { agreementStatus, dateTime, money } from '@/lib/format';
import type { PriceAgreement } from '@/types';

type Props = {
    agreements: PriceAgreement[];
    status: string;
    pendingCount: number;
};

export default function Index({ agreements, status, pendingCount }: Props) {
    const columns: Column<PriceAgreement>[] = [
        {
            label: 'Acuerdo',
            slot: 'title',
            cell: (item) => (
                <>
                    <Link
                        href={`/perfumes/agreements/${item.id}`}
                        className="font-semibold text-thread-dark underline-offset-4 hover:underline"
                    >
                        {item.code}
                    </Link>
                    <span className="block text-xs text-ink-soft">
                        {(item.items ?? []).map((line) => `${line.quantity}× ${line.product_name}`).join(', ') ||
                            'Ajuste de pedido'}
                    </span>
                </>
            ),
        },
        {
            label: 'Cliente',
            cell: (item) => (
                <>
                    {item.customer_name || 'Sin nombre'}
                    {item.customer_phone && <span className="text-ink-soft"> · {item.customer_phone}</span>}
                </>
            ),
        },
        {
            label: 'Precio',
            slot: 'amount',
            className: 'tabular-nums',
            cell: (item) => {
                const target = item.agreed_total ?? item.proposed_total ?? item.original_total;
                const cost = item.cost_total ? Number(item.cost_total) : null;
                const profit = cost !== null ? Number(target) - cost : null;

                return (
                    <span>
                        {money(target)}
                        <span className="block text-xs font-normal text-ink-soft">
                            <span className="line-through">{money(item.original_total)}</span>
                            {profit !== null && (
                                <span className={profit >= 0 ? ' text-moss' : ' text-thread-dark'}>
                                    {' '}
                                    · gan. {money(profit)}
                                </span>
                            )}
                        </span>
                    </span>
                );
            },
        },
        {
            label: 'Estado',
            slot: 'badge',
            cell: (item) => (
                <span className="flex flex-wrap justify-end gap-1">
                    <Badge tone={agreementStatus[item.status].tone}>{agreementStatus[item.status].label}</Badge>
                    {item.auto_approved && <Badge tone="moss">Auto</Badge>}
                </span>
            ),
        },
        {
            label: 'Fecha',
            slot: 'none',
            className: 'text-xs text-ink-soft',
            cell: (item) => dateTime(item.created_at),
        },
        {
            label: '',
            slot: 'actions',
            className: 'text-right',
            cell: (item) => (
                <Button
                    href={`/perfumes/agreements/${item.id}`}
                    size="sm"
                    variant={item.status === 'pending' ? 'primary' : 'secondary'}
                >
                    {item.status === 'pending' ? 'Responder' : 'Ver'}
                </Button>
            ),
        },
    ];

    return (
        <AppLayout title="Acuerdos y rebajas">
            <PageHeader
                title="Acuerdos de precio"
                description="Revisa propuestas de clientes o genera enlaces con rebaja acordada para enviar por WhatsApp."
                actions={
                    <Button href="/perfumes/agreements/create" variant="primary">
                        <Plus className="size-4" aria-hidden />
                        Nuevo acuerdo
                    </Button>
                }
            />

            <Tabs
                label="Filtrar acuerdos"
                items={[
                    { href: '/perfumes/agreements', label: 'Todos', active: status === '' },
                    {
                        href: '/perfumes/agreements?status=pending',
                        label: pendingCount > 0 ? `Por revisar (${pendingCount})` : 'Por revisar',
                        active: status === 'pending',
                    },
                    { href: '/perfumes/agreements?status=active', label: 'Activos', active: status === 'active' },
                    { href: '/perfumes/agreements?status=redeemed', label: 'Canjeados', active: status === 'redeemed' },
                    { href: '/perfumes/agreements?status=closed', label: 'Cerrados', active: status === 'closed' },
                ]}
            />

            {agreements.length === 0 ? (
                <div className="border border-dashed border-ink/30 bg-paper">
                    <EmptyState
                        title="No hay acuerdos en esta vista"
                        hint="Crea un acuerdo directo cuando negocies una rebaja por WhatsApp o en persona."
                    >
                        <Button href="/perfumes/agreements/create" variant="primary" className="mt-3">
                            Crear acuerdo
                        </Button>
                    </EmptyState>
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={agreements} columns={columns} itemKey={(item) => item.id} />
                </div>
            )}
        </AppLayout>
    );
}
