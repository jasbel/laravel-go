import { useEffect, useRef, useState } from 'react';
import { Check, ImagePlus, Loader, RefreshCw, Sparkles, X } from 'lucide-react';
import { useCamera } from './useCamera';

type Props = {
    /** What this photo is in the product ("Portada", "Espalda"…), to frame it the same way every time. */
    hint: string;
    /** Category of the product, which decides the garment drawn as a framing guide. */
    kind: string;
    /** Receives an accepted photo and resolves once it is stored; rejecting keeps the photo on screen. */
    onAccept: (file: File) => Promise<void>;
    onClose: () => void;
    /**
     * What the assistant is doing with the cover, which happens behind this camera: without
     * it on screen the administrator keeps shooting without knowing a name is on its way.
     */
    reading?: { busy: boolean; message: string };
};

const reasons: Record<Exclude<ReturnType<typeof useCamera>['status'], 'ready'>, string> = {
    starting: 'Abriendo la cámara…',
    denied: 'El navegador no tiene permiso para usar la cámara. Puedes darlo desde los ajustes del sitio, o usar la cámara del teléfono.',
    unavailable: 'Este navegador no puede mostrar la cámara dentro de la página. Usa la cámara del teléfono.',
};

/** The capture screen's camera: a viewfinder with a framing guide, where each shot is reviewed before it counts. */
export default function Camera({ hint, kind, onAccept, onClose, reading }: Props) {
    const { videoRef, status, start, capture } = useCamera();
    const [shot, setShot] = useState<{ blob: Blob; url: string } | null>(null);
    const [sending, setSending] = useState(false);
    const [problem, setProblem] = useState('');
    const [cheer, setCheer] = useState('');
    const native = useRef<HTMLInputElement>(null);
    const gallery = useRef<HTMLInputElement>(null);
    const shown = useRef('');
    const timer = useRef<number | undefined>(undefined);

    useEffect(() => {
        void start();
    }, [start]);

    useEffect(
        () => () => {
            window.clearTimeout(timer.current);
            if (shown.current) {
                URL.revokeObjectURL(shown.current);
            }
        },
        [],
    );

    async function shoot() {
        setProblem('');
        setCheer('');

        try {
            const blob = await capture();
            if (shown.current) {
                URL.revokeObjectURL(shown.current);
            }
            shown.current = URL.createObjectURL(blob);
            setShot({ blob, url: shown.current });
        } catch (failure) {
            setProblem(failure instanceof Error ? failure.message : 'No se pudo tomar la foto.');
        }
    }

    async function accept() {
        if (!shot || sending) {
            return;
        }

        setSending(true);
        setProblem('');

        try {
            await onAccept(new File([shot.blob], `foto-${Date.now()}.jpg`, { type: shot.blob.type || 'image/jpeg' }));
            setShot(null);
            setCheer(`Se agregó: ${hint}`);
            window.clearTimeout(timer.current);
            timer.current = window.setTimeout(() => setCheer(''), 1800);
        } catch (failure) {
            setProblem(failure instanceof Error ? failure.message : 'La foto no se pudo subir.');
        } finally {
            setSending(false);
        }
    }

    async function pick(files: FileList | null) {
        if (!files || files.length === 0) {
            return;
        }

        setProblem('');
        for (const file of Array.from(files)) {
            try {
                await onAccept(file);
            } catch (failure) {
                setProblem(failure instanceof Error ? failure.message : 'La foto no se pudo subir.');
            }
        }
        if (native.current) {
            native.current.value = '';
        }
        if (gallery.current) {
            gallery.current.value = '';
        }
    }

    const inPage = status === 'ready' || status === 'starting';

    return (
        <div className="fixed inset-0 z-50 flex flex-col bg-ink text-paper">
            <input
                ref={native}
                type="file"
                accept="image/*"
                capture="environment"
                className="sr-only"
                onChange={(event) => void pick(event.target.files)}
            />
            <input
                ref={gallery}
                type="file"
                accept="image/*"
                multiple
                className="sr-only"
                onChange={(event) => void pick(event.target.files)}
            />

            <header className="relative z-10 flex items-center justify-between gap-3 px-4 py-3">
                <span className="min-w-0">
                    <span className="block text-xs font-semibold tracking-wider text-paper/70 uppercase">{hint}</span>
                    <span className="block font-display text-lg font-bold">Centra la prenda</span>
                </span>
                <button
                    type="button"
                    onClick={onClose}
                    className="flex size-10 items-center justify-center border border-paper/30 transition-colors hover:border-paper"
                    aria-label="Cerrar la cámara"
                >
                    <X className="size-5" aria-hidden />
                </button>
            </header>

            <div className="relative min-h-0 flex-1">
                {shot ? (
                    <img
                        src={shot.url}
                        alt="La foto que acabas de tomar"
                        className="absolute inset-0 size-full object-contain"
                    />
                ) : (
                    inPage && (
                        <>
                            <video
                                ref={videoRef}
                                autoPlay
                                playsInline
                                muted
                                className="absolute inset-0 size-full object-cover"
                            />
                            <Guide kind={kind} />
                            {status === 'starting' && (
                                <p className="absolute inset-x-0 top-1/2 -translate-y-1/2 text-center text-sm font-semibold text-paper/90">
                                    {reasons.starting}
                                </p>
                            )}
                        </>
                    )
                )}

                {!inPage && shot === null && (
                    <div className="absolute inset-0 flex flex-col items-center justify-center gap-4 px-8 text-center">
                        <p className="text-sm text-paper/80">{reasons[status]}</p>
                        <button
                            type="button"
                            onClick={() => native.current?.click()}
                            className="btn btn-primary w-full max-w-xs"
                        >
                            Abrir la cámara del teléfono
                        </button>
                        <button
                            type="button"
                            onClick={() => void start()}
                            className="text-sm font-semibold underline underline-offset-4"
                        >
                            Intentar de nuevo dentro de la app
                        </button>
                    </div>
                )}

                {cheer && (
                    <p
                        role="status"
                        className="absolute inset-x-4 top-4 mx-auto w-fit bg-moss px-4 py-2 text-sm font-semibold text-paper"
                    >
                        <Check className="mr-1 inline size-4" aria-hidden />
                        {cheer}
                    </p>
                )}

                {reading && reading.message !== '' && (
                    <p
                        role="status"
                        aria-live="polite"
                        className="absolute inset-x-4 bottom-4 mx-auto flex max-w-sm items-start gap-2 bg-denim-deep/90 px-4 py-2 text-sm font-semibold text-paper"
                    >
                        {reading.busy ? (
                            <Loader className="mt-0.5 size-4 shrink-0 animate-spin" aria-hidden />
                        ) : (
                            <Sparkles className="mt-0.5 size-4 shrink-0" aria-hidden />
                        )}
                        {reading.busy ? reading.message : `${reading.message} Toca «Listo» para verlo.`}
                    </p>
                )}
            </div>

            <footer className="relative z-10 border-t border-paper/15 bg-denim-deep px-6 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
                {problem && (
                    <p role="alert" className="mb-3 text-center text-sm font-semibold text-paper">
                        {problem}
                    </p>
                )}

                {shot ? (
                    <div className="mx-auto flex max-w-sm items-center justify-center gap-3">
                        <button
                            type="button"
                            onClick={() => void shoot()}
                            disabled={sending}
                            className="btn btn-secondary border-paper/40 text-paper hover:border-paper hover:bg-paper/10"
                        >
                            <RefreshCw className="size-4" aria-hidden />
                            Repetir
                        </button>
                        <button
                            type="button"
                            onClick={() => void accept()}
                            disabled={sending}
                            className="btn btn-primary flex-1"
                        >
                            <Check className="size-4" aria-hidden />
                            {sending ? 'Guardando…' : 'Usar esta foto'}
                        </button>
                    </div>
                ) : (
                    <div className="mx-auto flex max-w-sm items-center justify-between gap-3">
                        <button
                            type="button"
                            onClick={() => gallery.current?.click()}
                            className="flex size-12 items-center justify-center border border-paper/30 transition-colors hover:border-paper"
                            aria-label="Elegir fotos de la galería"
                        >
                            <ImagePlus className="size-5" aria-hidden />
                        </button>
                        <button
                            type="button"
                            onClick={() => void shoot()}
                            disabled={status !== 'ready'}
                            className="size-20 rounded-full border-4 border-paper bg-paper/15 transition-transform active:scale-90 disabled:opacity-40"
                            aria-label="Tomar la foto"
                        >
                            <span className="mx-auto block size-14 rounded-full bg-paper" />
                        </button>
                        <button
                            type="button"
                            onClick={onClose}
                            className="rounded-none border border-paper/30 px-4 py-3 text-sm font-semibold transition-colors hover:border-paper"
                        >
                            Listo
                        </button>
                    </div>
                )}
            </footer>
        </div>
    );
}

/** A dashed garment where the photo should go, so every product is framed alike. */
function Guide({ kind }: { kind: string }) {
    const shirt = !kind.startsWith('pol');

    return (
        <svg
            viewBox="0 0 300 400"
            className="pointer-events-none absolute top-1/2 left-1/2 h-[78%] -translate-x-1/2 -translate-y-1/2 text-paper/70"
            fill="none"
            aria-hidden="true"
        >
            {shirt ? (
                <path
                    d="M100 64 54 98 30 262l46 8 26-128v184q54 18 108 0V142l26 128 46-8-24-164-46-34q-50 30-108 0Z"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeDasharray="8 7"
                    strokeLinejoin="round"
                />
            ) : (
                <path
                    d="M104 62 52 94l24 62 28-14v194h92V142l28 14 24-62-48-32q-50 40-100 0Z"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeDasharray="8 7"
                    strokeLinejoin="round"
                />
            )}
        </svg>
    );
}
