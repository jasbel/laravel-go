import type { ReactNode } from 'react';
import { Form, Head, Link, usePage } from '@inertiajs/react';
import {
    Coins,
    LayoutDashboard,
    LogOut,
    Package,
    QrCode,
    ShieldCheck,
    ShoppingBag,
    Spool,
    Tag,
    Users,
} from 'lucide-react';

const nav = [
    { href: '/', label: 'Panel', icon: LayoutDashboard },
    { href: '/products', label: 'Productos', icon: Package },
    { href: '/categories', label: 'Categorías', icon: Tag },
    { href: '/pricerules', label: 'Precios', icon: Coins },
    { href: '/customerprices', label: 'Mayoristas', icon: Users },
    { href: '/orders', label: 'Pedidos', icon: ShoppingBag },
    { href: '/payments?status=review', label: 'Verificaciones', icon: ShieldCheck },
    { href: '/paymentmethods', label: 'Formas de pago', icon: QrCode },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { url, props } = usePage();
    const user = props.auth.user;
    const path = url.split('?')[0];
    const toast = props.flash?.toast;

    return (
        <div className="grain flex min-h-screen flex-col md:flex-row">
            <Head title={`${title} · Hilo`} />

            <aside className="relative z-10 hidden w-60 shrink-0 flex-col bg-denim text-paper md:flex">
                <div className="flex items-center gap-3 border-b border-paper/10 px-5 py-5">
                    <span className="flex size-9 items-center justify-center rounded-full border border-paper/30">
                        <Spool className="size-4" aria-hidden />
                    </span>
                    <span>
                        <span className="block font-display text-xl font-bold leading-none">Hilo</span>
                        <span className="block text-[11px] tracking-[0.2em] text-paper/60 uppercase">Backoffice</span>
                    </span>
                </div>

                <nav className="flex-1 space-y-1 px-3 py-5">
                    {nav.map(({ href, label, icon: Icon }) => {
                        const active = href === path;

                        return (
                            <Link
                                key={href}
                                href={href}
                                aria-current={active ? 'page' : undefined}
                                className={`flex items-center gap-3 px-3 py-2 text-sm font-semibold transition-colors ${
                                    active ? 'bg-paper text-denim' : 'text-paper/70 hover:bg-paper/10 hover:text-paper'
                                }`}
                            >
                                <Icon className="size-4" aria-hidden />
                                {label}
                            </Link>
                        );
                    })}
                </nav>

                <div className="flex items-center justify-between gap-3 border-t border-paper/10 px-5 py-4">
                    {user && (
                        <span className="min-w-0">
                            <span className="block truncate text-sm font-semibold">{user.name}</span>
                            <span className="block truncate text-xs text-paper/60">{user.email}</span>
                        </span>
                    )}
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="flex size-9 items-center justify-center border border-paper/20 text-paper/70 transition-colors hover:border-paper/60 hover:text-paper"
                                aria-label="Cerrar sesión"
                                title="Cerrar sesión"
                            >
                                <LogOut className="size-4" aria-hidden />
                            </button>
                        )}
                    </Form>
                </div>
            </aside>

            <header className="sticky top-0 z-20 bg-denim text-paper md:hidden">
                <div className="flex items-center justify-between gap-3 px-4 py-3">
                    <span className="flex items-center gap-2">
                        <Spool className="size-4" aria-hidden />
                        <span className="font-display text-lg font-bold leading-none">Hilo</span>
                    </span>
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="flex size-8 items-center justify-center border border-paper/20 text-paper/70"
                                aria-label="Cerrar sesión"
                            >
                                <LogOut className="size-4" aria-hidden />
                            </button>
                        )}
                    </Form>
                </div>
                <nav className="flex gap-1 overflow-x-auto px-2 pb-2">
                    {nav.map(({ href, label, icon: Icon }) => {
                        const active = href === path;

                        return (
                            <Link
                                key={href}
                                href={href}
                                aria-current={active ? 'page' : undefined}
                                className={`flex shrink-0 items-center gap-1.5 px-2.5 py-1.5 text-xs font-semibold ${
                                    active ? 'bg-paper text-denim' : 'text-paper/70'
                                }`}
                            >
                                <Icon className="size-3.5" aria-hidden />
                                {label}
                            </Link>
                        );
                    })}
                </nav>
            </header>

            <main className="relative z-10 min-w-0 flex-1 px-4 py-6 md:px-8 md:py-8">
                <div className="mx-auto max-w-6xl">
                    {toast && (
                        <div
                            role="status"
                            className="seam mb-6 flex items-center justify-between gap-4 bg-linen px-4 py-3 text-sm font-semibold text-ink"
                        >
                            {toast}
                        </div>
                    )}
                    {children}
                </div>
            </main>
        </div>
    );
}
