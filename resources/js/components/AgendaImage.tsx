import { Copy, Download, MessageCircle, Share2 } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Button, Card } from '@/components/ui';
import { money } from '@/lib/format';
import { clock, outingTeam, salonDay } from '@/lib/salon';
import type { SalonAppointment, SalonBlock, SalonOuting } from '@/types';

const WIDTH = 900;
const PADDING = 40;

type Row = { text: string; size: number; bold?: boolean; color?: string; gap?: number };

function rowsOf(
    date: string,
    title: string,
    appointments: SalonAppointment[],
    outings: SalonOuting[],
    blocks: SalonBlock[],
    showPhone: boolean,
    showMoney: boolean,
): Row[] {
    const rows: Row[] = [
        { text: title, size: 34, bold: true },
        { text: salonDay(date), size: 26, color: '#555555' },
    ];
    const active = appointments
        .filter((appointment) => !['cancelled', 'expired', 'no_show'].includes(appointment.status))
        .sort((a, b) => a.start_min - b.start_min);
    const groups = new Map<string, SalonAppointment[]>();
    for (const appointment of active) {
        const name = appointment.stylist?.name ?? 'Sin especialista';
        groups.set(name, [...(groups.get(name) ?? []), appointment]);
    }

    for (const [name, group] of groups) {
        rows.push({ text: name, size: 28, bold: true, gap: 26 });
        for (const appointment of group) {
            rows.push({
                text: `${clock(appointment.start_min)}–${clock(appointment.end_min)}  ${appointment.client_name}${appointment.person_label ? ` (${appointment.person_label})` : ''}`,
                size: 24,
                bold: true,
                gap: 12,
            });
            const services = (appointment.items ?? [])
                .filter((item) => !item.is_assistant)
                .map((item) => item.service_name)
                .join(', ');
            rows.push({ text: services || 'Sin servicios', size: 22 });
            if (appointment.outing) {
                rows.push({ text: `A domicilio: ${appointment.outing.address}`, size: 22 });
            }
            if (showPhone && appointment.client_phone) {
                rows.push({ text: `Cel. ${appointment.client_phone}`, size: 22, color: '#555555' });
            }
            if (showMoney && appointment.package_booking_id) {
                rows.push({ text: 'Paquete: se cobra aparte', size: 22, color: '#555555' });
            } else if (showMoney) {
                const balance = Math.max(Number(appointment.total) - Number(appointment.paid_amount), 0);
                rows.push({
                    text: `Total ${money(appointment.total)} · falta ${money(balance)}`,
                    size: 22,
                    color: '#555555',
                });
            }
        }
    }
    if (groups.size === 0) {
        rows.push({ text: 'Sin citas agendadas.', size: 24, gap: 26 });
    }

    if (outings.length > 0 || blocks.length > 0) {
        rows.push({ text: 'No disponibles', size: 28, bold: true, gap: 26 });
        for (const outing of outings) {
            rows.push({
                text: `${clock(outing.from_min)}–${clock(outing.to_min)}  A domicilio: ${outingTeam(outing)}`,
                size: 22,
                gap: 8,
            });
        }
        for (const block of blocks) {
            const when =
                block.start_min === null || block.end_min === null
                    ? 'Todo el día'
                    : `${clock(block.start_min)}–${clock(block.end_min)}`;
            rows.push({ text: `${when}  ${block.stylist?.name ?? 'Todo el salón'}`, size: 22, gap: 8 });
        }
    }

    return rows;
}

/** Parte un texto largo en los renglones que entran en el ancho. */
function wrap(context: CanvasRenderingContext2D, text: string): string[] {
    const lines: string[] = [];
    let line = '';
    for (const word of text.split(' ')) {
        const next = line ? `${line} ${word}` : word;
        if (line && context.measureText(next).width > WIDTH - PADDING * 2) {
            lines.push(line);
            line = word;
        } else {
            line = next;
        }
    }

    return [...lines, line];
}

