import { Plus, Trash2, UserPlus } from 'lucide-react';
import { Button, Field, Input, Select } from '@/components/ui';
import type { ProductUse } from '@/components/ProductUses';
import { money } from '@/lib/format';
import { assistantTerms, doesService, duration, principalTerms, useSeesCommissions } from '@/lib/salon';
import type { SalonAppointmentItem, SalonService, SalonServiceProduct, SalonStylist } from '@/types';

/** Quien ayudó en un servicio y qué parte del precio le toca. */
export type AssistantLine = { stylistId: number; amount: string; rate: string; fixed?: string };

/** Un servicio de la caja: cuál, quién, a cuánto y cómo se reparte. */
export type ServiceLine = {
    /** Identifica la línea mientras se edita, para sus productos previstos. */
    key: number;
    serviceId: number;
    stylistId: number;
    price: string;
    rate: string;
    /** Comisión fija en Bs; en una modelo, lo que gana la especialista. */
    fixed: string;
    model: boolean;
    assistants: AssistantLine[];
};

let nextKey = 1;

export function newLine(serviceId: number, stylistId: number, patch: Partial<ServiceLine> = {}): ServiceLine {
    return {
        key: nextKey++,
        serviceId,
        stylistId,
        price: '',
        rate: '',
        fixed: '',
        model: false,
        assistants: [],
        ...patch,
    };
}

/** Rearma las líneas de una atención cobrada: la principal con sus asistentes. */
export function linesFromItems(items: SalonAppointmentItem[], correction: boolean): ServiceLine[] {
    return items
        .filter((item) => !item.is_assistant)
        .map((item) => {
            const serviceId = item.service_id ?? 0;
            if (!correction) {
                return newLine(serviceId, item.stylist_id);
            }
            const assistants = items.filter(
                (other) => other.is_assistant && item.line_group > 0 && other.line_group === item.line_group,
            );
            const price = assistants.reduce((sum, other) => sum + Number(other.list_price), Number(item.list_price));
            const fixed = item.commission_fixed != null;

            return newLine(serviceId, item.stylist_id, {
                price: item.is_model ? '' : String(price),
                // A la cajera las comisiones no le llegan.
                rate: fixed || item.commission_rate === undefined ? '' : String(Number(item.commission_rate)),
                fixed: fixed ? String(Number(item.commission_fixed)) : '',
                model: item.is_model,
                assistants: assistants.map((other) => ({
                    stylistId: other.stylist_id,
                    amount: String(Number(other.list_price)),
                    rate:
                        other.commission_fixed == null && other.commission_rate !== undefined
                            ? String(Number(other.commission_rate))
                            : '',
                    fixed: other.commission_fixed == null ? '' : String(Number(other.commission_fixed)),
                })),
            });
        });
}

export function linePrice(line: ServiceLine, service?: SalonService): number {
    if (line.model) {
        return 0;
    }

    return line.price ? Number(line.price) : Number(service?.price ?? 0);
}

/** Los productos que el servicio prevé gastar, ya llenos para la caja. */
export function recipeUses(line: ServiceLine, recipes: SalonServiceProduct[]): ProductUse[] {
    return recipes
        .filter((recipe) => recipe.service_id === line.serviceId)
        .map((recipe) => ({
            productId: recipe.product_id,
            quantity: String(Number(recipe.quantity)),
            stylistId: line.stylistId,
            lineKey: line.key,
        }));
}

/**
 * Cambia las líneas y deja los productos previstos al día: quita los de la línea
 * que se fue o cambió de servicio y agrega los de la nueva.
 */
export function syncUses(
    uses: ProductUse[],
    before: ServiceLine[],
    after: ServiceLine[],
    recipes: SalonServiceProduct[],
): ProductUse[] {
    const previous = new Map(before.map((line) => [line.key, line]));
    const current = new Map(after.map((line) => [line.key, line]));

    const kept = uses.flatMap((use) => {
        if (use.lineKey === undefined) {
            return [use];
        }
        const line = current.get(use.lineKey);
        if (!line || line.serviceId !== previous.get(use.lineKey)?.serviceId) {
            return [];
        }

        return [line.stylistId !== previous.get(use.lineKey)?.stylistId ? { ...use, stylistId: line.stylistId } : use];
    });
    const added = after
        .filter((line) => previous.get(line.key)?.serviceId !== line.serviceId)
        .flatMap((line) => recipeUses(line, recipes));

    return [...kept, ...added];
}

