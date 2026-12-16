import { useCallback, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { ChevronLeft, ChevronRight, Expand, X } from 'lucide-react';
import { asset } from '../../lib/format';
import { garment } from '../../lib/garment';
import type { StoreSection } from '../../lib/types';

type GalleryImage = { id: number; url: string };

type Props = {
    slug: string;
    name: string;
    kind: string;
    images: GalleryImage[];
    /** La sección decide qué se dibuja cuando el producto todavía no tiene fotos. */
    section?: StoreSection;
};

/** Interactive product gallery with in-place thumbnails, swipe navigation, and a fullscreen lightbox. */
export default function ProductGallery({ slug, name, kind, images, section }: Props) {
    const [index, setIndex] = useState(0);
    const [lightbox, setLightbox] = useState(false);
    const touchStartX = useRef<number | null>(null);
    const closeButtonRef = useRef<HTMLButtonElement>(null);
    const triggerRef = useRef<HTMLButtonElement>(null);
    const total = images.length;
    const active = images[index] ?? images[0] ?? null;

    // Reset to first image if the page transitions to another product.
    useEffect(() => {
        setIndex(0);
        setLightbox(false);
    }, [slug]);

    const prev = useCallback(() => {
        if (total > 1) {
            setIndex((current) => (current - 1 + total) % total);
        }
    }, [total]);

    const next = useCallback(() => {
        if (total > 1) {
            setIndex((current) => (current + 1) % total);
        }
    }, [total]);

    useEffect(() => {
        if (!lightbox) {
            return;
        }

        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        closeButtonRef.current?.focus();

        const onKeyDown = (event: KeyboardEvent) => {
            if (event.key === 'Escape') {
                setLightbox(false);
            } else if (event.key === 'ArrowLeft') {
                prev();
            } else if (event.key === 'ArrowRight') {
                next();
            }
        };

        window.addEventListener('keydown', onKeyDown);

        return () => {
            document.body.style.overflow = previousOverflow;
            window.removeEventListener('keydown', onKeyDown);
            triggerRef.current?.focus();
        };
    }, [lightbox, prev, next]);

    function onTouchStart(event: React.TouchEvent) {
        touchStartX.current = event.touches[0]?.clientX ?? null;
    }

    function onTouchEnd(event: React.TouchEvent) {
        if (touchStartX.current === null || total <= 1) {
            return;
        }
        const endX = event.changedTouches[0]?.clientX ?? touchStartX.current;
        const delta = endX - touchStartX.current;
        touchStartX.current = null;

        if (Math.abs(delta) < 40) {
            return;
        }
        if (delta < 0) {
            next();
        } else {
            prev();
        }
    }

    if (!active) {
        return (
            <div
                className="aspect-[4/5] max-h-[50svh] overflow-hidden bg-linen sm:aspect-[3/4] sm:max-h-none [&>svg]:block [&>svg]:h-full [&>svg]:w-full"
                style={{ viewTransitionName: `product-${slug}` }}
                dangerouslySetInnerHTML={{ __html: garment(name, kind, true, section) }}
            />
        );
    }

    const dialog =
        lightbox && typeof document !== 'undefined'
            ? createPortal(
                  <div
                      role="dialog"
                      aria-modal="true"
                      aria-label={`Fotos de ${name}`}
                      className="fixed inset-0 z-50 flex flex-col bg-ink/95 pt-[env(safe-area-inset-top)] pb-[env(safe-area-inset-bottom)] text-paper backdrop-blur-sm"
                      onTouchStart={onTouchStart}
                      onTouchEnd={onTouchEnd}
                  >
                      <div className="flex items-center justify-between gap-3 px-4 py-3 sm:px-6">
                          <p className="truncate text-sm font-semibold">
                              {name}
                              {total > 1 && <span className="ml-2 text-paper/75 tabular-nums">{index + 1} / {total}</span>}
                          </p>
                          <button
                              ref={closeButtonRef}
                              type="button"
                              onClick={() => setLightbox(false)}
                              aria-label="Cerrar vista ampliada"
                              className="flex size-12 shrink-0 items-center justify-center border border-paper/30 bg-ink/80 text-paper transition-colors hover:bg-paper/15"
                          >
                              <X className="size-6" aria-hidden="true" />
                          </button>
                      </div>

                      <div
                          className="relative flex flex-1 items-center justify-center overflow-hidden p-4 sm:p-8"
                          onClick={(event) => event.target === event.currentTarget && setLightbox(false)}
                      >
                          <img
                              src={asset(active.url)}
                              alt={`${name}, foto ${index + 1}`}
                              className="max-h-full max-w-full object-contain"
                          />

                          {total > 1 && (
                              <>
                                  <button
                                      type="button"
                                      onClick={prev}
                                      aria-label="Foto anterior"
                                      className="absolute top-1/2 left-3 flex size-12 -translate-y-1/2 items-center justify-center border border-paper/30 bg-ink/75 text-paper transition-colors hover:bg-ink"
                                  >
                                      <ChevronLeft className="size-6" aria-hidden="true" />
                                  </button>
                                  <button
                                      type="button"
                                      onClick={next}
                                      aria-label="Foto siguiente"
                                      className="absolute top-1/2 right-3 flex size-12 -translate-y-1/2 items-center justify-center border border-paper/30 bg-ink/75 text-paper transition-colors hover:bg-ink"
                                  >
                                      <ChevronRight className="size-6" aria-hidden="true" />
                                  </button>
                              </>
                          )}
                      </div>

                      {total > 1 && (
                          <div className="no-scrollbar flex justify-center gap-2 overflow-x-auto px-4 pb-5">
                              {images.map((image, i) => (
                                  <button
                                      key={image.id}
                                      type="button"
                                      onClick={() => setIndex(i)}
                                      aria-label={`Ir a foto ${i + 1}`}
                                      className={`aspect-[3/4] w-12 shrink-0 overflow-hidden border transition-opacity ${
                                          i === index ? 'border-paper opacity-100' : 'border-transparent opacity-50 hover:opacity-80'
                                      }`}
                                  >
                                      <img src={asset(image.url)} alt="" className="h-full w-full object-cover" />
                                  </button>
                              ))}
                          </div>
                      )}
                  </div>,
                  document.body,
              )
            : null;

    return (
        <div>
            <div
                className="group relative aspect-[4/5] max-h-[50svh] overflow-hidden bg-linen select-none sm:aspect-[3/4] sm:max-h-none"
                style={{ viewTransitionName: `product-${slug}` }}
                onTouchStart={onTouchStart}
                onTouchEnd={onTouchEnd}
            >
                <button
                    type="button"
                    onClick={() => setLightbox(true)}
                    className="block h-full w-full cursor-zoom-in text-left"
                    aria-label={`Ampliar foto ${index + 1} de ${name}`}
                >
                    <img
                        src={asset(active.url)}
                        alt={total > 1 ? `${name}, foto ${index + 1} de ${total}` : name}
                        fetchPriority="high"
                        decoding="async"
                        className="h-full w-full object-cover"
                    />
                </button>

                <button
                    ref={triggerRef}
                    type="button"
                    onClick={() => setLightbox(true)}
                    aria-label="Ver foto en pantalla completa"
                    className="absolute top-3 right-3 flex size-12 items-center justify-center border border-ink/15 bg-paper/90 text-ink shadow-sm backdrop-blur transition-colors hover:bg-paper"
                >
                    <Expand className="size-5" aria-hidden="true" />
                </button>

                {total > 1 && (
                    <>
                        <button
                            type="button"
                            onClick={prev}
                            aria-label="Foto anterior"
                            className="absolute top-1/2 left-2 flex size-12 -translate-y-1/2 items-center justify-center border border-ink/15 bg-paper/90 text-ink shadow-sm backdrop-blur transition-opacity hover:bg-paper sm:opacity-0 sm:group-hover:opacity-100 focus:opacity-100"
                        >
                            <ChevronLeft className="size-5" aria-hidden="true" />
                        </button>
                        <button
                            type="button"
                            onClick={next}
                            aria-label="Foto siguiente"
                            className="absolute top-1/2 right-2 flex size-12 -translate-y-1/2 items-center justify-center border border-ink/15 bg-paper/90 text-ink shadow-sm backdrop-blur transition-opacity hover:bg-paper sm:opacity-0 sm:group-hover:opacity-100 focus:opacity-100"
                        >
                            <ChevronRight className="size-5" aria-hidden="true" />
                        </button>
                        <span
                            className="pointer-events-none absolute right-3 bottom-3 border border-ink/15 bg-paper/90 px-2.5 py-1 text-xs font-semibold tabular-nums backdrop-blur"
                            aria-live="polite"
                        >
                            {index + 1} / {total}
                        </span>
                    </>
                )}
            </div>

            {total > 1 && (
                <div className="no-scrollbar mt-2.5 flex gap-2 overflow-x-auto pb-1 sm:mt-3 sm:grid sm:grid-cols-5 sm:gap-2.5 sm:overflow-visible">
                    {images.map((image, i) => {
                        const selected = i === index;

                        return (
                            <button
                                key={image.id}
                                type="button"
                                onClick={() => setIndex(i)}
                                aria-label={`Ver foto ${i + 1} de ${name}`}
                                aria-current={selected ? 'true' : undefined}
                                className={`aspect-[3/4] w-16 shrink-0 overflow-hidden bg-linen transition-all sm:w-auto ${
                                    selected
                                        ? 'ring-2 ring-thread ring-offset-2 ring-offset-paper'
                                        : 'opacity-70 hover:opacity-100'
                                }`}
                            >
                                <img
                                    src={asset(image.url)}
                                    alt={`${name}, miniatura ${i + 1}`}
                                    loading="lazy"
                                    className="h-full w-full object-cover"
                                />
                            </button>
                        );
                    })}
                </div>
            )}

            {dialog}
        </div>
    );
}