function draw(canvas: HTMLCanvasElement, rows: Row[]) {
    const context = canvas.getContext('2d');
    if (!context) {
        return;
    }
    const font = (row: Row) => `${row.bold ? '700' : '400'} ${row.size}px system-ui, sans-serif`;
    const laid = rows.flatMap((row) => {
        context.font = font(row);

        return wrap(context, row.text).map((text, index) => ({ ...row, text, gap: index === 0 ? row.gap : 0 }));
    });

    canvas.width = WIDTH;
    canvas.height = laid.reduce((height, row) => height + row.size * 1.4 + (row.gap ?? 0), PADDING * 2);
    context.fillStyle = '#ffffff';
    context.fillRect(0, 0, canvas.width, canvas.height);
    context.textBaseline = 'top';

    let y = PADDING;
    for (const row of laid) {
        y += row.gap ?? 0;
        context.font = font(row);
        context.fillStyle = row.color ?? '#1a1a1a';
        context.fillText(row.text, PADDING, y);
        y += row.size * 1.4;
    }
}

/**
 * La agenda de un día como imagen para el grupo de WhatsApp. Se dibuja en el
 * navegador: copiar y abrir el grupo van en dos toques, y la persona pega.
 */
export default function AgendaImage({
    date,
    title,
    appointments,
    outings,
    blocks,
    group,
}: {
    date: string;
    title: string;
    appointments: SalonAppointment[];
    outings: SalonOuting[];
    blocks: SalonBlock[];
    group: string;
}) {
    const canvas = useRef<HTMLCanvasElement>(null);
    const [showPhone, setShowPhone] = useState(false);
    const [showMoney, setShowMoney] = useState(false);
    const [notice, setNotice] = useState('');
    const canCopy = typeof ClipboardItem !== 'undefined' && 'clipboard' in navigator && 'write' in navigator.clipboard;
    const canShare = 'share' in navigator;
    const file = `agenda-${date}.png`;

    useEffect(() => {
        if (canvas.current) {
            draw(canvas.current, rowsOf(date, title, appointments, outings, blocks, showPhone, showMoney));
        }
    }, [date, title, appointments, outings, blocks, showPhone, showMoney]);

    function blob(): Promise<Blob> {
        return new Promise((resolve, reject) =>
            canvas.current?.toBlob((image) => (image ? resolve(image) : reject(new Error('sin imagen'))), 'image/png'),
        );
    }

    async function copy() {
        try {
            // Safari exige entregar la promesa dentro del mismo toque.
            await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob() })]);
            setNotice('Imagen copiada. Abre el grupo y pégala.');
        } catch {
            setNotice('Este navegador no dejó copiarla. Usa Compartir o Descargar.');
        }
    }

    async function share() {
        try {
            await navigator.share({ files: [new File([await blob()], file, { type: 'image/png' })] });
        } catch {
            setNotice('No se compartió. Puedes descargarla.');
        }
    }

    async function download() {
        const url = URL.createObjectURL(await blob());
        const link = document.createElement('a');
        link.href = url;
        link.download = file;
        link.click();
        URL.revokeObjectURL(url);
    }

    return (
        <Card title={`Imagen de la agenda · ${salonDay(date)}`} className="mb-5">
            <div className="flex flex-wrap gap-4 text-sm">
                <label className="flex min-h-11 items-center gap-2">
                    <input
                        type="checkbox"
                        checked={showPhone}
                        onChange={(event) => setShowPhone(event.target.checked)}
                    />
                    Con celular
                </label>
                <label className="flex min-h-11 items-center gap-2">
                    <input
                        type="checkbox"
                        checked={showMoney}
                        onChange={(event) => setShowMoney(event.target.checked)}
                    />
                    Con precio y saldo
                </label>
            </div>
            <canvas ref={canvas} className="my-3 max-h-96 w-auto max-w-full border border-ink/15" />
            <div className="flex flex-wrap gap-2">
                {canCopy && (
                    <Button variant="primary" onClick={copy}>
                        <Copy className="size-4" aria-hidden />
                        1. Copiar imagen
                    </Button>
                )}
                {group ? (
                    <a
                        href={group}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex min-h-11 items-center gap-2 border border-ink/25 px-4 text-sm font-semibold hover:border-ink"
                    >
                        <MessageCircle className="size-4" aria-hidden />
                        2. Abrir grupo
                    </a>
                ) : (
                    <p className="self-center text-sm text-ink-soft">
                        Pega el enlace del grupo en Ajustes para abrirlo desde aquí.
                    </p>
                )}
                {canShare && (
                    <Button onClick={share}>
                        <Share2 className="size-4" aria-hidden />
                        Compartir
                    </Button>
                )}
                <Button variant="ghost" onClick={download}>
                    <Download className="size-4" aria-hidden />
                    Descargar
                </Button>
            </div>
            {notice && <p className="mt-2 text-sm font-semibold">{notice}</p>}
        </Card>
    );
}
