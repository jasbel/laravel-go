import { Search, UserCheck, X } from 'lucide-react';
import { useId, useMemo, useState } from 'react';
import { Badge, Field, Input } from '@/components/ui';
import { dateTime } from '@/lib/format';
import type { SalonClient } from '@/types';

/** La clienta como la tiene el formulario: lo que se escribió o lo que se eligió. */
export type ClientChoice = { name: string; phone: string };

/** Quita tildes y mayúsculas: «Lucía» se encuentra escribiendo «lucia». */
function fold(text: string): string {
    return text
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
}

function digits(text: string): string {
    return text.replace(/\D/g, '');
}

/**
 * El buscador de clientas de la caja: se escribe el nombre o el celular, se
 * elige de la lista y el formulario se llena con sus datos y su ficha. Si es
 * nueva, lo escrito queda tal cual y la clienta se crea al guardar.
 */
export default function ClientSearch({
    clients,
    value,
    onChange,
    errors,
    phoneRequired = false,
}: {
    clients: SalonClient[];
    value: ClientChoice;
    onChange: (choice: ClientChoice) => void;
    errors: { name?: string; phone?: string };
    phoneRequired?: boolean;
}) {
    const listId = useId();
    const [open, setOpen] = useState(false);
    const [active, setActive] = useState(0);

    const selected = clients.find((client) => client.phone === digits(value.phone)) ?? null;

    const matches = useMemo(() => {
        const needle = fold(value.name.trim());
        const number = digits(value.name);
        if (needle.length < 2 && number.length < 3) {
            return [];
        }

        return clients
            .filter((client) =>
                number.length >= 3 ? client.phone.includes(number) : fold(client.name).includes(needle),
            )
            .slice(0, 8);
    }, [clients, value.name]);

    function choose(client: SalonClient) {
        onChange({ name: client.name, phone: client.phone });
        setOpen(false);
    }

    function onKeyDown(event: React.KeyboardEvent<HTMLInputElement>) {
        if (!open || matches.length === 0) {
            return;
        }
        if (event.key === 'ArrowDown') {
            event.preventDefault();
            setActive((current) => (current + 1) % matches.length);
        } else if (event.key === 'ArrowUp') {
            event.preventDefault();
            setActive((current) => (current - 1 + matches.length) % matches.length);
        } else if (event.key === 'Enter') {
            event.preventDefault();
            choose(matches[active]);
        } else if (event.key === 'Escape') {
            setOpen(false);
        }
    }

    return (
        <div className="space-y-3">
            <div className="grid gap-4 sm:grid-cols-2">
                <Field label="Buscar o escribir el nombre" error={errors.name}>
                    <div className="relative">
                        <Search
                            className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-soft"
                            aria-hidden
                        />
                        <Input
                            name="name"
                            required
                            maxLength={150}
                            autoComplete="off"
                            role="combobox"
                            aria-expanded={open && matches.length > 0}
                            aria-controls={listId}
                            aria-autocomplete="list"
                            className="pl-9"
                            value={value.name}
                            placeholder="Nombre o celular"
                            onChange={(event) => {
                                onChange({ ...value, name: event.target.value });
                                setOpen(true);
                                setActive(0);
                            }}
                            onFocus={() => setOpen(true)}
                            onBlur={() => setTimeout(() => setOpen(false), 150)}
                            onKeyDown={onKeyDown}
                        />
                        {open && matches.length > 0 && (
                            <ul
                                id={listId}
                                role="listbox"
                                className="absolute inset-x-0 top-full z-20 mt-1 max-h-80 overflow-y-auto border border-ink/25 bg-paper shadow-lg"
                            >
                                {matches.map((client, index) => (
                                    <li
                                        key={client.id}
                                        role="option"
                                        aria-selected={index === active}
                                        onMouseDown={(event) => {
                                            event.preventDefault();
                                            choose(client);
                                        }}
                                        onMouseEnter={() => setActive(index)}
                                        className={`flex min-h-11 cursor-pointer items-center justify-between gap-3 px-3 py-2 ${
                                            index === active ? 'bg-linen' : ''
                                        }`}
                                    >
                                        <div className="min-w-0">
                                            <p className="truncate font-semibold">{client.name}</p>
                                            <p className="text-xs text-ink-soft tabular-nums">{client.phone}</p>
                                        </div>
                                        <span className="shrink-0 text-xs text-ink-soft">
                                            {client.visits_count} {client.visits_count === 1 ? 'visita' : 'visitas'}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </Field>
                <Field
                    label={phoneRequired ? 'WhatsApp (8 dígitos)' : 'Celular'}
                    hint={phoneRequired ? undefined : 'Opcional. Con él la visita suma a su ficha.'}
                    error={errors.phone}
                >
                    <Input
                        name="phone"
                        type="tel"
                        inputMode="numeric"
                        autoComplete="off"
                        required={phoneRequired}
                        value={value.phone}
                        placeholder="70712345"
                        onChange={(event) => {
                            const typed = event.target.value;
                            const found = clients.find((client) => client.phone === digits(typed));
                            onChange(found ? { name: found.name, phone: typed } : { ...value, phone: typed });
                        }}
                    />
                </Field>
            </div>

            {selected && (
                <div className="border border-moss/40 bg-moss/5 p-3 text-sm">
                    <div className="flex items-start justify-between gap-3">
                        <p className="font-semibold text-moss">
                            <UserCheck className="mr-1 inline size-4" aria-hidden />
                            {selected.name} · clienta registrada
                        </p>
                        <button
                            type="button"
                            className="text-ink-soft hover:text-ink"
                            aria-label="Quitar clienta elegida"
                            onClick={() => onChange({ name: '', phone: '' })}
                        >
                            <X className="size-4" aria-hidden />
                        </button>
                    </div>
                    <div className="mt-2 flex flex-wrap gap-1.5">
                        <Badge tone="moss">
                            {selected.visits_count} {selected.visits_count === 1 ? 'visita' : 'visitas'}
                        </Badge>
                        {selected.no_shows_count > 0 && (
                            <Badge tone="thread">
                                {selected.no_shows_count} {selected.no_shows_count === 1 ? 'plantón' : 'plantones'}
                            </Badge>
                        )}
                        {selected.last_visit_at && <Badge tone="ink">Última: {dateTime(selected.last_visit_at)}</Badge>}
                    </div>
                    {selected.notes && (
                        <p className="mt-2 whitespace-pre-line text-ink">
                            <span className="font-semibold">Ficha: </span>
                            {selected.notes}
                        </p>
                    )}
                </div>
            )}
        </div>
    );
}
