import type {
    ButtonHTMLAttributes,
    InputHTMLAttributes,
    Key,
    ReactNode,
    SelectHTMLAttributes,
    TextareaHTMLAttributes,
} from 'react';
import { Link } from '@inertiajs/react';

import type { Tone } from '@/lib/format';

const tones: Record<Tone, string> = {
    thread: 'bg-thread/10 text-thread-dark border-thread/50',
    moss: 'bg-moss/10 text-moss border-moss/50',
    ochre: 'bg-ochre/10 text-ochre border-ochre/50',
    ink: 'bg-ink/5 text-ink-soft border-ink/25',
    denim: 'bg-denim/8 text-denim border-denim/30',
};

export function Badge({ tone = 'ink', children }: { tone?: Tone; children: ReactNode }) {
    return <span className={`tag rounded-sm ${tones[tone]}`}>{children}</span>;
}

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
    size?: 'sm' | 'md';
    /** Renders the button as a client-side link instead. */
    href?: string;
};

const buttonVariants = {
    primary: 'border-transparent bg-thread text-paper hover:bg-thread-dark',
    secondary: 'border-ink/25 text-ink hover:border-ink hover:bg-linen',
    ghost: 'border-transparent text-ink-soft hover:bg-linen hover:text-ink',
    danger: 'border-thread/50 text-thread-dark hover:bg-thread hover:text-paper',
};

export function Button({
    variant = 'secondary',
    size = 'md',
    className = '',
    type = 'button',
    href,
    ...props
}: ButtonProps) {
    // En el celular todo se toca con el pulgar, así que el botón nunca baja de
    // los 44 px que se aciertan sin apuntar; en el escritorio vuelve a ser fino.
    const classes = `inline-flex items-center justify-center gap-2 border font-semibold transition-colors duration-150 disabled:cursor-not-allowed disabled:opacity-50 ${
        size === 'sm'
            ? 'min-h-9 px-3 py-1.5 text-xs md:min-h-0 md:py-1'
            : 'min-h-11 px-4 py-2.5 text-sm md:min-h-0 md:py-2'
    } ${buttonVariants[variant]} ${className}`;

    if (href) {
        // Un destino de otro dominio, como el chat de WhatsApp de un cliente,
        // no es una visita de Inertia: sale del backoffice, en otra pestaña.
        if (/^https?:\/\//.test(href)) {
            return (
                <a href={href} target="_blank" rel="noreferrer" className={classes}>
                    {props.children}
                </a>
            );
        }

        return (
            <Link href={href} className={classes}>
                {props.children}
            </Link>
        );
    }

    return <button type={type} className={classes} {...props} />;
}

/** Asks before a form does something that can't be undone; returning false from onBefore cancels it. */
export function useConfirm(message: string) {
    return () => window.confirm(message);
}

type FieldProps = { label: string; error?: string; hint?: string; className?: string; children: ReactNode };

export function Field({ label, error, hint, className = '', children }: FieldProps) {
    return (
        <label className={`block ${className}`}>
            <span className="mb-1.5 block text-sm font-semibold text-ink">{label}</span>
            {children}
            {error ? (
                <span className="mt-1 block text-xs font-semibold text-thread-dark">{error}</span>
            ) : hint ? (
                <span className="mt-1 block text-xs text-ink-soft">{hint}</span>
            ) : null}
        </label>
    );
}

// El texto de 16 px es lo que evita que el navegador del celular haga zoom al
// enfocar un campo y deje la pantalla descuadrada.
const control =
    'w-full border border-ink/20 bg-paper px-3 py-2.5 text-base text-ink outline-none transition placeholder:text-ink-soft/60 focus:border-thread focus:ring-2 focus:ring-thread/20 md:py-2 md:text-sm';

export function Input({ className = '', ...props }: InputHTMLAttributes<HTMLInputElement>) {
    return <input className={`${control} ${className}`} {...props} />;
}

export function Textarea({ className = '', ...props }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
    return <textarea className={`${control} resize-y ${className}`} {...props} />;
}

