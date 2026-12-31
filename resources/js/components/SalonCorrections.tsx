import { Link } from '@inertiajs/react';
import { Badge, Card } from '@/components/ui';
import { dateTime, money } from '@/lib/format';
import { methodLabels, quantity, salonDay } from '@/lib/salon';
import type { AuditLog, SalonSnapshot } from '@/types';

const scopeLabels: Record<string, string> = {
    all: 'Administrador general',
    salon: 'Administradora',
    salon_cashier: 'Cajera',
};

function parse(json: string): SalonSnapshot | null {
    try {
        return JSON.parse(json) as SalonSnapshot;
    } catch {
        return null;
    }
}

/** Una atención en una línea: lo que se hizo, con quién, cuánto y cómo pagó. */
function summary(snapshot: SalonSnapshot | null): {
    services: string;
    money: string;
    payments: string;
    dye: string;
    sold: string;
} {
    if (!snapshot) {
        return { services: '—', money: '—', payments: '—', dye: '—', sold: '—' };
    }

    return {
        services: snapshot.items.map((item) => `${item.service} (${item.stylist}) ${money(item.price)}`).join(', '),
        money:
            Number(snapshot.discount) > 0
                ? `Total ${money(snapshot.total)} · descuento ${money(snapshot.discount)}${snapshot.discount_reason ? ` (${snapshot.discount_reason})` : ''}`
                : `Total ${money(snapshot.total)}`,
        payments:
            snapshot.payments
                .map(
                    (payment) =>
                        `${methodLabels[payment.method] ?? payment.method} ${money(payment.amount)} · caja del ${salonDay(payment.paid_date)}`,
                )
                .join(' + ') || 'Sin pagos',
        dye:
            (snapshot.dye ?? [])
                .map((line) => `${line.product} ${quantity(Number(line.quantity), line.unit)}`)
                .join(', ') || 'Nada',
        sold:
            (snapshot.sold ?? [])
                .map((line) => `${line.product} ${quantity(Number(line.quantity), line.unit)} ${money(line.amount)}`)
                .join(', ') || 'Nada',
    };
}

/** Lo que cambió de una atención, antes y después, con quién lo hizo y por qué. */
/** Una cita reagendada: de cuándo y con quién a cuándo y con quién. */
function schedule(json: string): string {
    try {
        const moved = JSON.parse(json) as { date: string; start: string; stylist: string };

        return `${salonDay(moved.date)} ${moved.start} con ${moved.stylist}`;
    } catch {
        return '—';
    }
}

export function CorrectionEntry({ log, showSubject = false }: { log: AuditLog; showSubject?: boolean }) {
    const moved = log.action === 'salon_reschedule';
    const before = summary(parse(moved ? '' : log.before));
    const after = summary(parse(moved ? '' : log.after));
    const rows: { label: string; before: string; after: string }[] = [
        ...(moved ? [{ label: 'Horario', before: schedule(log.before), after: schedule(log.after) }] : []),
        { label: 'Servicios', before: before.services, after: after.services },
        { label: 'Montos', before: before.money, after: after.money },
        { label: 'Pagos', before: before.payments, after: after.payments },
        { label: 'Tinte usado', before: before.dye, after: after.dye },
        { label: 'Productos', before: before.sold, after: after.sold },
    ];

    return (
        <div className="space-y-3 py-4">
            <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="min-w-0">
                    {showSubject &&
                        (log.subject_type === 'salon_sale' ? (
                            <p className="font-semibold">
                                {log.subject_label} <Badge tone="thread">Anulada</Badge>
                            </p>
                        ) : (
                            <Link
                                href={`/salon/appointments/${log.subject_id}`}
                                className="font-semibold hover:underline"
                            >
                                {log.subject_label}
                            </Link>
                        ))}
                    <p className={showSubject ? 'text-sm text-ink-soft' : 'font-semibold'}>
                        {log.user_name} · {dateTime(log.created_at)}
                    </p>
                    <p className="text-xs text-ink-soft">
                        {log.user_email}
                        {log.ip_address ? ` · IP ${log.ip_address}` : ''}
                    </p>
                </div>
                <Badge tone={log.user_scope === 'salon_cashier' ? 'ochre' : 'denim'}>
                    {scopeLabels[log.user_scope ?? ''] ?? 'Administración'}
                </Badge>
            </div>

            <p className="border-l-2 border-ink/25 pl-3 text-sm italic">«{log.reason}»</p>

            <dl className="space-y-2 text-sm">
                {rows
                    .filter((row) => row.before !== row.after)
                    .map((row) => (
                        <div key={row.label} className="grid gap-1 sm:grid-cols-[6rem_1fr]">
                            <dt className="font-semibold text-ink-soft">{row.label}</dt>
                            <dd className="space-y-0.5">
                                <p className="text-thread-dark line-through decoration-thread/50">{row.before}</p>
                                <p className="text-moss">{row.after}</p>
                            </dd>
                        </div>
                    ))}
            </dl>
        </div>
    );
}

export function CorrectionHistory({ corrections }: { corrections: AuditLog[] }) {
    return (
        <Card title={`Historial de cambios · ${corrections.length}`}>
            <ul className="divide-y divide-ink/10">
                {corrections.map((log) => (
                    <li key={log.id}>
                        <CorrectionEntry log={log} />
                    </li>
                ))}
            </ul>
        </Card>
    );
}
