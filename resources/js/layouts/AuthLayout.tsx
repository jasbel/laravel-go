import type { ReactNode } from 'react';
import { Head, usePage } from '@inertiajs/react';
import { Scissors, Spool } from 'lucide-react';

export default function AuthLayout({ children }: { children: ReactNode }) {
    const salon = usePage().props.salonHost ?? false;
    const brand = salon ? 'Salón' : 'Hilo';
    const Icon = salon ? Scissors : Spool;

    return (
        <div className="grain flex min-h-screen items-center justify-center bg-denim px-4 text-paper">
            <Head title={`Entrar · ${brand}`} />

            <div className="grain relative z-10 w-full max-w-sm border border-paper/20 bg-paper p-8 text-ink shadow-2xl shadow-denim-deep">
                <div className="mb-6 flex items-center gap-3">
                    <span className="flex size-10 items-center justify-center rounded-full bg-thread text-paper">
                        <Icon className="size-5" aria-hidden />
                    </span>
                    <span>
                        <span className="block font-display text-2xl font-bold leading-none">{brand}</span>
                        <span className="block text-[11px] tracking-[0.2em] text-ink-soft uppercase">Backoffice</span>
                    </span>
                </div>
                {children}
            </div>
        </div>
    );
}
