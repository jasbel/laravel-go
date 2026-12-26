import { Form } from '@inertiajs/react';
import { MessageCircle, Save } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, Textarea } from '@/components/ui';
import { dateTime, money, whatsapp } from '@/lib/format';
import { clock, salonDay, statusLabels, statusTones } from '@/lib/salon';
import type { SalonAppointment, SalonClient } from '@/types';

type Props = {
    client: SalonClient;
    appointments: SalonAppointment[];
};

export default function Show({ client, appointments }: Props) {
    const chat = whatsapp(client.phone, `Hola ${client.name}, te escribimos del salón.`);
    const spent = appointments
        .filter((appointment) => appointment.status === 'completed')
        .reduce((total, appointment) => total + Number(appointment.total), 0);

    return (
        <AppLayout title={`Ficha de ${client.name}`}>
            <PageHeader
                title={client.name}
                description={`${client.phone} · ${appointments.length} citas · ${money(spent.toFixed(2))} en atenciones`}
                actions={
                    <>
                        {chat && (
                            <Button href={chat}>
                                <MessageCircle className="size-4" aria-hidden />
                                WhatsApp
                            </Button>
                        )}
                        <Button href="/salon/clients">Volver a clientas</Button>
                    </>
                }
            />

            <div className="grid items-start gap-6 lg:grid-cols-[1.4fr_1fr]">
                <Card title="Historial de citas">
                    {appointments.length === 0 ? (
                        <EmptyState
                            title="Sin citas todavía"
                            hint="Cuando reserve o la anotes en la agenda, la cita aparece aquí."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {appointments.map((appointment) => (
                                <li key={appointment.id} className="flex items-start justify-between gap-3 py-3">
                                    <div className="min-w-0">
                                        <p className="font-semibold tabular-nums">
                                            {salonDay(appointment.appointment_date)} · {clock(appointment.start_min)}
                                        </p>
                                        <p className="mt-0.5 text-sm text-ink-soft">
                                            {appointment.stylist?.name ?? 'Sin especialista'} ·{' '}
                                            {appointment.items?.map((item) => item.service_name).join(', ') ||
                                                'Servicios no guardados'}
                                        </p>
                                        {appointment.notes && (
                                            <p className="mt-0.5 text-sm text-ink-soft">{appointment.notes}</p>
                                        )}
                                    </div>
                                    <div className="shrink-0 text-right">
                                        <p className="font-semibold tabular-nums">{money(appointment.total)}</p>
                                        <Badge tone={statusTones[appointment.status]}>
                                            {statusLabels[appointment.status]}
                                        </Badge>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>

                <div className="space-y-6">
                    <Card title="La clienta">
                        <dl className="space-y-2 text-sm">
                            <Row label="Celular">{client.phone}</Row>
                            <Row label="Visitas">{client.visits_count}</Row>
                            <Row label="No fue">{client.no_shows_count} veces</Row>
                            {client.last_visit_at && <Row label="Última visita">{dateTime(client.last_visit_at)}</Row>}
                        </dl>
                    </Card>

                    <Card title="Ficha técnica">
                        <Form action={`/salon/clients/${client.id}`} method="patch">
                            {({ errors, processing }) => (
                                <div className="space-y-4">
                                    <Field label="Nombre" error={errors.name}>
                                        <Input name="name" defaultValue={client.name} required maxLength={150} />
                                    </Field>

                                    <Field
                                        label="Notas"
                                        error={errors.notes}
                                        hint="Tintes, fórmulas, alergias, preferencias: lo que hay que saber antes de tocarle el cabello."
                                    >
                                        <Textarea
                                            name="notes"
                                            rows={6}
                                            defaultValue={client.notes ?? ''}
                                            placeholder="Rubio 7 con 20 volúmenes, le irrita el amoniaco…"
                                        />
                                    </Field>

                                    <Button type="submit" variant="primary" disabled={processing}>
                                        <Save className="size-4" aria-hidden />
                                        {processing ? 'Guardando…' : 'Guardar ficha'}
                                    </Button>
                                </div>
                            )}
                        </Form>
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}

function Row({ label, children }: { label: string; children: React.ReactNode }) {
    return (
        <div className="flex items-start justify-between gap-3">
            <dt className="text-ink-soft">{label}</dt>
            <dd className="text-right font-semibold">{children}</dd>
        </div>
    );
}
