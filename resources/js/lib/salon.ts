import { usePage } from '@inertiajs/react';
import type {
    SalonAppointmentStatus,
    SalonMethod,
    SalonProduct,
    SalonService,
    SalonSource,
    SalonStockKind,
    SalonStylist,
    SalonOuting,
} from '@/types';
import type { Tone } from '@/lib/format';

/** La hora del salón, la misma que el servidor fija en `models.SalonDate`. */
export const SALON_ZONE = 'America/La_Paz';

/** La agenda viaja en minutos desde la medianoche: 570 se lee «09:30». */
export function clock(minutes: number): string {
    const hour = Math.floor(minutes / 60);
    const minute = minutes % 60;

    return `${String(hour).padStart(2, '0')}:${String(minute).padStart(2, '0')}`;
}

/** Lee «09:30» como los 570 minutos que guarda la base. */
export function minutesOf(value: string): number {
    const [hour, minute] = value.split(':');

    return Number(hour) * 60 + Number(minute ?? 0);
}

/** Dice cuánto dura algo en el idioma del salón: «1 h 30 min». */
export function duration(minutes: number): string {
    const hours = Math.floor(minutes / 60);
    const rest = minutes % 60;
    if (hours === 0) {
        return `${rest} min`;
    }

    return rest === 0 ? `${hours} h` : `${hours} h ${rest} min`;
}

/** Una fecha «YYYY-MM-DD» del salón, escrita como la lee una persona. */
export function salonDay(date: string, options?: Intl.DateTimeFormatOptions): string {
    const [year, month, day] = date.split('-').map(Number);

    return new Intl.DateTimeFormat('es-BO', options ?? { weekday: 'long', day: 'numeric', month: 'long' }).format(
        new Date(year, month - 1, day),
    );
}

/**
 * Hoy en el salón, en el formato en que viajan las fechas. Se cuenta en la hora
 * de Bolivia, que es la que usa el servidor: con la zona del navegador, un
 * equipo con otro huso anota el gasto de la noche en el día siguiente y el
 * arqueo deja de cuadrar.
 */
export function salonToday(): string {
    return new Intl.DateTimeFormat('en-CA', { timeZone: SALON_ZONE }).format(new Date());
}

/** El primer día del mes en curso, para los informes que vienen por período. */
export function monthStart(): string {
    return salonToday().slice(0, 8) + '01';
}

/** Suma días a una fecha «YYYY-MM-DD» sin pasar por zonas horarias. */
export function addDays(date: string, days: number): string {
    const [year, month, day] = date.split('-').map(Number);
    const moved = new Date(Date.UTC(year, month - 1, day + days));

    return moved.toISOString().slice(0, 10);
}

export const statusLabels: Record<SalonAppointmentStatus, string> = {
    pending_deposit: 'Esperando seña',
    pending: 'Por confirmar',
    confirmed: 'Confirmada',
    in_progress: 'Atendiendo',
    completed: 'Atendida',
    no_show: 'No asistió',
    cancelled: 'Cancelada',
    expired: 'Vencida',
};

export const statusTones: Record<SalonAppointmentStatus, Tone> = {
    pending_deposit: 'ochre',
    pending: 'ink',
    confirmed: 'denim',
    in_progress: 'denim',
    completed: 'moss',
    no_show: 'thread',
    cancelled: 'ink',
    expired: 'ink',
};

export const sourceLabels: Record<SalonSource, string> = {
    tiktok: 'TikTok',
    facebook: 'Facebook',
    instagram: 'Instagram',
    whatsapp: 'WhatsApp',
    walkin: 'Llegó al salón',
    repeat: 'Clienta fija',
    other: 'Otro',
};

export const methodLabels: Record<SalonMethod, string> = {
    cash: 'Efectivo',
    qr: 'QR',
    transfer: 'Transferencia',
    card: 'Tarjeta',
};

export const expenseLabels: Record<string, string> = {
    insumos: 'Insumos',
    publicidad: 'Publicidad',
    alquiler: 'Alquiler',
    servicios_basicos: 'Servicios básicos',
    sueldos: 'Sueldos',
    otros: 'Otros',
};

/** Los días como los guarda la base: el índice es la columna weekday. */
export const weekdays = ['Domingo', 'Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado'];

