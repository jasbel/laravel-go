import { Link, router } from '@inertiajs/react';
import { Check, MessageCircle } from 'lucide-react';
import type { ReactNode } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { Button, Card, EmptyState, PageHeader } from '@/components/ui';
import { money, whatsapp } from '@/lib/format';
import { clock, outingTeam, salonDay } from '@/lib/salon';
import type { SalonNoticeAppointment, SalonNotices } from '@/types';

type Props = { notices: SalonNotices; salon: string };

type Kind = 'seen' | 'reminder' | 'stylist' | 'released';

const mark = (appointment: SalonNoticeAppointment, kind: Kind) =>
    router.post(`/salon/appointments/${appointment.id}/notices`, { kind }, { preserveScroll: true });

const when = (appointment: SalonNoticeAppointment) =>
    `${salonDay(appointment.appointment_date)} a las ${clock(appointment.start_min)}`;

const services = (appointment: SalonNoticeAppointment) =>
    (appointment.items ?? [])
        .filter((item) => !item.is_assistant)
        .map((item) => item.service_name)
        .join(', ');

export default function Index({ notices, salon }: Props) {
    const empty =
        notices.new_bookings.length +
            notices.vouchers.length +
            notices.reminders.length +
            notices.stylists.length +
            notices.released.length ===
        0;

    return (
        <AppLayout title="Avisos">
            <PageHeader
                title="Avisos"
                description="Lo que falta mirar o mandar. El botón abre WhatsApp con el mensaje escrito: tú lo envías."
            />

            {empty && (
                <Card>
                    <EmptyState title="Todo al día" hint="Cuando haya algo que avisar, aparece aquí." />
                </Card>
            )}

            <div className="space-y-6">
                {notices.vouchers.length > 0 && (
                    <Card title="Comprobantes por revisar">
                        <ul className="divide-y divide-ink/10">
                            {notices.vouchers.map((payment) => (
                                <li key={payment.id} className="flex items-center justify-between gap-3 py-3">
                                    <span className="min-w-0">
                                        <span className="block font-semibold">{payment.appointment?.client_name}</span>
                                        <span className="block text-sm text-ink-soft">
                                            {payment.appointment?.code} · {money(payment.amount)}
                                        </span>
                                    </span>
                                    <Button size="sm" href={`/salon/appointments/${payment.appointment_id}`}>
                                        Revisar
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    </Card>
                )}

                <Section title="Reservas nuevas" appointments={notices.new_bookings}>
                    {(appointment) => (
                        <Notice
                            appointment={appointment}
                            kind="seen"
                            phone={appointment.client_phone}
                            message={`Hola ${appointment.client_name}, recibimos tu reserva en ${salon} para el ${when(appointment)}.`}
                            title={appointment.client_name}
                            detail={`${services(appointment)} · ${appointment.stylist?.name ?? ''}`}
                            done="Visto"
                        />
                    )}
                </Section>

                <Section title="Recordar citas de mañana" appointments={notices.reminders}>
                    {(appointment) => (
                        <Notice
                            appointment={appointment}
                            kind="reminder"
                            phone={appointment.client_phone}
                            message={`Hola ${appointment.client_name}, te recordamos tu cita en ${salon} mañana ${when(appointment)}: ${services(appointment)}.`}
                            title={appointment.client_name}
                            detail={`${services(appointment)} · ${appointment.stylist?.name ?? ''}`}
                            done="Ya avisé"
                        />
                    )}
                </Section>

                <Section title="Avisar a especialistas" appointments={notices.stylists}>
                    {(appointment) => {
                        const cancelled = appointment.status === 'cancelled';
                        const name = appointment.stylist?.name ?? 'Especialista';
                        const text = cancelled
                            ? `se canceló la cita del ${when(appointment)} (${appointment.client_name}).`
                            : `tienes cita el ${when(appointment)}: ${appointment.client_name}, ${services(appointment)}.`;

                        const outing = appointment.outing;
                        const away =
                            outing && !cancelled
                                ? ` Es a domicilio: ${outing.address}. Salen ${clock(outing.from_min)}, vuelven ${clock(outing.to_min)}. Van ${outingTeam(outing)}.`
                                : '';
                        const others = (outing?.stylists ?? []).filter(
                            (member) => member.stylist_id !== appointment.stylist_id,
                        );

                        const notice = (
                            <Notice
                                appointment={appointment}
                                kind="stylist"
                                phone={appointment.stylist?.phone}
                                message={`Hola ${name}, ${text}${away}`}
                                title={cancelled ? `${name} · cancelada` : name}
                                detail={`${appointment.client_name} · ${services(appointment)}`}
                                done="Ya avisé"
                            />
                        );

                        // Al resto del equipo se le avisa antes de dar el aviso por hecho.
                        return (
                            <>
                                {notice}
                                {others.length > 0 && (
                                    <div className="mt-2 flex flex-wrap gap-2">
                                        {others.map((member) => {
                                            const link = whatsapp(
                                                member.stylist?.phone,
                                                `Hola ${member.stylist?.name}, ${text}${away}`,
                                            );

                                            return link ? (
                                                <Button key={member.id} size="sm" href={link}>
                                                    <MessageCircle className="size-4" aria-hidden />
                                                    {member.stylist?.name}
                                                </Button>
                                            ) : null;
                                        })}
                                    </div>
                                )}
                            </>
                        );
                    }}
                </Section>

                <Section title="Avisar que ya no les toca" appointments={notices.released}>
                    {(appointment) => (
                        <Notice
                            appointment={appointment}
                            kind="released"
                            phone={appointment.moved_from?.phone}
                            message={`Hola ${appointment.moved_from?.name ?? ''}, la cita de ${appointment.client_name} pasó a ${appointment.stylist?.name ?? 'otra persona'}: ya no la tienes.`}
                            title={appointment.moved_from?.name ?? 'Especialista'}
                            detail={`${appointment.client_name} pasó a ${appointment.stylist?.name ?? 'otra'}`}
                            done="Ya avisé"
                        />
                    )}
                </Section>
            </div>
        </AppLayout>
    );
}

function Section({
    title,
    appointments,
    children,
}: {
    title: string;
    appointments: SalonNoticeAppointment[];
    children: (appointment: SalonNoticeAppointment) => ReactNode;
}) {
    if (appointments.length === 0) {
        return null;
    }

    return (
        <Card title={title}>
            <ul className="divide-y divide-ink/10">
                {appointments.map((appointment) => (
                    <li key={appointment.id} className="py-3">
                        {children(appointment)}
                    </li>
                ))}
            </ul>
        </Card>
    );
}

function Notice({
    appointment,
    kind,
    phone,
    message,
    title,
    detail,
    done,
}: {
    appointment: SalonNoticeAppointment;
    kind: Kind;
    phone: string | null | undefined;
    message: string;
    title: string;
    detail: string;
    done: string;
}) {
    const chat = whatsapp(phone, message);

    return (
        <div className="flex flex-wrap items-center justify-between gap-3">
            <Link href={`/salon/appointments/${appointment.id}`} className="min-w-0 hover:underline">
                <span className="block font-semibold">{title}</span>
                <span className="block text-sm text-ink-soft">{when(appointment)}</span>
                <span className="block text-sm text-ink-soft">{detail}</span>
                {!chat && <span className="block text-xs font-semibold text-thread-dark">Sin celular anotado</span>}
            </Link>
            <span className="flex gap-2">
                <Button size="sm" variant="ghost" onClick={() => mark(appointment, kind)}>
                    <Check className="size-4" aria-hidden />
                    {done}
                </Button>
                {chat && (
                    // Abre el chat y marca el aviso con el mismo toque.
                    <a
                        href={chat}
                        target="_blank"
                        rel="noreferrer"
                        onClick={() => mark(appointment, kind)}
                        className="inline-flex min-h-9 items-center gap-2 border border-ink/20 px-3 text-xs font-semibold"
                    >
                        <MessageCircle className="size-4" aria-hidden />
                        WhatsApp
                    </a>
                )}
            </span>
        </div>
    );
}
