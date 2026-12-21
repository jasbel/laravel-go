import { Link } from '@inertiajs/react';
import { ChevronRight, SlidersHorizontal, Wallet } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, EmptyState, PageHeader } from '@/components/ui';
import type { CashLink } from '@/types';

type Props = { registers: CashLink[]; owner: boolean };

export default function Index({ registers, owner }: Props) {
    return (
        <AppLayout title="Cajas">
            <PageHeader
                title="Cajas"
                description="Elige la caja del negocio que vas a revisar o cerrar."
                actions={
                    owner && (
                        <Button href="/cashregisters">
                            <SlidersHorizontal className="size-4" aria-hidden />
                            Módulos de caja
                        </Button>
                    )
                }
            />

            <Card>
                {registers.length === 0 ? (
                    <EmptyState
                        title="No hay cajas prendidas"
                        hint={
                            owner
                                ? 'Prende la caja de un negocio en Módulos de caja.'
                                : 'Pídele al administrador que prenda la caja de tu negocio.'
                        }
                    />
                ) : (
                    <ul className="divide-y divide-ink/10">
                        {registers.map((register) => (
                            <li key={register.id}>
                                <Link
                                    href={register.href}
                                    className="flex items-center justify-between gap-3 py-3 transition-opacity hover:opacity-70"
                                >
                                    <span className="flex items-center gap-3 font-semibold">
                                        <Wallet className="size-4 text-ink-soft" aria-hidden />
                                        {register.name}
                                    </span>
                                    <ChevronRight className="size-4 text-ink-soft" aria-hidden />
                                </Link>
                            </li>
                        ))}
                    </ul>
                )}
            </Card>
        </AppLayout>
    );
}