/** El nombre del tinte como está en el estante: «Igora Royal 7.1 Rubio ceniza». */
export function productLabel(product: Pick<SalonProduct, 'brand' | 'line' | 'shade' | 'name'>): string {
    return [product.brand, product.line, product.shade, product.name].filter(Boolean).join(' ');
}

const unitNames: Record<SalonProduct['unit'], string> = { g: 'g', ml: 'ml', u: 'u' };

/** Una cantidad en la unidad del stock: «45 g». */
export function quantity(amount: number, unit: SalonProduct['unit']): string {
    const rounded = Math.round(amount * 100) / 100;

    return `${rounded.toLocaleString('es-BO')} ${unitNames[unit]}`;
}

/** Cómo se llama lo que llega y se cuenta: los tintes vienen en tubos, no todo lo demás. */
export function packageWord(product: Pick<SalonProduct, 'category' | 'unit' | 'package_size'>, count: number): string {
    const one = count === 1;
    if (product.category === 'tintes') {
        return one ? 'tubo' : 'tubos';
    }
    if (product.unit === 'u' && Number(product.package_size) === 1) {
        return one ? 'unidad' : 'unidades';
    }

    return one ? 'envase' : 'envases';
}

/** El stock como se cuenta en el estante: «3 tubos + 20 g». */
export function stockLabel(product: Pick<SalonProduct, 'category' | 'stock' | 'unit' | 'package_size'>): string {
    const stock = Number(product.stock);
    const size = Number(product.package_size);
    if (product.unit === 'u' || size <= 0) {
        return quantity(stock, product.unit);
    }
    if (stock < 0) {
        return quantity(stock, product.unit);
    }
    const packages = Math.floor(stock / size);
    const rest = Math.round((stock - packages * size) * 100) / 100;
    const label = `${packages} ${packageWord(product, packages)}`;
    if (packages === 0) {
        return quantity(rest, product.unit);
    }

    return rest > 0 ? `${label} + ${quantity(rest, product.unit)}` : label;
}

export const stockKindLabels: Record<SalonStockKind, string> = {
    purchase: 'Entrada',
    use: 'Usado en servicio',
    sale: 'Venta',
    adjust: 'Ajuste por conteo',
};

/** Quita tildes y mayúsculas para buscar: «Lucía» se encuentra con «lucia». */
export function fold(text: string): string {
    return text
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
}

/** Lo acordado con la especialista por un servicio, si está en su lista. */
export function serviceTerms(stylist: SalonStylist | undefined, serviceId: number) {
    return stylist?.services?.find((terms) => terms.service_id === serviceId);
}

/** Sin lista cargada hace todo. */
export function doesService(stylist: SalonStylist, serviceId: number): boolean {
    return !stylist.services?.length || serviceTerms(stylist, serviceId) !== undefined;
}

/**
 * Cómo gana por un servicio sin contar lo escrito en la caja, en el orden del
 * servidor: lo acordado con ella, lo del servicio y su ficha.
 */
export function principalTerms(
    stylist: SalonStylist | undefined,
    service: SalonService | undefined,
): { fixed: string | null; rate: string } {
    const terms = serviceTerms(stylist, service?.id ?? 0);
    if (terms?.commission_amount != null) {
        return { fixed: terms.commission_amount, rate: '0' };
    }
    if (terms?.commission_rate != null) {
        return { fixed: null, rate: terms.commission_rate };
    }
    if (service?.default_commission_amount != null) {
        return { fixed: service.default_commission_amount, rate: '0' };
    }

    return { fixed: null, rate: service?.default_commission_rate ?? stylist?.commission_rate ?? '0' };
}

/** Cómo gana quien asiste: lo acordado con ella por el servicio o su ficha. */
export function assistantTerms(stylist: SalonStylist | undefined, serviceId: number) {
    const terms = serviceTerms(stylist, serviceId);
    if (terms?.commission_amount != null) {
        return { fixed: terms.commission_amount, rate: '0' };
    }

    return { fixed: null, rate: terms?.commission_rate ?? stylist?.commission_rate ?? '0' };
}

/** Las comisiones son de la administradora: la cajera ni las recibe. */
export function useSeesCommissions(): boolean {
    return usePage().props.auth.user?.admin_scope !== 'salon_cashier';
}

/** Quiénes van en una salida a domicilio. */
export function outingTeam(outing: SalonOuting): string {
    return (outing.stylists ?? []).map((member) => member.stylist?.name).join(', ');
}
