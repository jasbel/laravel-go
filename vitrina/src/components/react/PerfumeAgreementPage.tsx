import { CheckCircle2, Clock3, MessageCircle, XCircle } from 'lucide-react';
import { day, money, whatsappTo } from '../../lib/format';
import type { AgreementView, PerfumeConfig } from '../../lib/types';
import PerfumeCheckout from './PerfumeCheckout';

type Props = {
    agreement: AgreementView;
    config: PerfumeConfig;
};

export default function PerfumeAgreementPage({ agreement, config }: Props) {
    const wa = whatsappTo(
        config.whatsapp,
        `Hola, tengo una consulta sobre mi acuerdo de perfumería ${agreement.code}.`,
    );

    if (agreement.redeemable) {
        return (
            <div>
                <div className="border-b border-moss/30 bg-moss/10 px-4 py-4 sm:px-6">
                    <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 text-sm">
                        <p className="flex items-center gap-2 font-semibold text-moss">
                            <CheckCircle2 className="size-5 shrink-0" aria-hidden />
                            {agreement.status === 'countered'
                                ? `Contraoferta lista (${agreement.code}): precio especial de ${money(agreement.agreed_total)}`
                                : `Precio acordado activo (${agreement.code}): ahorras ${money(agreement.discount_amount)}`}
                        </p>
                        {agreement.expires_at && (
                            <span className="text-xs font-semibold text-ink-soft">
                                Válido hasta el {day(agreement.expires_at)}
                            </span>
                        )}
                    </div>
                    {agreement.seller_note && (
                        <p className="mx-auto mt-1.5 max-w-6xl text-xs text-ink">
                            Nota: {agreement.seller_note}
                        </p>
                    )}
                </div>

                <PerfumeCheckout config={config} fixedAgreement={agreement} />
            </div>
        );
    }

    return (
        <div className="mx-auto max-w-xl px-4 py-16 text-center sm:px-6 sm:py-24">
            {agreement.status === 'pending' ? (
                <Clock3 className="mx-auto size-12 text-ochre" aria-hidden />
            ) : agreement.status === 'redeemed' ? (
                <CheckCircle2 className="mx-auto size-12 text-moss" aria-hidden />
            ) : (
                <XCircle className="mx-auto size-12 text-ink-soft" aria-hidden />
            )}

            <p className="mt-4 font-mono text-xs font-semibold tracking-wider text-ink-soft uppercase">
                {agreement.code}
            </p>
            <h1 className="mt-1 font-display text-3xl font-extrabold tracking-tight sm:text-4xl">
                {agreement.status === 'pending'
                    ? 'Tu propuesta está en revisión'
                    : agreement.status === 'redeemed'
                      ? 'Este acuerdo ya fue utilizado'
                      : agreement.status === 'expired'
                        ? 'Este enlace de rebaja venció'
                        : agreement.status === 'rejected'
                          ? 'Propuesta no aceptada'
                          : 'Acuerdo cancelado'}
            </h1>
            <p className="mt-3 text-ink-soft">
                {agreement.status === 'pending'
                    ? 'Te avisaremos por WhatsApp apenas lo aprobemos o te enviemos una contraoferta.'
                    : agreement.status === 'redeemed'
                      ? 'Este precio especial ya se aplicó a tu pedido.'
                      : 'Si sigues interesado en estos perfumes en Cochabamba, escríbenos por WhatsApp y armamos un nuevo acuerdo.'}
            </p>
            {agreement.seller_note && (
                <p className="mt-4 border border-ink/15 bg-linen/50 px-4 py-3 text-sm text-ink">
                    {agreement.seller_note}
                </p>
            )}

            <div className="mt-8 flex flex-wrap justify-center gap-3">
                {wa && (
                    <a href={wa} target="_blank" rel="noreferrer" className="btn btn-whatsapp w-full sm:w-auto">
                        <MessageCircle className="size-5" aria-hidden />
                        Escribir por WhatsApp
                    </a>
                )}
                <a href="/perfumes" className="btn btn-secondary w-full sm:w-auto">
                    Ver catálogo de perfumes
                </a>
            </div>
        </div>
    );
}
