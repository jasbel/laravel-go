import { useMemo, useState } from 'react';
import { Form } from '@inertiajs/react';
import { MapPin, Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    PageHeader,
    Select,
    Textarea,
    useConfirm,
} from '@/components/ui';
import type { DeliveryOption } from '@/types';

type Props = { options: DeliveryOption[]; cities: string[] };

const ALL_FILTER = '__all__';
const GENERAL_FILTER = '__general__';

export default function Index({ options, cities }: Props) {
    const [cityFilter, setCityFilter] = useState<string>(ALL_FILTER);

    const filterTabs = useMemo(() => {
        const usedCities = Array.from(
            new Set(options.map((opt) => opt.city).filter((city): city is string => city !== null)),
        );
        const hasGeneral = options.some((opt) => opt.city === null);

        return [
            { value: ALL_FILTER, label: `Todas (${options.length})` },
            ...usedCities.map((city) => ({
                value: city,
                label: `${city} (${options.filter((opt) => opt.city === city).length})`,
            })),
            ...(hasGeneral
                ? [
                      {
                          value: GENERAL_FILTER,
                          label: `Todas las ciudades (${options.filter((opt) => opt.city === null).length})`,
                      },
                  ]
                : []),
        ];
    }, [options]);

    const visible = useMemo(() => {
        if (cityFilter === ALL_FILTER) {
            return options;
        }
        if (cityFilter === GENERAL_FILTER) {
            return options.filter((opt) => opt.city === null);
        }

        return options.filter((opt) => opt.city === cityFilter);
    }, [options, cityFilter]);

    return (
        <AppLayout title="Opciones de entrega">
            <PageHeader
                title="Opciones de entrega"
                description="Puntos fijos, envíos por correo o empresas de entrega que el cliente elige en el checkout según su ciudad. Las opciones generales aparecen en todas las ciudades."
            />

            <OptionForm cities={cities} />

            {options.length === 0 ? (
                <div className="mt-6 border border-dashed border-ink/30">
                    <EmptyState
                        title="Sin opciones de entrega"
                        hint="Crea puntos de retiro por ciudad o una opción general de envío para que aparezcan en el checkout."
                    />
                </div>
            ) : (
                <>
                    <div className="mt-8 flex flex-wrap gap-2" role="tablist" aria-label="Filtrar opciones por ciudad">
                        {filterTabs.map((tab) => {
                            const active = cityFilter === tab.value;

                            return (
                                <button
                                    key={tab.value}
                                    type="button"
                                    role="tab"
                                    aria-selected={active}
                                    onClick={() => setCityFilter(tab.value)}
                                    className={`min-h-10 border px-3.5 py-1.5 text-sm font-semibold transition-colors ${
                                        active
                                            ? 'border-denim bg-denim text-paper'
                                            : 'border-ink/20 bg-paper text-ink hover:bg-linen'
                                    }`}
                                >
                                    {tab.label}
                                </button>
                            );
                        })}
                    </div>

                    <div className="mt-5 grid gap-5 lg:grid-cols-2">
                        {visible.map((option) => (
                            <OptionForm key={option.id} option={option} cities={cities} />
                        ))}
                    </div>
                </>
            )}
        </AppLayout>
    );
}

/** El mismo formulario crea una opción de entrega y edita una existente. */
function OptionForm({ option, cities }: { option?: DeliveryOption; cities: string[] }) {
    const editing = option !== undefined;
    const confirmDestroy = useConfirm(
        '¿Eliminar esta opción de entrega? Los pedidos anteriores conservan el texto con el que se registraron.',
    );

    return (
        <Card
            title={editing ? option.name : 'Nueva opción de entrega'}
            actions={
                editing ? (
                    <div className="flex flex-wrap items-center gap-1.5">
                        <Badge tone={option.city ? 'denim' : 'ochre'}>{option.city ?? 'Todas las ciudades'}</Badge>
                        <Badge tone={option.active ? 'moss' : 'ink'}>{option.active ? 'Visible' : 'Oculta'}</Badge>
                    </div>
                ) : undefined
            }
        >
            <Form
                action={editing ? `/deliveryoptions/${option.id}` : '/deliveryoptions'}
                method={editing ? 'put' : 'post'}
                resetOnSuccess={!editing}
            >
                {({ errors, processing }) => (
                    <div className="grid gap-4">
                        <div className="grid gap-4 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                            <Field
                                label="Ciudad"
                                error={errors.city}
                                hint="Déjalo en «Todas las ciudades» para envíos nacionales."
                            >
                                <Select name="city" defaultValue={option?.city ?? ''}>
                                    <option value="">Todas las ciudades</option>
                                    {cities.map((city) => (
                                        <option key={city} value={city}>
                                            {city}
                                        </option>
                                    ))}
                                </Select>
                            </Field>

                            <Field label="Orden" error={errors.position} hint="Menor sale primero.">
                                <Input
                                    type="number"
                                    name="position"
                                    min={0}
                                    max={999}
                                    defaultValue={option?.position ?? 1}
                                    required
                                />
                            </Field>
                        </div>

                        <Field label="Nombre de la opción" error={errors.name}>
                            <Input
                                name="name"
                                defaultValue={option?.name ?? ''}
                                maxLength={120}
                                required
                                placeholder="Ej: Edificio Torre Industrial"
                            />
                        </Field>

                        <Field
                            label="Detalle o referencia fija"
                            error={errors.description}
                            hint="Opcional. Dirección, referencia del punto o cómo funciona el envío."
                        >
                            <Textarea
                                name="description"
                                defaultValue={option?.description ?? ''}
                                rows={2}
                                maxLength={300}
                                placeholder="Ej: En El Prado, frente al Hipermaxi."
                            />
                        </Field>

                        <label className="flex items-center gap-3 text-sm font-semibold">
                            <input
                                type="checkbox"
                                name="active"
                                defaultChecked={option?.active ?? true}
                                className="size-5 accent-thread"
                            />
                            Mostrar esta opción en la vitrina
                        </label>

                        <div className="flex flex-wrap items-center gap-2">
                            <Button type="submit" variant="primary" disabled={processing}>
                                {editing ? (
                                    processing ? (
                                        'Guardando…'
                                    ) : (
                                        'Guardar cambios'
                                    )
                                ) : (
                                    <>
                                        <MapPin className="size-4" aria-hidden />
                                        {processing ? 'Creando…' : 'Crear opción'}
                                    </>
                                )}
                            </Button>
                            {!editing && (
                                <span className="inline-flex items-center gap-1.5 text-xs text-ink-soft">
                                    <Plus className="size-3.5" aria-hidden />
                                    Las opciones de una ciudad se muestran antes que las generales.
                                </span>
                            )}
                        </div>
                    </div>
                )}
            </Form>

            {editing && (
                <Form
                    action={`/deliveryoptions/${option.id}`}
                    method="delete"
                    onBefore={confirmDestroy}
                    className="mt-4 border-t border-ink/15 pt-4"
                >
                    {({ processing }) => (
                        <Button type="submit" size="sm" variant="danger" disabled={processing}>
                            Eliminar
                        </Button>
                    )}
                </Form>
            )}
        </Card>
    );
}