export function Select({ className = '', ...props }: SelectHTMLAttributes<HTMLSelectElement>) {
    return <select className={`${control} ${className}`} {...props} />;
}

export function Card({
    title,
    children,
    actions,
    className = '',
}: {
    title?: string;
    children: ReactNode;
    actions?: ReactNode;
    className?: string;
}) {
    return (
        <section className={`border border-ink/15 bg-paper ${className}`}>
            {title && (
                <header className="flex items-center justify-between gap-4 border-b border-ink/15 px-4 py-3 md:px-5">
                    <h2 className="font-display text-lg font-semibold">{title}</h2>
                    {actions}
                </header>
            )}
            <div className="p-4 md:p-5">{children}</div>
        </section>
    );
}

export function PageHeader({
    title,
    description,
    actions,
}: {
    title: string;
    description?: string;
    actions?: ReactNode;
}) {
    return (
        <div className="mb-5 flex flex-wrap items-end justify-between gap-4 md:mb-6">
            <div>
                <h1 className="font-display text-2xl font-bold tracking-tight md:text-3xl">{title}</h1>
                {description && <p className="mt-1 max-w-2xl text-sm text-ink-soft">{description}</p>}
            </div>
            {/* Las acciones de la cabecera son las que más se usan: en el celular
                ocupan todo el ancho antes que apretarse en una esquina. */}
            {actions && <div className="flex w-full flex-wrap gap-2 *:flex-1 sm:w-auto sm:*:flex-none">{actions}</div>}
        </div>
    );
}

export function Stat({ label, value, to }: { label: string; value: ReactNode; to?: string }) {
    const body = (
        <>
            <span className="block text-xs font-semibold tracking-wider text-ink-soft uppercase">{label}</span>
            <span className="mt-1 block font-display text-2xl font-bold tabular-nums md:text-3xl">{value}</span>
        </>
    );

    return (
        <div className="seam pt-4">
            {to ? (
                <Link href={to} className="block transition-opacity hover:opacity-70">
                    {body}
                </Link>
            ) : (
                body
            )}
        </div>
    );
}

export function EmptyState({ title, hint, children }: { title: string; hint?: string; children?: ReactNode }) {
    return (
        <div className="flex flex-col items-center gap-2 px-6 py-14 text-center">
            <p className="font-display text-lg font-semibold">{title}</p>
            {hint && <p className="max-w-md text-sm text-ink-soft">{hint}</p>}
            {children}
        </div>
    );
}

export function Thumb({ src, alt, className = '' }: { src?: string | null; alt: string; className?: string }) {
    return src ? (
        <img src={src} alt={alt} className={`bg-linen object-cover ${className}`} />
    ) : (
        <span
            role="img"
            aria-label={alt}
            className={`flex items-center justify-center bg-linen font-display text-xs font-bold text-ink-soft/70 uppercase ${className}`}
        >
            {alt.slice(0, 2)}
        </span>
    );
}

/** Dónde cae una columna cuando la fila se vuelve tarjeta en el celular. */
type Slot = 'media' | 'title' | 'badge' | 'amount' | 'meta' | 'field' | 'actions' | 'none';

export type Column<T> = {
    label: string;
    cell: (item: T) => ReactNode;
    /** Por defecto, un dato más debajo del título. */
    slot?: Slot;
    /** Repite el rótulo en la tarjeta del celular, para la cifra que sin la
        cabecera de la tabla no dice de qué es. */
    labelled?: boolean;
    /** Clases de la celda en la tabla del escritorio. */
    className?: string;
};

/** Una lista que se administra con el pulgar: tarjetas en el celular y tabla en
    el escritorio, declaradas una sola vez. */
