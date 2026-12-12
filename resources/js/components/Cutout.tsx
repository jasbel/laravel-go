import { useEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Check, Loader, Scissors, X } from 'lucide-react';
import { Button } from '@/components/ui';
import { shrink } from '@/lib/image';
import type { Stage } from '@/lib/cutout';

type Props = {
    /** La foto a la que quitarle el fondo. */
    file: File;
    /** Lo que se hace con el recorte si el administrador lo acepta. */
    onAccept: (cut: File) => void;
    onClose: () => void;
};

/** Lo que el recortador está haciendo, dicho para quien espera. */
function told(stage: Stage): string {
    switch (stage.step) {
        case 'downloading':
            return `Bajando el recortador… ${Math.round(stage.ratio * 100)}%`;
        case 'starting':
            return 'Preparando el recortador…';
        case 'working':
            return 'Separando la prenda del fondo…';
        case 'done':
            return 'Listo';
    }
}

/**
 * Le quita el fondo a una foto a la vista, y deja que el administrador compare
 * el antes con el después antes de quedarse con uno. Recortar no siempre sale
 * bien, y una foto mal recortada en la vitrina es peor que una con pared atrás.
 */
export default function Cutout({ file, onAccept, onClose }: Props) {
    const [stage, setStage] = useState('Preparando el recortador…');
    const [cut, setCut] = useState<File | null>(null);
    const [failed, setFailed] = useState('');
    const [showing, setShowing] = useState<'cut' | 'original'>('cut');
    const started = useRef(false);

    const original = useMemo(() => URL.createObjectURL(file), [file]);
    const [preview, setPreview] = useState('');

    useEffect(() => () => URL.revokeObjectURL(original), [original]);
    useEffect(() => () => void (preview && URL.revokeObjectURL(preview)), [preview]);

    useEffect(() => {
        if (started.current) {
            return;
        }
        started.current = true;

        void (async () => {
            try {
                const { cutout } = await import('@/lib/cutout');
                // El PNG con transparencia pesa de más para el límite del
                // servidor: el WebP que sale de encogerlo lo conserva igual.
                const done = await shrink(await cutout(file, (step) => setStage(told(step))));
                setPreview(URL.createObjectURL(done));
                setCut(done);
            } catch (failure) {
                setFailed(failure instanceof Error ? failure.message : 'No se pudo quitar el fondo de esta foto.');
            }
        })();
    }, [file]);

    const showingCut = cut !== null && showing === 'cut';

    // Colgado del body: el `<main>` del panel es `relative z-10`, así que una
    // pantalla completa dentro de él quedaría por debajo de la barra inferior.
    return createPortal(
        <div className="fixed inset-0 z-50 flex flex-col bg-ink text-paper">
            <header className="flex items-center justify-between gap-3 px-4 py-3">
                <span className="flex items-center gap-2 font-display text-base font-bold">
                    <Scissors className="size-4" aria-hidden />
                    Quitar el fondo
                </span>
                <button type="button" onClick={onClose} aria-label="Cerrar" className="p-1">
                    <X className="size-5" aria-hidden />
                </button>
            </header>

            <div className="relative flex min-h-0 flex-1 items-center justify-center px-4">
                {/* El damero deja ver qué quedó transparente y qué no. */}
                <div
                    className="flex max-h-full items-center justify-center overflow-hidden"
                    style={
                        showingCut
                            ? {
                                  backgroundImage:
                                      'conic-gradient(#d4d4d4 90deg, #fafafa 90deg 180deg, #d4d4d4 180deg 270deg, #fafafa 270deg)',
                                  backgroundSize: '24px 24px',
                              }
                            : undefined
                    }
                >
                    <img
                        src={showingCut ? preview : original}
                        alt={showingCut ? 'La prenda sin fondo' : 'La foto original'}
                        className="max-h-[55vh] w-auto object-contain"
                    />
                </div>

                {cut === null && failed === '' && (
                    <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-ink/70 px-6 text-center">
                        <Loader className="size-8 animate-spin" aria-hidden />
                        <p role="status" aria-live="polite" className="text-sm font-semibold">
                            {stage}
                        </p>
                        <p className="text-xs text-paper/70">
                            Pasa dentro de tu teléfono: la foto no sale de aquí hasta que guardes.
                        </p>
                    </div>
                )}

                {failed !== '' && (
                    <div className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-ink/80 px-6 text-center">
                        <p role="alert" className="text-sm font-semibold">
                            {failed}
                        </p>
                        <p className="text-xs text-paper/70">Puedes subir la foto tal como está.</p>
                    </div>
                )}
            </div>

            {cut !== null && (
                <div className="mx-auto mt-3 flex w-full max-w-sm gap-2 px-4">
                    {(['original', 'cut'] as const).map((which) => (
                        <button
                            key={which}
                            type="button"
                            onClick={() => setShowing(which)}
                            aria-pressed={showing === which}
                            className={`flex-1 border px-3 py-2 text-sm font-semibold ${
                                showing === which ? 'border-paper bg-paper text-ink' : 'border-paper/40 text-paper'
                            }`}
                        >
                            {which === 'original' ? 'Original' : 'Sin fondo'}
                        </button>
                    ))}
                </div>
            )}

            <footer className="mx-auto w-full max-w-sm space-y-2 px-4 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
                <Button
                    variant="primary"
                    onClick={() => cut && onAccept(cut)}
                    disabled={cut === null}
                    className="w-full py-3 text-base"
                >
                    <Check className="size-4" aria-hidden />
                    Usar el recorte
                </Button>
                <button
                    type="button"
                    onClick={onClose}
                    className="w-full py-2 text-sm font-semibold text-paper/80 underline underline-offset-4"
                >
                    Dejar la foto original
                </button>
            </footer>
        </div>,
        document.body,
    );
}
