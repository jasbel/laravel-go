import { useEffect, useState, type ComponentType, type ReactNode } from 'react';
import { Form, Head, Link, usePage } from '@inertiajs/react';
import {
    BadgePercent,
    BadgeCheck,
    Banknote,
    Landmark,
    BookOpen,
    CalendarDays,
    ClipboardList,
    FileUp,
    History,
    Coins,
    HandCoins,
    LayoutDashboard,
    LogOut,
    MapPin,
    MoreHorizontal,
    Package,
    QrCode,
    Receipt,
    Scissors,
    ShieldCheck,
    ShoppingBag,
    SlidersHorizontal,
    Sparkles,
    Spool,
    Store,
    Tag,
    ToggleRight,
    Users,
    Wallet,
    X,
    Gift,
    Shirt,
    Bell,
} from 'lucide-react';

type Destination = { href: string; label: string; icon: ComponentType<{ className?: string }> };

const apparelDaily: Destination[] = [
    { href: '/', label: 'Panel', icon: LayoutDashboard },
    { href: '/orders', label: 'Pedidos', icon: ShoppingBag },
    { href: '/products', label: 'Productos', icon: Package },
    { href: '/debts', label: 'Deudas', icon: HandCoins },
    { href: '/payments?status=review', label: 'Verificar', icon: ShieldCheck },
];

const apparelSetup: Destination[] = [
    { href: '/products?section=toys', label: 'Juguetes', icon: Sparkles },
    { href: '/products?section=bazar', label: 'Bazar USA', icon: Store },
    { href: '/catalogs', label: 'Catálogo', icon: BookOpen },
    { href: '/categories', label: 'Categorías', icon: Tag },
    { href: '/pricerules', label: 'Precios', icon: Coins },
    { href: '/customerprices', label: 'Mayoristas', icon: Users },
    { href: '/deliveryoptions', label: 'Entregas', icon: MapPin },
    { href: '/paymentmethods', label: 'Formas de pago', icon: QrCode },
    { href: '/settings', label: 'Ajustes', icon: SlidersHorizontal },
];

const bazarDaily: Destination[] = [
    { href: '/products?section=bazar', label: 'Bazar USA', icon: Store },
    { href: '/categories', label: 'Categorías', icon: Tag },
    { href: '/catalogs', label: 'Catálogo', icon: BookOpen },
    { href: '/orders', label: 'Pedidos', icon: ShoppingBag },
];

const toysDaily: Destination[] = [
    { href: '/products?section=toys', label: 'Juguetes', icon: Sparkles },
    { href: '/categories', label: 'Categorías', icon: Tag },
    { href: '/catalogs', label: 'Catálogo', icon: BookOpen },
    { href: '/orders', label: 'Pedidos', icon: ShoppingBag },
];

const perfumesDaily: Destination[] = [
    { href: '/perfumes', label: 'Panel', icon: LayoutDashboard },
    { href: '/perfumes/orders', label: 'Pedidos', icon: ShoppingBag },
    { href: '/perfumes/products', label: 'Perfumes', icon: Sparkles },
    { href: '/perfumes/agreements', label: 'Acuerdos', icon: BadgePercent },
];

const perfumesSetup: Destination[] = [
    { href: '/perfumes/categories', label: 'Categorías', icon: Tag },
    { href: '/perfumes/settings', label: 'Ajustes y entregas', icon: SlidersHorizontal },
];

const salonDaily: Destination[] = [
    { href: '/salon', label: 'Panel', icon: LayoutDashboard },
    { href: '/salon/walkins', label: 'Registro', icon: ClipboardList },
    { href: '/salon/agenda', label: 'Agenda', icon: CalendarDays },
    { href: '/salon/products', label: 'Inventario', icon: Package },
    { href: '/salon/balance', label: 'Caja', icon: Wallet },
    { href: '/salon/expenses', label: 'Egresos', icon: Receipt },
];

const salonSetup: Destination[] = [
    { href: '/salon/notices', label: 'Avisos', icon: Bell },
    { href: '/salon/packages', label: 'Paquetes', icon: Gift },
    { href: '/salon/rentals', label: 'Alquiler', icon: Shirt },
    { href: '/salon/commissions', label: 'Comisiones', icon: HandCoins },
    { href: '/salon/clients', label: 'Clientas', icon: Users },
    { href: '/salon/corrections', label: 'Correcciones', icon: History },
    { href: '/salon/imports', label: 'Importar', icon: FileUp },
    { href: '/salon/services', label: 'Servicios', icon: Scissors },
    { href: '/salon/stylists', label: 'Especialistas', icon: Users },
    { href: '/salon/settings', label: 'Ajustes', icon: SlidersHorizontal },
];

