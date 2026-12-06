import type { ReactNode } from 'react';
import { Head } from '@inertiajs/react';
import { Spool } from 'lucide-react';

export default function AuthLayout({ children }: { children: ReactNode }) {
    return (
        <div className="grain flex min-h-screen items-center justify-center bg-denim px-4 text-paper">
            <Head title="Entrar · Hilo" />

            <div className="grain relative z-10 w-full max-w-sm border border-paper/20 bg-paper p-8 text-ink shadow-2xl shadow-denim-deep">
                <div className="mb-6 flex items-center gap-3">
                    <span className="flex size-10 items-center justify-center rounded-full bg-thread text-paper">
                        <Spool className="size-5" aria-hidden />
                    </span>
                    <span>
                        <span className="block font-display text-2xl font-bold leading-none">Hilo</span>
                        <span className="block text-[11px] tracking-[0.2em] text-ink-soft uppercase">Backoffice</span>
                    </span>
                </div>
                {children}
            </div>
        </div>
    );
}
