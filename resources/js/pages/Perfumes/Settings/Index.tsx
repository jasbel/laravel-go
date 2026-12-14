import { useState } from 'react';
import { Form } from '@inertiajs/react';
import { MapPin, Plus, Trash2 } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, Input, PageHeader, Select, useConfirm } from '@/components/ui';
import type { DeliveryOption, PerfumeSettings } from '@/types';

type Props = {
    settings: PerfumeSettings;
    cities: string[];
    deliveryOptions: DeliveryOption[];
};

export default function Index({ settings, cities, deliveryOptions }: Props) {
    const [selectedCities, setSelectedCities] = useState<string[]>(settings.allowed_cities);
    const confirmDelete = useConfirm('¿Quitar este punto de entrega personal?');

    function toggleCity(city: string) {
        setSelectedCities((current) =>
            current.includes(city)
                ? current.length > 1
                    ? current.filter((c) => c !== city)
                    : current
                : [...current, city],
        );
    }

    return (
        <AppLayout title="Ajustes de perfumería">
            <PageHeader
                title="Ajustes y entregas de perfumería"
                description="Configura tu WhatsApp propio, las ciudades con entrega personal (Cochabamba por ahora) y los acuerdos."
            />

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <Card title="Datos de la sección">
                    <Form action="/perfumes/settings" method="patch">
                        {({ errors, processing }) => (
                            <div className="space-y-4">
                                <Field label="Nombre de la sección" error={errors.seller_name}>
                                    <Input
                                        name="seller_name"
                                        defaultValue={settings.seller_name}
                                        required
                                        placeholder="Perfumería · Yanbal y más"
                                    />
                                </Field>

                                <Field
                                    label="Tu número de WhatsApp (8 dígitos)"
                                    error={errors.whatsapp}
                                    hint="A este número llegarán las consultas, propuestas de rebaja y coordinaciones de entrega."
                                >
                                    <Input
                                        name="whatsapp"
                                        inputMode="numeric"
                                        defaultValue={settings.whatsapp}
                                        placeholder="70712345"
                                    />
                                </Field>

                                <Field
                                    label="Vigencia por defecto de un acuerdo (horas)"
                                    error={errors.agreement_hours}
                                    hint="Por ejemplo 48 horas (2 días) para que el cliente use su precio acordado."
                                >
                                    <Input
                                        name="agreement_hours"
                                        type="number"
                                        min="1"
                                        max="720"
                                        defaultValue={String(settings.agreement_hours)}
                                        required
                                    />
                                </Field>

                                <label className="flex items-start gap-3 text-sm font-semibold">
                                    <input
                                        type="checkbox"
                                        name="allow_on_delivery"
                                        defaultChecked={settings.allow_on_delivery}
                                        className="mt-0.5 size-5 accent-thread"
                                    />
                                    <span>
                                        Aceptar pago contra entrega en persona
                                        <span className="mt-0.5 block text-xs font-normal text-ink-soft">
                                            Permite que el cliente pague en efectivo o QR al momento de recibir su
                                            perfume.
                                        </span>
                                    </span>
                                </label>

                                <fieldset className="border-t border-ink/15 pt-4">
                                    <legend className="text-sm font-semibold text-ink">
                                        Ciudades habilitadas para entrega personal
                                    </legend>
                                    <p className="mt-1 text-xs text-ink-soft">
                                        Por el momento solo Cochabamba; cuando quieras ampliar a otra ciudad la activas
                                        aquí.
                                    </p>
                                    <div className="mt-3 flex flex-wrap gap-2">
                                        {cities.map((city) => {
                                            const active = selectedCities.includes(city);
                                            return (
                                                <button
                                                    key={city}
                                                    type="button"
                                                    onClick={() => toggleCity(city)}
                                                    className={`border px-3 py-1.5 text-xs font-semibold transition-colors ${
                                                        active
                                                            ? 'border-denim bg-denim text-paper'
                                                            : 'border-ink/20 bg-paper text-ink-soft hover:border-ink hover:text-ink'
                                                    }`}
                                                >
                                                    {city}
                                                </button>
                                            );
                                        })}
                                    </div>
                                    {selectedCities.map((city) => (
                                        <input key={city} type="hidden" name="allowed_cities[]" value={city} />
                                    ))}
                                    {errors.allowed_cities && (
                                        <p className="mt-2 text-xs font-semibold text-thread-dark">
                                            {errors.allowed_cities}
                                        </p>
                                    )}
                                </fieldset>

                                <Button type="submit" variant="primary" disabled={processing}>
                                    {processing ? 'Guardando…' : 'Guardar ajustes'}
                                </Button>
                            </div>
                        )}
                    </Form>
                </Card>

                <div className="space-y-6">
                    <Card title="Puntos de entrega personal">
                        <p className="mb-4 text-sm text-ink-soft">
                            Estos son los puntos personales disponibles en la vitrina para perfumería (solo se muestran
                            los que pertenecen a las ciudades activas).
                        </p>
                        <ul className="divide-y divide-ink/10 border-y border-ink/15">
                            {deliveryOptions.map((option) => (
                                <li key={option.id} className="flex items-start justify-between gap-3 py-3">
                                    <div className="min-w-0">
                                        <p className="flex items-center gap-1.5 font-semibold text-ink">
                                            <MapPin className="size-4 shrink-0 text-thread" aria-hidden />
                                            {option.name}
                                        </p>
                                        {option.description && (
                                            <p className="mt-0.5 text-xs text-ink-soft">{option.description}</p>
                                        )}
                                        <div className="mt-1 flex flex-wrap gap-1.5">
                                            <Badge tone="denim">{option.city ?? 'General'}</Badge>
                                            {option.section === 'perfumes' ? (
                                                <Badge tone="moss">Propio de perfumería</Badge>
                                            ) : (
                                                <Badge tone="ink">Compartido con Hilo</Badge>
                                            )}
                                        </div>
                                    </div>
                                    {option.section === 'perfumes' && (
                                        <Form
                                            action={`/perfumes/deliveryoptions/${option.id}`}
                                            method="delete"
                                            onBefore={confirmDelete}
                                        >
                                            {({ processing }) => (
                                                <Button type="submit" size="sm" variant="ghost" disabled={processing}>
                                                    <Trash2 className="size-4" aria-hidden />
                                                </Button>
                                            )}
                                        </Form>
                                    )}
                                </li>
                            ))}
                        </ul>

                        <Form action="/perfumes/deliveryoptions" method="post" className="mt-5 space-y-3">
                            {({ errors, processing }) => (
                                <>
                                    <p className="text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                        Agregar punto personal propio
                                    </p>
                                    <div className="grid gap-3 sm:grid-cols-2">
                                        <Field label="Ciudad" error={errors.city}>
                                            <Select name="city" defaultValue={selectedCities[0] ?? 'Cochabamba'}>
                                                {cities.map((c) => (
                                                    <option key={c} value={c}>
                                                        {c}
                                                    </option>
                                                ))}
                                            </Select>
                                        </Field>
                                        <Field label="Orden" error={errors.position}>
                                            <Input name="position" type="number" defaultValue="10" min="0" max="999" />
                                        </Field>
                                    </div>
                                    <Field label="Nombre del punto" error={errors.name}>
                                        <Input name="name" required placeholder="Plaza Colón / Punto a coordinar" />
                                    </Field>
                                    <Field label="Detalle (opcional)" error={errors.description}>
                                        <Input
                                            name="description"
                                            placeholder="Coordinamos día y hora exacta por WhatsApp."
                                        />
                                    </Field>
                                    <input type="hidden" name="active" value="1" />
                                    <Button type="submit" size="sm" disabled={processing}>
                                        <Plus className="size-4" aria-hidden />
                                        Agregar punto
                                    </Button>
                                </>
                            )}
                        </Form>
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}
