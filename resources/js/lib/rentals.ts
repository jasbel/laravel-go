import type { SalonRentalPayment, SalonRentalStatus } from '@/types';

export const rentalStatus: Record<SalonRentalStatus, { label: string; tone: 'ochre' | 'denim' | 'moss' | 'ink' }> = {
    reserved: { label: 'Reservado', tone: 'ochre' },
    delivered: { label: 'Entregado', tone: 'denim' },
    returned: { label: 'Devuelto', tone: 'moss' },
    cancelled: { label: 'Cancelado', tone: 'ink' },
};

export const rentalPaymentLabels: Record<SalonRentalPayment['kind'], string> = {
    rent: 'Alquiler',
    refund: 'Devolución del alquiler',
    deposit_in: 'Garantía recibida',
    deposit_out: 'Garantía devuelta',
};