export function List<T>({ items, columns, itemKey }: { items: T[]; columns: Column<T>[]; itemKey: (item: T) => Key }) {
    return (
        <>
            <ul className="divide-y divide-ink/10 md:hidden">
                {items.map((item) => (
                    <li key={itemKey(item)}>
                        <ItemCard item={item} columns={columns} />
                    </li>
                ))}
            </ul>

            <div className="hidden overflow-x-auto md:block">
                <table className="w-full text-left text-sm">
                    <thead>
                        <tr className="border-b border-ink/20 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                            {columns.map((column, index) => (
                                <th key={index} className="px-4 py-2.5 font-semibold">
                                    {column.label}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {items.map((item) => (
                            <tr
                                key={itemKey(item)}
                                className="border-b border-ink/10 transition-colors last:border-0 hover:bg-linen/50"
                            >
                                {columns.map((column, index) => (
                                    <td key={index} className={`px-4 py-3 align-middle ${column.className ?? ''}`}>
                                        {column.cell(item)}
                                    </td>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

function ItemCard<T>({ item, columns }: { item: T; columns: Column<T>[] }) {
    const inSlot = (slot: Slot) => columns.filter((column) => (column.slot ?? 'meta') === slot);
    const [media] = inSlot('media');
    const [title] = inSlot('title');
    const amounts = inSlot('amount');
    const badges = inSlot('badge');
    const metas = inSlot('meta');
    const fields = inSlot('field');
    const actions = inSlot('actions');

    return (
        <div className="space-y-3 p-4">
            <div className="flex items-start gap-3">
                {media && <div className="shrink-0">{media.cell(item)}</div>}

                <div className="min-w-0 flex-1">
                    {title && <div className="font-semibold">{title.cell(item)}</div>}
                    {metas.length > 0 && (
                        <div className="mt-1 space-y-1 text-sm text-ink-soft">
                            {metas.map((column, index) => (
                                <div key={index}>
                                    {column.labelled && <span>{column.label}: </span>}
                                    {column.cell(item)}
                                </div>
                            ))}
                        </div>
                    )}
                </div>

                {(amounts.length > 0 || badges.length > 0) && (
                    <div className="flex shrink-0 flex-col items-end gap-1.5 text-right">
                        {amounts.map((column, index) => (
                            <span key={index} className="font-display text-lg font-bold tabular-nums">
                                {column.cell(item)}
                            </span>
                        ))}
                        {badges.map((column, index) => (
                            <span key={index}>{column.cell(item)}</span>
                        ))}
                    </div>
                )}
            </div>

            {/* Lo que se edita en la fila lleva su rótulo: sin la cabecera de la
                tabla, un campo suelto no dice qué guarda. */}
            {fields.map((column, index) => (
                <div key={index}>
                    <span className="mb-1.5 block text-xs font-semibold tracking-wider text-ink-soft uppercase">
                        {column.label}
                    </span>
                    {column.cell(item)}
                </div>
            ))}

            {actions.length > 0 && (
                <div className="flex flex-wrap items-center gap-2">
                    {actions.map((column, index) => (
                        <span key={index}>{column.cell(item)}</span>
                    ))}
                </div>
            )}
        </div>
    );
}

/** Los filtros de una lista: una fila que se desliza en el celular y se acomoda
    en varias líneas en el escritorio. */
export function Tabs({ label, items }: { label: string; items: { href: string; label: string; active: boolean }[] }) {
    return (
        <nav
            aria-label={label}
            className="no-scrollbar -mx-4 mb-4 flex gap-1 overflow-x-auto border-b border-ink/15 px-4 md:mx-0 md:flex-wrap md:px-0"
        >
            {items.map((item) => (
                <Link
                    key={item.href}
                    href={item.href}
                    preserveScroll
                    preserveState
                    aria-current={item.active ? 'page' : undefined}
                    className={`-mb-px shrink-0 border-b-2 px-4 py-3 text-sm font-semibold transition-colors md:py-2 ${
                        item.active
                            ? 'border-thread text-thread-dark'
                            : 'border-transparent text-ink-soft hover:text-ink'
                    }`}
                >
                    {item.label}
                </Link>
            ))}
        </nav>
    );
}
