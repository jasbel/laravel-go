import { Form } from '@inertiajs/react';
import { QrCode } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, Field, Input, PageHeader, Select, Textarea, Thumb } from '@/components/ui';
import { weekdays } from '@/lib/salon';
import type { SalonSettings } from '@/types';

type Props = {
    settings: SalonSettings;
    qrUrl: string | null;
    commissionBases: string[];
};

export default function Index({ settings, qrUrl }: Props) {
    return (
        <AppLayout title="Ajustes del salón">
            <PageHeader
                title="Ajustes del salón"
                description="Los datos que ve la clienta al reservar, el QR con el que pagas las señas y las reglas de la agenda."
            />

            <Form action="/salon/settings" method="patch" className="grid items-start gap-6 lg:grid-cols-2">
                {({ errors, processing }) => (
                    <>
                        <Card title="Datos del salón">
                            <div className="space-y-4">
                                <Field label="Nombre del salón" error={errors.name}>
                                    <Input
                                        name="name"
                                        defaultValue={settings.name}
                                        required
                                        maxLength={80}
                                        placeholder="Studio Belleza"
                                    />
                                </Field>

                                <Field
                                    label="Dirección o referencia"
                                    error={errors.address}
                                    hint="Lo que la clienta necesita para llegar: calle, número y una referencia."
                                >
                                    <Input
                                        name="address"
                                        defaultValue={settings.address}
                                        maxLength={200}
                                        placeholder="Av. Ballivián 1234, frente a la plaza"
                                    />
                                </Field>

                                <Field
                                    label="WhatsApp del salón (8 dígitos)"
                                    error={errors.whatsapp}
                                    hint="A este número escriben las clientas desde la página de su cita."
                                >
                                    <Input
                                        name="whatsapp"
                                        inputMode="numeric"
                                        defaultValue={settings.whatsapp}
                                        placeholder="70712345"
                                    />
                                </Field>
                            </div>
                        </Card>

                        <Card title="QR para cobrar las señas">
                            <p className="mb-4 text-sm text-ink-soft">
                                Es el QR de la cuenta del salón, no el de la tienda de ropa. La clienta lo escanea desde
                                la página de su cita y sube la captura del comprobante.
                            </p>

                            <div className="space-y-4">
                                <Field
                                    label="Imagen del QR"
                                    error={errors.qr_image}
                                    hint={
                                        qrUrl
                                            ? 'Elige otra imagen solo si quieres reemplazar la actual.'
                                            : 'JPG, PNG o WebP de hasta 4 MB. La captura del QR que te dio tu banco.'
                                    }
                                >
                                    <div className="flex items-center gap-3">
                                        {qrUrl && (
                                            <Thumb
                                                src={qrUrl}
                                                alt="QR del salón"
                                                className="size-20 shrink-0 object-contain"
                                            />
                                        )}
                                        <Input
                                            type="file"
                                            name="qr_image"
                                            accept="image/jpeg,image/png,image/webp"
                                            className="file:mr-3 file:border-0 file:bg-linen file:px-3 file:py-1 file:text-sm file:font-semibold"
                                        />
                                    </div>
                                </Field>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="Banco" error={errors.qr_bank}>
                                        <Input name="qr_bank" defaultValue={settings.qr_bank} maxLength={100} />
                                    </Field>
                                    <Field label="Titular" error={errors.qr_holder}>
                                        <Input name="qr_holder" defaultValue={settings.qr_holder} maxLength={150} />
                                    </Field>
                                </div>

                                <Field
                                    label="Nota para la clienta"
                                    error={errors.qr_note}
                                    hint="Una línea corta: «Pon tu código de cita en el detalle»."
                                >
                                    <Textarea name="qr_note" defaultValue={settings.qr_note} rows={2} maxLength={200} />
                                </Field>
                            </div>
                        </Card>

                        <Card title="Agenda y comisiones" className="lg:col-span-2">
                            <div className="grid gap-4 md:grid-cols-3">
                                <Field
                                    label="Horarios cada"
                                    error={errors.slot_step_minutes}
                                    hint="Cada cuánto la página ofrece un turno libre."
                                >
                                    <Select name="slot_step_minutes" defaultValue={String(settings.slot_step_minutes)}>
                                        <option value="15">15 minutos</option>
                                        <option value="30">30 minutos</option>
                                    </Select>
                                </Field>

                                <Field
                                    label="La seña espera (minutos)"
                                    error={errors.deposit_hold_minutes}
                                    hint="Pasado ese rato sin comprobante, el horario se libera solo."
                                >
                                    <Input
                                        name="deposit_hold_minutes"
                                        type="number"
                                        min="10"
                                        max="1440"
                                        defaultValue={String(settings.deposit_hold_minutes)}
                                        required
                                    />
                                </Field>

                                <Field
                                    label="Anticipo mínimo (Bs)"
                                    error={errors.min_deposit}
                                    hint="Toda cita se agenda con anticipo: la seña del servicio, nunca menos que esto."
                                >
                                    <Input
                                        name="min_deposit"
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        defaultValue={settings.min_deposit}
                                        required
                                    />
                                </Field>

                                <Field
                                    label="La comisión se calcula sobre"
                                    error={errors.commission_base}
                                    hint="Sobre lo cobrado, la rebaja la comparten; sobre el precio de lista, la paga el salón."
                                >
                                    <Select name="commission_base" defaultValue={settings.commission_base}>
                                        <option value="net">Lo que la clienta pagó (neto)</option>
                                        <option value="gross">El precio de lista (bruto)</option>
                                    </Select>
                                </Field>
                            </div>

                            <div className="mt-4 grid gap-4 md:grid-cols-3">
                                <Field
                                    label="Pago por modelo (Bs)"
                                    error={errors.model_commission}
                                    hint="Lo que gana la especialista cuando la modelo no paga."
                                >
                                    <Input
                                        name="model_commission"
                                        type="number"
                                        inputMode="decimal"
                                        min="0"
                                        step="0.01"
                                        defaultValue={settings.model_commission}
                                        required
                                    />
                                </Field>
                                <Field label="La semana de pago empieza el" error={errors.pay_week_start}>
                                    <Select name="pay_week_start" defaultValue={String(settings.pay_week_start)}>
                                        {weekdays.map((day, index) => (
                                            <option key={day} value={index}>
                                                {day}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field
                                    label="Grupo de WhatsApp del equipo"
                                    error={errors.whatsapp_group}
                                    hint="El enlace de invitación, para pegar la agenda."
                                >
                                    <Input
                                        name="whatsapp_group"
                                        type="url"
                                        defaultValue={settings.whatsapp_group}
                                        placeholder="https://chat.whatsapp.com/…"
                                    />
                                </Field>
                            </div>

                            <div className="mt-5 border-t border-ink/15 pt-4">
                                <Button type="submit" variant="primary" disabled={processing}>
                                    <QrCode className="size-4" aria-hidden />
                                    {processing ? 'Guardando…' : 'Guardar ajustes'}
                                </Button>
                            </div>
                        </Card>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