/** Lo que ganará cada especialista, como lo calculará el servidor al cobrar. */
export function commissionsOf(
    lines: ServiceLine[],
    services: Map<number, SalonService>,
    stylists: Map<number, SalonStylist>,
    options: { gross: boolean; discount: number; modelCommission: number },
): { id: number; name: string; amount: number }[] {
    const subtotal = lines.reduce((sum, line) => sum + linePrice(line, services.get(line.serviceId)), 0);
    const factor = options.gross || subtotal <= 0 ? 1 : 1 - options.discount / subtotal;
    const totals = new Map<number, { id: number; name: string; amount: number }>();
    const add = (stylistId: number, amount: number) => {
        const stylist = stylists.get(stylistId);
        if (stylist) {
            const current = totals.get(stylistId)?.amount ?? 0;
            totals.set(stylistId, { id: stylistId, name: stylist.name, amount: current + amount });
        }
    };

    for (const line of lines) {
        const service = services.get(line.serviceId);
        if (line.model) {
            add(line.stylistId, line.fixed ? Number(line.fixed) : options.modelCommission);
            continue;
        }
        const shared = line.assistants.reduce((sum, assistant) => sum + (Number(assistant.amount) || 0), 0);
        const own = linePrice(line, service) - shared;
        const usual = principalTerms(stylists.get(line.stylistId), service);
        const fixed = line.fixed || (line.rate ? '' : (usual.fixed ?? ''));
        if (fixed !== '') {
            add(line.stylistId, Number(fixed));
        } else {
            add(line.stylistId, (own * factor * Number(line.rate || usual.rate)) / 100);
        }
        for (const assistant of line.assistants) {
            const theirs = assistantTerms(stylists.get(assistant.stylistId), line.serviceId);
            const flat = assistant.fixed || (assistant.rate ? '' : (theirs.fixed ?? ''));
            if (flat !== '') {
                add(assistant.stylistId, Number(flat));
            } else {
                const rate = Number(assistant.rate || theirs.rate);
                add(assistant.stylistId, ((Number(assistant.amount) || 0) * factor * rate) / 100);
            }
        }
    }

    return [...totals.values()];
}

