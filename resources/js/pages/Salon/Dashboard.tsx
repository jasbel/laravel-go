import { usePage } from '@inertiajs/react';
import { CalendarDays, ImageIcon, Receipt, Scissors, Wallet, Bell } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, PageHeader, Stat } from '@/components/ui';
import { money } from '@/lib/format';
import { addDays, clock, productLabel, salonDay, statusLabels, statusTones, stockLabel } from '@/lib/salon';
import type { SalonAppointment, SalonPayment, SalonProduct, SalonReport, SalonSettings, SalonStylist } from '@/types';

type Props = {
    today: string;
    settings: SalonSettings;
    appointments: SalonAppointment[];
    reviews: SalonPayment[];
    stylists: SalonStylist[];
    report: SalonReport;
    /** Los tintes que llegaron a su mínimo. */
    lowStock: SalonProduct[];
};

export default function Dashboard({ today, settings, appointments, reviews, stylists, report, lowStock }: Props) {
    const { cash, salonNotices } = usePage().props;
    const salonCash = cash.some((register) => register.section === 'salon');

    return (
        <AppLayout title="Panel del salón">
            <PageHeader
                title={settings.name}
                description={`Lo que pasa hoy, ${salonDay(today)}.`}
                actions={
                    <>
                        <Button href="/salon/notices">
                            <Bell className="size-4" aria-hidden />
                            Avisos{salonNotices > 0 && ` (${salonNotices})`}
                        </Button>
                        <Button href="/salon/agenda" variant="primary">
                            <CalendarDays className="size-4" aria-hidden />
                            Agenda
                        </Button>
                        <Button href={`/salon/agenda?date=${addDays(today, 1)}&image=1`}>
                            <ImageIcon className="size-4" aria-hidden />
                            Imagen de mañana
                        </Button>
                        <Button href="/salon/expenses">
                            <Receipt className="size-4" aria-hidden />
                            Egreso
                        </Button>
                        {salonCash && (
                            <Button href="/salon/balance">
                                <Wallet className="size-4" aria-hidden />
                                Cerrar caja
                            </Button>
                        )}
                    </>
                }
            />

            <div className="mb-6 grid grid-cols-2 gap-4 md:grid-cols-4">
                <Stat label="Citas hoy" value={appointments.length} to="/salon/agenda" />
                <Stat
                    label="Cobrado hoy"
                    value={money(Number(report.cash_in) + Number(report.bank_in))}
                    to={salonCash ? '/salon/balance' : undefined}
                />
                <Stat label="Comisiones hoy" value={money(report.commissions_generated)} to="/salon/commissions" />
                <Stat
                    label="Utilidad neta hoy"
                    value={money(report.net_profit)}
                    to={salonCash ? '/salon/balance' : undefined}
                />
            </div>

            <div className="grid items-start gap-6 lg:grid-cols-2">
                <Card
                    title="Citas de hoy"
                    actions={
                        <Button href="/salon/agenda" size="sm">
                            Ver agenda
                        </Button>
                    }
                >
                    {appointments.length === 0 ? (
                        <EmptyState
                            title="Hoy no hay citas"
                            hint="Las reservas de la página y las que cargues a mano aparecen aquí en orden de hora."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {appointments.map((appointment) => (
                                <li key={appointment.id} className="flex items-start justify-between gap-3 py-3">
                                    <div className="min-w-0">
                                        <p className="font-semibold tabular-nums">
                                            {clock(appointment.start_min)} · {appointment.client_name}
                                        </p>
                                        <p className="mt-0.5 text-sm text-ink-soft">
                                            {appointment.stylist?.name ?? 'Sin especialista'} ·{' '}
                                            {money(appointment.total)}
                                        </p>
                                    </div>
                                    <Badge tone={statusTones[appointment.status]}>
                                        {statusLabels[appointment.status]}
                                    </Badge>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>

                <Card title="Señas esperando revisión">
                    {reviews.length === 0 ? (
                        <EmptyState
                            title="Nada por revisar"
                            hint="Cuando una clienta suba el comprobante de su seña, aparecerá aquí para que lo verifiques."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {reviews.map((payment) => (
                                <li key={payment.id} className="flex items-start justify-between gap-3 py-3">
                                    <div className="min-w-0">
                                        <p className="font-semibold">{payment.appointment?.client_name ?? 'Clienta'}</p>
                                        <p className="mt-0.5 text-sm text-ink-soft">
                                            {payment.appointment?.code} · {money(payment.amount)}
                                        </p>
                                    </div>
                                    {payment.appointment && (
                                        <Button size="sm" href={`/salon/appointments/${payment.appointment_id}`}>
                                            Revisar
                                        </Button>
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>

            {lowStock.length > 0 && (
                <Card
                    title="Tintes por acabarse"
                    className="mt-6"
                    actions={
                        <Button href="/salon/products" size="sm">
                            Ver inventario
                        </Button>
                    }
                >
                    <ul className="divide-y divide-ink/10">
                        {lowStock.map((product) => (
                            <li key={product.id} className="flex items-center justify-between gap-3 py-2">
                                <span className="font-semibold">{productLabel(product)}</span>
                                <span
                                    className={`tabular-nums ${Number(product.stock) < 0 ? 'font-semibold text-thread-dark' : 'text-ink-soft'}`}
                                >
                                    {stockLabel(product)}
                                </span>
                            </li>
                        ))}
                    </ul>
                </Card>
            )}

            {stylists.length === 0 && (
                <Card className="mt-6">
                    <EmptyState
                        title="Falta cargar el equipo"
                        hint="Agrega a las especialistas con su horario y los servicios que ofrecen: sin eso la página no puede tomar reservas."
                    >
                        <div className="mt-3 flex flex-wrap gap-2">
                            <Button href="/salon/stylists" variant="primary">
                                <Scissors className="size-4" aria-hidden />
                                Cargar especialistas
                            </Button>
                            <Button href="/salon/services">Cargar servicios</Button>
                        </div>
                    </EmptyState>
                </Card>
            )}
        </AppLayout>
    );
}