function matches(href: string, currentUrl: string): boolean {
    const [target, targetQuery] = href.split('?');
    const [path, currentQuery] = currentUrl.split('?');

    if (target === '/' || target === '/perfumes' || target === '/salon') {
        return path === target;
    }

    if (targetQuery) {
        const wanted = new URLSearchParams(targetQuery);
        const actual = new URLSearchParams(currentQuery ?? '');
        if (path === target) {
            for (const [key, value] of wanted.entries()) {
                if (actual.get(key) !== value) {
                    return false;
                }
            }

            return true;
        }

        return false;
    }

    if (target === '/products' && path === '/products') {
        const section = new URLSearchParams(currentQuery ?? '').get('section');

        return !section || section === 'apparel';
    }

    return path === target || path.startsWith(`${target}/`);
}

function Count({ value, className = 'ml-auto' }: { value: number; className?: string }) {
    if (value === 0) {
        return null;
    }

    return (
        <span
            className={`${className} min-w-5 rounded-full bg-thread px-1.5 text-center text-[11px] leading-5 font-bold text-paper`}
        >
            {value > 99 ? '99+' : value}
        </span>
    );
}

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { url, props, flash } = usePage();
    const user = props.auth.user;
    const path = url.split('?')[0];
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;
    const [menu, setMenu] = useState(false);

    const scope = user?.admin_scope ?? 'all';
    // Por el dominio propio del salón no se ofrece el resto del panel.
    const salonHost = props.salonHost ?? false;
    const canSwitch = scope === 'all' && !salonHost;
    const inPerfumes = scope === 'perfumes' || path === '/perfumes' || path.startsWith('/perfumes/');
    const cashier = scope === 'salon_cashier';
    const inSalon = salonHost || scope === 'salon' || cashier || path === '/salon' || path.startsWith('/salon/');
    const bazarOnly = scope === 'bazar';
    const toysOnly = scope === 'toys';

    // Cada caja es un módulo que el administrador prende o apaga: el menú solo
    // la ofrece donde está prendida.
    const cash = props.cash ?? [];
    const salonCash = cash.some((register) => register.section === 'salon');
    const perfumesCash = cash.find((register) => register.section === 'perfumes');
    const storeCash = cash.some((register) => register.section !== 'salon' && register.section !== 'perfumes');
    const cashHub: Destination = { href: '/cash', label: 'Cajas', icon: Wallet };

    const daily = inSalon
        ? salonDaily.filter(
              (destination) =>
                  (salonCash || destination.href !== '/salon/balance') && (!cashier || destination.href !== '/salon'),
          )
        : inPerfumes
          ? perfumesDaily
          : bazarOnly
            ? bazarDaily
            : toysOnly
              ? toysDaily
              : apparelDaily;
    const setup = inSalon
        ? salonSetup.filter(
              (destination) =>
                  !cashier ||
                  ['/salon/notices', '/salon/clients', '/salon/packages', '/salon/rentals'].includes(destination.href),
          )
        : inPerfumes
          ? [...perfumesSetup, ...(perfumesCash ? [{ ...cashHub, href: perfumesCash.href, label: 'Caja' }] : [])]
          : [
                ...(bazarOnly || toysOnly ? [] : apparelSetup),
                ...(storeCash ? [cashHub] : []),
                ...(canSwitch
                    ? [
                          { href: '/bank/qrs', label: 'QR generados', icon: QrCode },
                          { href: '/bank/payments', label: 'QR cobrados', icon: Banknote },
                          { href: '/bank/movements', label: 'Movimientos', icon: Landmark },
                          { href: '/shops', label: 'Marcas', icon: BadgeCheck },
                          { href: '/cashregisters', label: 'Módulos de caja', icon: ToggleRight },
                      ]
                    : []),
            ];
    const nav = [...daily, ...setup];
    const notices = inSalon ? (props.salonNotices ?? 0) : 0;
    const inSetup = setup.some((destination) => matches(destination.href, url));
    const brandName = inSalon
        ? 'Salón'
        : inPerfumes
          ? 'Perfumería'
          : bazarOnly
            ? 'Bazar USA'
            : toysOnly
              ? 'Juguetes'
              : 'Hilo';
    const BrandIcon = inSalon ? Scissors : inPerfumes || toysOnly ? Sparkles : bazarOnly ? Store : Spool;

    useEffect(() => {
        if (!menu) {
            return;
        }

        const close = (event: KeyboardEvent) => event.key === 'Escape' && setMenu(false);
        document.addEventListener('keydown', close);

        return () => document.removeEventListener('keydown', close);
    }, [menu]);

    return (
        <div className="grain flex min-h-screen flex-col md:flex-row">
            <Head title={`${title} · ${brandName}`} />

            <aside className="relative z-10 hidden w-60 shrink-0 flex-col bg-denim text-paper md:flex">
                <div className="flex items-center gap-3 border-b border-paper/10 px-5 py-5">
                    <span className="flex size-9 items-center justify-center rounded-full border border-paper/30">
                        <BrandIcon className="size-4" aria-hidden />
                    </span>
                    <span>
                        <span className="block font-display text-xl font-bold leading-none">{brandName}</span>
                        <span className="block text-[11px] tracking-[0.2em] text-paper/60 uppercase">Backoffice</span>
                    </span>
                </div>

                {canSwitch && (
                    <div className="grid grid-cols-3 gap-1 border-b border-paper/10 px-3 py-2.5 text-xs font-semibold">
                        <Link
                            href="/"
                            className={`flex items-center justify-center gap-1.5 px-2 py-1.5 transition-colors ${
                                !inPerfumes && !inSalon
                                    ? 'bg-paper text-denim'
                                    : 'text-paper/70 hover:bg-paper/10 hover:text-paper'
                            }`}
                        >
                            <Spool className="size-3.5" aria-hidden />
                            Hilo
                        </Link>
                        <Link
                            href="/perfumes"
                            className={`flex items-center justify-center gap-1.5 px-2 py-1.5 transition-colors ${
                                inPerfumes ? 'bg-paper text-denim' : 'text-paper/70 hover:bg-paper/10 hover:text-paper'
                            }`}
                        >
                            <Sparkles className="size-3.5" aria-hidden />
                            Perfumes
                        </Link>
                        <Link
                            href="/salon"
                            className={`flex items-center justify-center gap-1.5 px-2 py-1.5 transition-colors ${
                                inSalon ? 'bg-paper text-denim' : 'text-paper/70 hover:bg-paper/10 hover:text-paper'
                            }`}
                        >
                            <Scissors className="size-3.5" aria-hidden />
                            Salón
                        </Link>
                    </div>
                )}

                <nav className="flex-1 space-y-1 px-3 py-5">
                    {nav.map(({ href, label, icon: Icon }) => {
                        const active = matches(href, url);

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
                                {href === '/salon/notices' && <Count value={notices} />}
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

            <header className="sticky top-0 z-20 flex items-center gap-3 bg-denim px-4 py-3 text-paper md:hidden">
                <BrandIcon className="size-5 shrink-0" aria-hidden />
                <span className="min-w-0 flex-1 truncate font-display text-lg font-bold leading-none">{title}</span>
                <span className="shrink-0 text-[11px] tracking-[0.18em] text-paper/50 uppercase">{brandName}</span>
            </header>

            <main className="relative z-10 min-w-0 flex-1 px-4 pt-5 pb-28 md:px-8 md:py-8">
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

            {menu && (
                <div className="fixed inset-0 z-30 md:hidden">
                    <button
                        type="button"
                        aria-label="Cerrar el menú"
                        onClick={() => setMenu(false)}
                        className="absolute inset-0 bg-denim-deep/60"
                    />
                    <div
                        role="dialog"
                        aria-modal="true"
                        aria-label="Más secciones"
                        className="absolute inset-x-0 bottom-0 max-h-[85vh] overflow-y-auto border-t border-ink/15 bg-paper pb-[env(safe-area-inset-bottom)]"
                    >
                        <div className="flex items-center justify-between gap-3 border-b border-ink/15 px-4 py-3">
                            <span className="font-display text-lg font-bold">Más secciones</span>
                            <button
                                type="button"
                                onClick={() => setMenu(false)}
                                aria-label="Cerrar el menú"
                                className="flex size-11 items-center justify-center text-ink-soft"
                            >
                                <X className="size-5" aria-hidden />
                            </button>
                        </div>

                        {canSwitch && (
                            <div className="grid grid-cols-1 gap-2 border-b border-ink/15 p-3 sm:grid-cols-3">
                                <Link
                                    href="/"
                                    onClick={() => setMenu(false)}
                                    className={`flex min-h-11 items-center justify-center gap-2 border text-sm font-semibold ${
                                        !inPerfumes && !inSalon
                                            ? 'border-denim bg-denim text-paper'
                                            : 'border-ink/20 text-ink'
                                    }`}
                                >
                                    <Spool className="size-4" aria-hidden />
                                    Hilo (Ropa)
                                </Link>
                                <Link
                                    href="/perfumes"
                                    onClick={() => setMenu(false)}
                                    className={`flex min-h-11 items-center justify-center gap-2 border text-sm font-semibold ${
                                        inPerfumes ? 'border-denim bg-denim text-paper' : 'border-ink/20 text-ink'
                                    }`}
                                >
                                    <Sparkles className="size-4" aria-hidden />
                                    Perfumería
                                </Link>
                                <Link
                                    href="/salon"
                                    onClick={() => setMenu(false)}
                                    className={`flex min-h-11 items-center justify-center gap-2 border text-sm font-semibold ${
                                        inSalon ? 'border-denim bg-denim text-paper' : 'border-ink/20 text-ink'
                                    }`}
                                >
                                    <Scissors className="size-4" aria-hidden />
                                    Salón de belleza
                                </Link>
                            </div>
                        )}

                        <nav className="p-2">
                            {setup.map(({ href, label, icon: Icon }) => {
                                const active = matches(href, url);

                                return (
                                    <Link
                                        key={href}
                                        href={href}
                                        onClick={() => setMenu(false)}
                                        aria-current={active ? 'page' : undefined}
                                        className={`flex items-center gap-3 px-3 py-3.5 font-semibold ${
                                            active ? 'bg-linen text-thread-dark' : 'text-ink'
                                        }`}
                                    >
                                        <Icon className="size-5 shrink-0 text-ink-soft" aria-hidden />
                                        {label}
                                        {href === '/salon/notices' && <Count value={notices} />}
                                    </Link>
                                );
                            })}
                        </nav>

                        <div className="flex items-center justify-between gap-3 border-t border-ink/15 px-4 py-4">
                            {user && (
                                <span className="min-w-0">
                                    <span className="block truncate text-sm font-semibold">{user.name}</span>
                                    <span className="block truncate text-xs text-ink-soft">{user.email}</span>
                                </span>
                            )}
                            <Form action="/logout" method="post">
                                {({ processing }) => (
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="flex min-h-11 items-center gap-2 border border-ink/25 px-4 text-sm font-semibold text-ink"
                                    >
                                        <LogOut className="size-4" aria-hidden />
                                        Salir
                                    </button>
                                )}
                            </Form>
                        </div>
                    </div>
                </div>
            )}

            <nav
                aria-label="Navegación principal"
                className="fixed inset-x-0 bottom-0 z-20 grid border-t border-paper/10 bg-denim pb-[env(safe-area-inset-bottom)] text-paper md:hidden"
                style={{ gridTemplateColumns: `repeat(${daily.length + 1}, minmax(0, 1fr))` }}
            >
                {daily.map(({ href, label, icon: Icon }) => {
                    const active = matches(href, url);

                    return (
                        <Link
                            key={href}
                            href={href}
                            onClick={() => setMenu(false)}
                            aria-current={active ? 'page' : undefined}
                            className={`flex flex-col items-center gap-1 py-2.5 text-[10px] font-semibold ${
                                active ? 'text-paper' : 'text-paper/55'
                            }`}
                        >
                            <Icon className="size-5" aria-hidden />
                            {label}
                            <span
                                className={`block h-0.5 w-6 ${active ? 'bg-thread' : 'bg-transparent'}`}
                                aria-hidden
                            />
                        </Link>
                    );
                })}

                <button
                    type="button"
                    onClick={() => setMenu(true)}
                    aria-expanded={menu}
                    className={`flex flex-col items-center gap-1 py-2.5 text-[10px] font-semibold ${
                        inSetup || menu ? 'text-paper' : 'text-paper/55'
                    }`}
                >
                    <span className="relative">
                        <MoreHorizontal className="size-5" aria-hidden />
                        {notices > 0 && <Count value={notices} className="absolute -top-1.5 left-4" />}
                    </span>
                    Más
                    <span
                        className={`block h-0.5 w-6 ${inSetup && !menu ? 'bg-thread' : 'bg-transparent'}`}
                        aria-hidden
                    />
                </button>
            </nav>
        </div>
    );
}