/** Las líneas de la atención, con sus campos listos para enviar. */
export default function SalonLines({
    lines,
    onChange,
    services,
    stylists,
    modelCommission,
    pickService = false,
    editRate = false,
}: {
    lines: ServiceLine[];
    onChange: (lines: ServiceLine[]) => void;
    services: SalonService[];
    stylists: SalonStylist[];
    modelCommission: string;
    /** Deja cambiar el servicio de la línea; si no, ya viene elegido. */
    pickService?: boolean;
    /** Deja cambiar la comisión de la principal. */
    editRate?: boolean;
}) {
    const serviceById = new Map(services.map((service) => [service.id, service]));
    const owner = useSeesCommissions();

    function update(index: number, patch: Partial<ServiceLine>) {
        onChange(lines.map((line, i) => (i === index ? { ...line, ...patch } : line)));
    }

    // Al cambiar de servicio, si quien estaba no lo hace pasa a la primera que sí.
    function pick(index: number, serviceId: number) {
        const current = stylists.find((option) => option.id === lines[index].stylistId);
        const next =
            current && doesService(current, serviceId)
                ? current
                : stylists.find((option) => doesService(option, serviceId));
        update(index, { serviceId, stylistId: next?.id ?? lines[index].stylistId });
    }

    function updateAssistant(index: number, position: number, patch: Partial<AssistantLine>) {
        update(index, {
            assistants: lines[index].assistants.map((assistant, i) =>
                i === position ? { ...assistant, ...patch } : assistant,
            ),
        });
    }

    return (
        <ul className="divide-y divide-ink/10 border-y border-ink/15">
            {lines.map((line, index) => {
                const service = serviceById.get(line.serviceId);
                const name = `items[${index}]`;
                const shared = line.assistants.reduce((sum, assistant) => sum + (Number(assistant.amount) || 0), 0);
                const usual = principalTerms(
                    stylists.find((option) => option.id === line.stylistId),
                    service,
                );
                const paysFixed = !line.rate && usual.fixed !== null;
                // La ya elegida se queda aunque su lista haya cambiado después.
                const able = stylists.filter(
                    (option) => option.id === line.stylistId || doesService(option, line.serviceId),
                );

                return (
                    <li key={line.key} className="space-y-3 py-3">
                        <div className="grid items-end gap-3 sm:grid-cols-2">
                            {pickService ? (
                                <Field label="Servicio">
                                    <Select
                                        value={String(line.serviceId)}
                                        onChange={(event) => pick(index, Number(event.target.value))}
                                        name={`${name}[service_id]`}
                                        required
                                    >
                                        <option value="0" disabled>
                                            Elige el servicio
                                        </option>
                                        {services.map((option) => (
                                            <option key={option.id} value={option.id}>
                                                {option.name} · {duration(option.duration_minutes)}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                            ) : (
                                <>
                                    <input type="hidden" name={`${name}[service_id]`} value={line.serviceId} />
                                    <p className="self-center font-semibold">{service?.name}</p>
                                </>
                            )}
                            <Field label="Especialista">
                                <Select
                                    value={String(line.stylistId)}
                                    onChange={(event) => update(index, { stylistId: Number(event.target.value) })}
                                    name={`${name}[stylist_id]`}
                                    required
                                >
                                    {able.map((option) => (
                                        <option key={option.id} value={option.id}>
                                            {option.name}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        </div>

                        <div className="grid grid-cols-2 items-end gap-3">
                            {line.model ? (
                                <>
                                    <input type="hidden" name={`${name}[is_model]`} value="1" />
                                    <p className="self-center text-sm text-ink-soft">Modelo: no paga.</p>
                                    {owner && (
                                        <Field label="Gana ella (Bs)">
                                            <Input
                                                type="number"
                                                inputMode="decimal"
                                                min="0"
                                                step="0.01"
                                                value={line.fixed}
                                                onChange={(event) => update(index, { fixed: event.target.value })}
                                                name={line.fixed ? `${name}[commission_amount]` : undefined}
                                                placeholder={modelCommission}
                                            />
                                        </Field>
                                    )}
                                </>
                            ) : (
                                <>
                                    <Field label="Precio (Bs)">
                                        <Input
                                            type="number"
                                            inputMode="decimal"
                                            min="0"
                                            step="0.01"
                                            value={line.price}
                                            onChange={(event) => update(index, { price: event.target.value })}
                                            name={line.price ? `${name}[price]` : undefined}
                                            placeholder={service?.price ?? '0.00'}
                                        />
                                    </Field>
                                    {editRate &&
                                        owner &&
                                        (line.fixed || paysFixed ? (
                                            <Field label="Comisión (Bs)">
                                                <Input
                                                    type="number"
                                                    inputMode="decimal"
                                                    min="0"
                                                    step="0.01"
                                                    value={line.fixed}
                                                    onChange={(event) => update(index, { fixed: event.target.value })}
                                                    name={line.fixed ? `${name}[commission_amount]` : undefined}
                                                    placeholder={usual.fixed ?? '0.00'}
                                                />
                                            </Field>
                                        ) : (
                                            <Field label="Comisión %">
                                                <Input
                                                    type="number"
                                                    inputMode="decimal"
                                                    min="0"
                                                    max="100"
                                                    step="0.01"
                                                    value={line.rate}
                                                    onChange={(event) => update(index, { rate: event.target.value })}
                                                    name={line.rate ? `${name}[commission_rate]` : undefined}
                                                    placeholder={String(Number(usual.rate))}
                                                />
                                            </Field>
                                        ))}
                                </>
                            )}
                        </div>

                        {line.assistants.map((assistant, position) => {
                            const prefix = `${name}[assistants][${position}]`;

                            return (
                                <div
                                    key={position}
                                    className="grid grid-cols-[1fr_1fr_auto] items-end gap-2 border-l-2 border-ink/20 pl-3 sm:grid-cols-[1fr_6rem_5rem_auto]"
                                >
                                    <Field label="Asistente" className="col-span-3 sm:col-span-1">
                                        <Select
                                            value={String(assistant.stylistId)}
                                            onChange={(event) =>
                                                updateAssistant(index, position, {
                                                    stylistId: Number(event.target.value),
                                                })
                                            }
                                            name={`${prefix}[stylist_id]`}
                                            required
                                        >
                                            <option value="0" disabled>
                                                Elige
                                            </option>
                                            {stylists
                                                .filter((option) => option.id !== line.stylistId)
                                                .map((option) => (
                                                    <option key={option.id} value={option.id}>
                                                        {option.name}
                                                    </option>
                                                ))}
                                        </Select>
                                    </Field>
                                    <Field label="Su parte">
                                        <Input
                                            type="number"
                                            inputMode="decimal"
                                            min="0.01"
                                            step="0.01"
                                            required
                                            value={assistant.amount}
                                            onChange={(event) =>
                                                updateAssistant(index, position, { amount: event.target.value })
                                            }
                                            name={`${prefix}[amount]`}
                                        />
                                    </Field>
                                    <AssistantPay
                                        assistant={assistant}
                                        usual={assistantTerms(
                                            stylists.find((option) => option.id === assistant.stylistId),
                                            line.serviceId,
                                        )}
                                        name={prefix}
                                        onChange={(patch) => updateAssistant(index, position, patch)}
                                    />
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        aria-label="Quitar asistente"
                                        onClick={() =>
                                            update(index, {
                                                assistants: line.assistants.filter((_, i) => i !== position),
                                            })
                                        }
                                    >
                                        <Trash2 className="size-4" aria-hidden />
                                    </Button>
                                </div>
                            );
                        })}
                        {shared > 0 && (
                            <p className="text-xs text-ink-soft">
                                De {money(linePrice(line, service))}, a la principal le quedan{' '}
                                {money(linePrice(line, service) - shared)}.
                            </p>
                        )}

                        <div className="flex flex-wrap items-center gap-3">
                            {!line.model && (
                                <Button
                                    size="sm"
                                    variant="ghost"
                                    onClick={() =>
                                        update(index, {
                                            assistants: [...line.assistants, { stylistId: 0, amount: '', rate: '' }],
                                        })
                                    }
                                >
                                    <UserPlus className="size-4" aria-hidden />
                                    Asistente
                                </Button>
                            )}
                            <label className="flex min-h-11 items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    checked={line.model}
                                    onChange={(event) =>
                                        update(index, {
                                            model: event.target.checked,
                                            fixed: '',
                                            rate: '',
                                            assistants: [],
                                        })
                                    }
                                />
                                Es modelo
                            </label>
                            <Button
                                variant="ghost"
                                size="sm"
                                className="ml-auto"
                                aria-label={`Quitar ${service?.name ?? 'servicio'}`}
                                onClick={() => onChange(lines.filter((_, i) => i !== index))}
                            >
                                <Trash2 className="size-4" aria-hidden />
                                Quitar
                            </Button>
                        </div>
                    </li>
                );
            })}
            {lines.length === 0 && (
                <li className="py-3 text-sm text-ink-soft">
                    <Plus className="mr-1 inline size-4" aria-hidden />
                    Agrega al menos un servicio.
                </li>
            )}
        </ul>
    );
}

/** Lo que gana quien asiste: en % o en bolivianos, según lo acordado. */
export function AssistantPay({
    assistant,
    usual,
    name,
    onChange,
}: {
    assistant: AssistantLine;
    usual: { fixed: string | null; rate: string };
    name: string;
    onChange: (patch: Partial<AssistantLine>) => void;
}) {
    const owner = useSeesCommissions();
    const flat = Boolean(assistant.fixed) || (!assistant.rate && usual.fixed !== null);
    if (!owner) {
        return null;
    }

    return (
        <Field label={flat ? 'Gana (Bs)' : 'Su %'}>
            <Input
                type="number"
                inputMode="decimal"
                min="0"
                max={flat ? undefined : '100'}
                step="0.01"
                value={(flat ? assistant.fixed : assistant.rate) ?? ''}
                onChange={(event) => onChange(flat ? { fixed: event.target.value } : { rate: event.target.value })}
                name={
                    (flat ? assistant.fixed : assistant.rate)
                        ? `${name}[${flat ? 'commission_amount' : 'commission_rate'}]`
                        : undefined
                }
                placeholder={String(Number(flat ? usual.fixed : usual.rate))}
            />
        </Field>
    );
}
