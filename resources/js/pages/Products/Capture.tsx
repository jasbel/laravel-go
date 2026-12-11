import { useEffect, useMemo, useRef, useState } from 'react';
import { Head, Link, router } from '@inertiajs/react';
import {
    Camera as CameraIcon,
    Check,
    Copy,
    ImagePlus,
    Loader,
    RotateCcw,
    Sparkles,
    Star,
    Trash2,
    X,
} from 'lucide-react';
import { Button, Field, Input, Select, Textarea, Thumb } from '@/components/ui';
import Camera from '@/components/capture/Camera';
import Chips from '@/components/capture/Chips';
import { destroy, patchJSON, postJSON, upload } from '@/lib/http';
import { useAsset, dateTime } from '@/lib/format';
import { shrink } from '@/lib/image';
import { suggest as suggestedPrice } from '@/lib/prices';
import type { Category, PriceRule, Product, ProductPhoto, ProductPreset, ProductSuggestion, SizeGroup } from '@/types';

type Props = {
    categories: Category[];
    presets: ProductPreset[];
    sizeGroups: SizeGroup[];
    priceRules: PriceRule[];
    last: Product | null;
    assistant: boolean;
    /** Products left halfway through, offered to be continued instead of started over. */
    drafts?: Product[];
    /** The draft this screen was reopened on. */
    draft?: Product;
};

type Shot = {
    key: string;
    preview: string;
    photo?: ProductPhoto;
    failed?: boolean;
    file?: File;
};

/** Una talla cargada: casi todo entra por docenas, y las sueltas son el resto. */
type Size = { size: string; dozens: string; loose: string };

const unitsOf = (row: Size) => (Number(row.dozens) || 0) * 12 + (Number(row.loose) || 0);

const splitUnits = (stock: number): { dozens: string; loose: string } => ({
    dozens: Math.floor(stock / 12) === 0 ? '' : String(Math.floor(stock / 12)),
    loose: stock % 12 === 0 ? '' : String(stock % 12),
});

/** What each photo is in the product, in the order they are usually taken. */
const profiles = ['Portada', 'Espalda', 'Detalle', 'Etiqueta', 'Foto 5', 'Foto 6'];

/** What the last product this phone loaded used, so the next one starts filled in. */
const defaults = {
    read: (key: string) => (typeof window === 'undefined' ? null : window.localStorage.getItem(`capture.${key}`)),
    write: (key: string, value: string) => window.localStorage.setItem(`capture.${key}`, value),
};

function savedSizes(): Size[] {
    try {
        const saved = JSON.parse(defaults.read('sizes') ?? '[]') as Partial<Size>[];

        return saved
            .filter((row): row is Size => typeof row.size === 'string')
            .map((row) => ({ size: row.size, dozens: row.dozens ?? '', loose: row.loose ?? '' }));
    } catch {
        return [];
    }
}

export default function Capture({
    categories,
    presets,
    sizeGroups,
    priceRules,
    last,
    assistant,
    drafts,
    draft,
}: Props) {
    const asset = useAsset();
    const [id, setId] = useState<number | null>(draft?.id ?? null);
    const [known, setKnown] = useState(presets);
    const [shots, setShots] = useState<Shot[]>(() =>
        (draft?.images ?? []).map((image) => ({
            key: `saved-${image.id}`,
            preview: asset(image.path),
            photo: { id: image.id, path: image.path, position: image.position, url: asset(image.path) },
        })),
    );
    const [name, setName] = useState(draft === undefined || draft.name === 'Borrador' ? '' : draft.name);
    const [description, setDescription] = useState(draft?.description ?? '');
    const [categoryId, setCategoryId] = useState(() =>
        String(draft?.category_id ?? defaults.read('category') ?? last?.category_id ?? categories[0]?.id ?? ''),
    );
    const [price, setPrice] = useState(() =>
        draft && Number(draft.price) > 0 ? String(Number(draft.price)) : (defaults.read('price') ?? ''),
    );
    const [dozenPrice, setDozenPrice] = useState(() =>
        draft && Number(draft.dozen_price) > 0 ? String(Number(draft.dozen_price)) : (defaults.read('dozen') ?? ''),
    );
    const [sizes, setSizes] = useState<Size[]>(() =>
        draft && draft.variants.length > 0
            ? draft.variants.map((variant) => ({ size: variant.size, ...splitUnits(variant.stock) }))
            : savedSizes(),
    );
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [notice, setNotice] = useState('');
    // Lo que el asistente está haciendo con la portada. Se ve en la pantalla y también
    // dentro de la cámara, que sigue abierta encima mientras él lee la foto.
    const [reading, setReading] = useState<{ busy: boolean; message: string }>({ busy: false, message: '' });
    const [publishing, setPublishing] = useState(false);
    const [camera, setCamera] = useState(false);
    const gallery = useRef<HTMLInputElement>(null);

    // The first photo is read by the assistant, which fills in what it recognizes.
    const askAssistant = useRef(assistant && shots.length === 0);

    // A long list would push the camera button off the first screen.
    const waiting = (drafts ?? []).slice(0, 3);
    const waitingElsewhere = (drafts?.length ?? 0) - waiting.length;
    const categorySlug = categories.find((category) => String(category.id) === categoryId)?.slug ?? '';
    const uploading = shots.some((shot) => !shot.photo && !shot.failed);
    const ready = shots.filter((shot) => shot.photo);
    const sizeErrors = Object.entries(errors).filter(([key]) => key.startsWith('sizes'));

    // El precio sugerido se recalcula solo: cambia con la categoría, el nombre y
    // las tallas elegidas, y llena los campos vacíos una vez por regla, para que
    // cargar un producto sea escribir lo menos posible.
    const suggestion = useMemo(
        () => suggestedPrice(priceRules, sizeGroups, { categoryId, name, sizes: sizes.map((row) => row.size) }),
        [priceRules, sizeGroups, categoryId, name, sizes],
    );
    const filled = useRef('');

    useEffect(() => {
        if (suggestion === null || filled.current === suggestion.reason) {
            return;
        }

        filled.current = suggestion.reason;
        if (price === '') {
            setPrice(suggestion.unit);
        }
        if (dozenPrice === '' && Number(suggestion.dozen) > 0) {
            setDozenPrice(suggestion.dozen);
        }
    }, [suggestion, price, dozenPrice]);

    const previews = useRef<string[]>([]);
    useEffect(() => () => previews.current.forEach((url) => URL.revokeObjectURL(url)), []);

    // Keeps what the administrator typed, so a lost signal or a closed tab doesn't take it.
    useEffect(() => {
        if (id === null) {
            return;
        }

        const typed: Record<string, unknown> = {
            description: description === '' ? null : description,
            category_id: Number(categoryId),
        };
        if (name !== '') {
            typed.name = name;
        }
        if (price !== '') {
            typed.price = price;
        }
        if (dozenPrice !== '') {
            typed.dozen_price = dozenPrice;
        }

        const saving = window.setTimeout(() => {
            void patchJSON(`/products/drafts/${id}`, typed).catch(() => undefined);
        }, 1200);

        return () => window.clearTimeout(saving);
    }, [id, name, description, categoryId, price, dozenPrice]);

    async function ensureDraft(): Promise<number> {
        if (id !== null) {
            return id;
        }

        const created = await postJSON<Product>('/products/drafts');
        setId(created.id);

        return created.id;
    }

    /** Stores new photos and adds them to the product, one request per photo. */
    async function take(files: File[]): Promise<void> {
        if (files.length === 0) {
            return;
        }

        setNotice('');

        let draftID: number;
        try {
            draftID = await ensureDraft();
        } catch (failure) {
            throw new Error(failure instanceof Error ? failure.message : 'No se pudo empezar el producto.');
        }

        const added = files.map((file) => {
            const preview = URL.createObjectURL(file);
            previews.current.push(preview);

            return { key: `${file.name}-${Date.now()}-${Math.random()}`, preview, file };
        });
        setShots((current) => [...current, ...added]);

        const stored = await Promise.all(added.map((shot) => sendShot(draftID, shot)));
        if (!stored.some(Boolean)) {
            throw new Error('Ninguna foto se pudo subir. Revisa tu señal y vuelve a intentar.');
        }
    }

    async function sendShot(draftID: number, shot: Shot): Promise<boolean> {
        const form = new FormData();
        form.append('photo', await shrink(shot.file ?? new File([], 'foto')));

        try {
            const photo = await upload<ProductPhoto>(`/products/${draftID}/images`, form);
            setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, photo } : one)));

            if (askAssistant.current) {
                askAssistant.current = false;
                void suggest(draftID);
            }

            return true;
        } catch (failure) {
            setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, failed: true } : one)));
            setNotice(failure instanceof Error ? failure.message : 'Una foto no se pudo subir.');

            return false;
        }
    }

    function retry(shot: Shot) {
        if (id === null || !shot.file) {
            return;
        }

        setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, failed: false } : one)));
        void sendShot(id, shot);
    }

    async function discard(shot: Shot) {
        if (shot.photo && id !== null) {
            try {
                await destroy(`/products/${id}/images/${shot.photo.id}`);
            } catch {
                setNotice('No se pudo quitar la foto. Intenta de nuevo.');

                return;
            }
        }

        setShots((current) => current.filter((one) => one.key !== shot.key));
    }

    async function makeCover(shot: Shot) {
        if (!shot.photo || id === null) {
            return;
        }

        try {
            const photos = await patchJSON<ProductPhoto[]>(`/products/${id}/images/${shot.photo.id}`, { position: 0 });
            setShots((current) => {
                const byID = new Map(photos.map((photo) => [photo.id, photo]));

                return [...current]
                    .map((one) =>
                        one.photo && byID.has(one.photo.id) ? { ...one, photo: byID.get(one.photo.id) } : one,
                    )
                    .sort((a, b) => (a.photo?.position ?? 99) - (b.photo?.position ?? 99));
            });
        } catch {
            setNotice('No se pudo cambiar la portada.');
        }
    }

    async function suggest(draftID: number) {
        setReading({ busy: true, message: 'Leyendo la foto para llenar el nombre y la descripción…' });

        try {
            const read = await postJSON<ProductSuggestion>(`/products/${draftID}/suggestion`);
            if (read.name) {
                setName(read.name);
            }
            if (read.description) {
                setDescription(read.description);
            }
            if (read.category_id !== null) {
                setCategoryId(String(read.category_id));
            }
            setReading({
                busy: false,
                message: `Leímos la foto: ${read.name || 'sin nombre'}. Revisa el nombre, la descripción y la categoría antes de publicar.`,
            });
        } catch (failure) {
            setReading({
                busy: false,
                message: failure instanceof Error ? failure.message : 'El asistente no pudo leer la foto.',
            });
        }
    }

    function addWord(word: string) {
        setName((current) => (current === '' ? word : `${current} ${word}`.replace(/\s+/g, ' ')));
    }

    function toggleSize(size: string) {
        setSizes((current) =>
            current.some((row) => row.size === size)
                ? current.filter((row) => row.size !== size)
                : [...current, { size, dozens: '1', loose: '' }],
        );
    }

    function setStock(size: string, change: Partial<Size>) {
        setSizes((current) => current.map((row) => (row.size === size ? { ...row, ...change } : row)));
    }

    function copyLast() {
        if (!last) {
            return;
        }

        setName(last.name);
        setDescription(last.description ?? '');
        setCategoryId(String(last.category_id));
        setPrice(last.price);
        setDozenPrice(Number(last.dozen_price) > 0 ? String(Number(last.dozen_price)) : '');
        setSizes(last.variants.map((variant) => ({ size: variant.size, ...splitUnits(variant.stock) })));
    }

    function publish() {
        if (id === null) {
            setNotice('Sacar una foto es el primer paso: abre la cámara para empezar.');

            return;
        }

        defaults.write('category', String(categoryId));
        defaults.write('price', price);
        defaults.write('dozen', dozenPrice);
        defaults.write('sizes', JSON.stringify(sizes));

        setPublishing(true);
        setErrors({});
        router.post(
            `/products/${id}/publication`,
            {
                name,
                category_id: Number(categoryId),
                description: description === '' ? null : description,
                price,
                dozen_price: dozenPrice === '' ? '0' : dozenPrice,
                active: true,
                sizes: sizes.map((row) => ({ size: row.size, stock: unitsOf(row) })),
            },
            {
                onError: (failed) => setErrors(failed as Record<string, string>),
                onFinish: () => setPublishing(false),
            },
        );
    }

    return (
        <div className="grain flex min-h-screen flex-col bg-linen">
            <Head title="Agregar producto · Hilo" />

            <header className="sticky top-0 z-20 flex items-center justify-between gap-3 border-b border-ink/15 bg-paper px-4 py-3">
                <Link href="/products" className="flex items-center gap-1.5 text-sm font-semibold text-ink-soft">
                    <X className="size-4" aria-hidden />
                    Salir
                </Link>
                <span className="font-display text-lg font-bold">Agregar producto</span>
                {last ? (
                    <button
                        type="button"
                        onClick={copyLast}
                        className="flex items-center gap-1.5 text-sm font-semibold text-thread-dark"
                    >
                        <Copy className="size-4" aria-hidden />
                        Copiar
                    </button>
                ) : (
                    <span className="w-12" />
                )}
            </header>

            <main className="mx-auto w-full max-w-xl flex-1 space-y-5 px-4 py-5 pb-28">
                {notice && (
                    <p
                        role="alert"
                        className="border border-thread/40 bg-thread/10 px-3 py-2 text-sm font-semibold text-thread-dark"
                    >
                        {notice}
                    </p>
                )}

                {reading.message && (
                    <p
                        role="status"
                        aria-live="polite"
                        className="flex items-start gap-2 border border-denim/40 bg-denim/10 px-3 py-2 text-sm font-semibold text-denim-deep"
                    >
                        {reading.busy ? (
                            <Loader className="mt-0.5 size-4 shrink-0 animate-spin" aria-hidden />
                        ) : (
                            <Sparkles className="mt-0.5 size-4 shrink-0" aria-hidden />
                        )}
                        {reading.message}
                    </p>
                )}

                {draft && (
                    <p className="border border-ochre/40 bg-ochre/10 px-3 py-2 text-sm text-ink">
                        Sigues con un producto que dejaste a medias.{' '}
                        <Link
                            href="/products/capture"
                            className="font-semibold text-thread-dark underline underline-offset-4"
                        >
                            Empezar otro
                        </Link>
                    </p>
                )}

                {waiting.length > 0 && (
                    <section className="border border-ink/15 bg-paper p-4">
                        <h2 className="font-display text-base font-semibold">Sin terminar</h2>
                        <ul className="mt-3 space-y-2">
                            {waiting.map((open) => (
                                <li key={open.id} className="flex items-center gap-3">
                                    <Thumb
                                        src={asset(open.images[0]?.path)}
                                        alt={open.name}
                                        className="size-12 shrink-0"
                                    />
                                    <div className="min-w-0 flex-1">
                                        <p className="truncate font-semibold">
                                            {open.name === 'Borrador' ? 'Sin nombre' : open.name}
                                        </p>
                                        <p className="text-xs text-ink-soft">
                                            {open.images.length} {open.images.length === 1 ? 'foto' : 'fotos'} ·{' '}
                                            {dateTime(open.updated_at)}
                                        </p>
                                    </div>
                                    <Button size="sm" href={`/products/capture?product=${open.id}`}>
                                        Continuar
                                    </Button>
                                </li>
                            ))}
                        </ul>
                        {waitingElsewhere > 0 && (
                            <p className="mt-2 text-xs text-ink-soft">
                                Y {waitingElsewhere} más sin terminar, en{' '}
                                <Link
                                    href="/products"
                                    className="font-semibold text-thread-dark underline underline-offset-4"
                                >
                                    Productos
                                </Link>
                                .
                            </p>
                        )}
                    </section>
                )}

                {categories.length === 0 && (
                    <p className="border border-ochre/40 bg-ochre/10 px-3 py-2 text-sm font-semibold text-ochre">
                        Primero crea una categoría en el panel.
                    </p>
                )}

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">1. Fotos</h2>

                    {shots.length === 0 ? (
                        <>
                            <button
                                type="button"
                                onClick={() => setCamera(true)}
                                className="flex w-full flex-col items-center justify-center gap-2 border-2 border-dashed border-thread/50 bg-thread/5 px-4 py-10 font-semibold text-thread-dark active:bg-thread/15"
                            >
                                <CameraIcon className="size-9" aria-hidden />
                                Sacar la foto principal
                                <span className="text-xs font-normal text-ink-soft">
                                    {assistant
                                        ? 'Con esa foto llenamos el nombre y la descripción'
                                        : 'Se abre la cámara. Después podrás agregar más'}
                                </span>
                            </button>
                            <button
                                type="button"
                                onClick={() => gallery.current?.click()}
                                className="mx-auto mt-3 flex items-center gap-1.5 text-sm font-semibold text-ink-soft"
                            >
                                <ImagePlus className="size-4" aria-hidden />
                                O elegir fotos de la galería
                            </button>
                        </>
                    ) : (
                        <>
                            <ul className="grid grid-cols-3 gap-2">
                                {shots.map((shot, index) => (
                                    <li key={shot.key} className="relative aspect-[3/4] overflow-hidden bg-linen">
                                        <img src={shot.preview} alt="" className="size-full object-cover" />
                                        <span className="absolute top-0 left-0 bg-ink/70 px-1.5 py-0.5 text-[10px] font-semibold text-paper uppercase">
                                            {profiles[index] ?? `Foto ${index + 1}`}
                                        </span>
                                        {!shot.photo && !shot.failed && (
                                            <span className="absolute inset-0 flex items-center justify-center bg-ink/40 text-paper">
                                                <Loader className="size-5 animate-spin" aria-label="Subiendo" />
                                            </span>
                                        )}
                                        {shot.photo && index === 0 && reading.busy && (
                                            <span className="absolute inset-0 flex flex-col items-center justify-center gap-1 bg-denim/60 px-1 text-center text-[10px] font-semibold text-paper">
                                                <Loader className="size-5 animate-spin" aria-hidden />
                                                Leyendo
                                            </span>
                                        )}
                                        {shot.failed && (
                                            <button
                                                type="button"
                                                onClick={() => retry(shot)}
                                                className="absolute inset-0 flex flex-col items-center justify-center gap-1 bg-thread/70 text-xs font-semibold text-paper"
                                            >
                                                <RotateCcw className="size-5" aria-hidden />
                                                Reintentar
                                            </button>
                                        )}
                                        {shot.photo && index > 0 && (
                                            <button
                                                type="button"
                                                onClick={() => void makeCover(shot)}
                                                aria-label={`Hacer de ${profiles[index] ?? 'esta foto'} la portada`}
                                                className="absolute bottom-1 left-1 flex size-7 items-center justify-center bg-paper/90 text-ink"
                                            >
                                                <Star className="size-3.5" aria-hidden />
                                            </button>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => void discard(shot)}
                                            aria-label="Quitar foto"
                                            className="absolute top-1 right-1 flex size-7 items-center justify-center bg-paper/90 text-thread-dark"
                                        >
                                            <Trash2 className="size-3.5" aria-hidden />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                            {shots.length < profiles.length && (
                                <div className="mt-3 flex gap-2">
                                    <Button variant="primary" onClick={() => setCamera(true)} className="flex-1">
                                        <CameraIcon className="size-4" aria-hidden />
                                        Otra foto
                                    </Button>
                                    <Button onClick={() => gallery.current?.click()} className="flex-1">
                                        <ImagePlus className="size-4" aria-hidden />
                                        Galería
                                    </Button>
                                </div>
                            )}
                            <p className="mt-2 text-xs text-ink-soft">
                                {ready.length} de {profiles.length} listas. Toca la estrella para cambiar la portada.
                            </p>
                        </>
                    )}
                    <input
                        ref={gallery}
                        type="file"
                        accept="image/*"
                        multiple
                        className="sr-only"
                        onChange={(event) => {
                            void take(Array.from(event.target.files ?? [])).catch(() => undefined);
                            event.target.value = '';
                        }}
                    />
                    {errors.photos && <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.photos}</p>}
                </section>

                <section className="border border-ink/15 bg-paper p-4">
                    <div className="mb-3 flex items-center justify-between gap-3">
                        <h2 className="font-display text-base font-semibold">2. Nombre y descripción</h2>
                        {assistant && (
                            <Button
                                size="sm"
                                onClick={() => id !== null && void suggest(id)}
                                disabled={reading.busy || ready.length === 0}
                            >
                                {reading.busy ? (
                                    <Loader className="size-4 animate-spin" aria-hidden />
                                ) : (
                                    <Sparkles className="size-4" aria-hidden />
                                )}
                                {reading.busy ? 'Leyendo…' : 'Sugerir'}
                            </Button>
                        )}
                    </div>

                    <Field
                        label="Nombre"
                        error={errors.name}
                        hint={reading.busy ? 'El asistente lo está leyendo…' : undefined}
                    >
                        <Input
                            value={name}
                            onChange={(event) => setName(event.target.value)}
                            aria-busy={reading.busy}
                            placeholder={reading.busy ? 'Leyendo la foto…' : 'Camisa de lino blanca'}
                            autoCapitalize="sentences"
                            enterKeyHint="done"
                        />
                    </Field>

                    <div className="mt-3">
                        <Chips
                            presets={known}
                            categoryId={categoryId}
                            onPick={addWord}
                            onLearned={(learned) =>
                                setKnown((current) =>
                                    current.some((known) => known.id === learned.id) ? current : [...current, learned],
                                )
                            }
                        />
                        {name !== '' && (
                            <button
                                type="button"
                                onClick={() => setName('')}
                                className="mt-2 text-xs font-semibold text-ink-soft underline"
                            >
                                Borrar el nombre
                            </button>
                        )}
                    </div>

                    <Field
                        label="Descripción"
                        error={errors.description}
                        hint="Toca el micrófono del teclado para dictarla."
                        className="mt-4"
                    >
                        <Textarea
                            value={description}
                            onChange={(event) => setDescription(event.target.value)}
                            rows={4}
                            aria-busy={reading.busy}
                            placeholder={reading.busy ? 'Leyendo la foto…' : 'Tela, corte, cómo queda…'}
                            autoCapitalize="sentences"
                        />
                    </Field>
                </section>

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">3. Categoría y precio</h2>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Field label="Categoría" error={errors.category_id}>
                            <Select value={categoryId} onChange={(event) => setCategoryId(event.target.value)}>
                                {categories.map((category) => (
                                    <option key={category.id} value={category.id}>
                                        {category.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field
                            label="Precio sugerido por unidad (Bs)"
                            error={errors.price}
                            hint="Es una sugerencia: cámbialo si este producto vale otra cosa."
                        >
                            <Input
                                value={price}
                                onChange={(event) => setPrice(event.target.value)}
                                type="text"
                                inputMode="decimal"
                                placeholder="70.00"
                                className="text-lg font-semibold"
                            />
                        </Field>
                        <Field
                            label="Precio por docena (Bs)"
                            error={errors.dozen_price}
                            hint="La docena surtida, solo para clientes con cuenta. Vacío: no se vende por docena."
                            className="sm:col-span-2"
                        >
                            <Input
                                value={dozenPrice}
                                onChange={(event) => setDozenPrice(event.target.value)}
                                type="text"
                                inputMode="decimal"
                                placeholder="500.00"
                            />
                        </Field>
                    </div>

                    {suggestion && (
                        <button
                            type="button"
                            onClick={() => {
                                setPrice(suggestion.unit);
                                setDozenPrice(Number(suggestion.dozen) > 0 ? suggestion.dozen : '');
                            }}
                            className="mt-3 flex w-full items-center justify-between gap-3 border border-denim/40 bg-denim/10 px-3 py-2 text-left text-sm font-semibold text-denim-deep"
                        >
                            <span>
                                Sugerido: {suggestion.unit} Bs la unidad
                                {Number(suggestion.dozen) > 0 && ` · ${suggestion.dozen} Bs la docena`}
                                <span className="block text-xs font-normal text-ink-soft">{suggestion.reason}</span>
                            </span>
                            <span className="shrink-0 underline underline-offset-4">Usar</span>
                        </button>
                    )}
                </section>

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">4. Tallas y cantidad</h2>
                    {sizeGroups.map((group) => (
                        <div key={group.name} className="mb-4">
                            <p className="mb-1.5 text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                {group.name}
                            </p>
                            <div className="flex flex-wrap gap-2">
                                {group.sizes.map((size) => {
                                    const chosen = sizes.some((row) => row.size === size);

                                    return (
                                        <button
                                            key={size}
                                            type="button"
                                            onClick={() => toggleSize(size)}
                                            aria-pressed={chosen}
                                            className={`flex min-w-14 items-center justify-center gap-1 border px-3 py-2 text-sm font-semibold ${
                                                chosen
                                                    ? 'border-transparent bg-thread text-paper'
                                                    : 'border-ink/20 text-ink'
                                            }`}
                                        >
                                            {chosen && <Check className="size-3.5" aria-hidden />}
                                            {size}
                                        </button>
                                    );
                                })}
                            </div>
                            {group.hint && <p className="mt-1.5 text-xs text-ink-soft">{group.hint}</p>}
                        </div>
                    ))}

                    {sizes.length > 0 && (
                        <ul className="mt-1 divide-y divide-ink/10 border-t border-ink/10">
                            {sizes.map((row) => (
                                <li key={row.size} className="py-3">
                                    <div className="flex items-center gap-2">
                                        <span className="w-12 shrink-0 font-display text-base font-bold">
                                            {row.size}
                                        </span>
                                        <label className="min-w-0 flex-1 text-[11px] font-semibold tracking-wider text-ink-soft uppercase">
                                            Docenas
                                            <Input
                                                value={row.dozens}
                                                onChange={(event) => setStock(row.size, { dozens: event.target.value })}
                                                type="number"
                                                min="0"
                                                step="1"
                                                inputMode="numeric"
                                                placeholder="0"
                                                aria-label={`Docenas de la talla ${row.size}`}
                                            />
                                        </label>
                                        <label className="min-w-0 flex-1 text-[11px] font-semibold tracking-wider text-ink-soft uppercase">
                                            Sueltas
                                            <Input
                                                value={row.loose}
                                                onChange={(event) => setStock(row.size, { loose: event.target.value })}
                                                type="number"
                                                min="0"
                                                step="1"
                                                inputMode="numeric"
                                                placeholder="0"
                                                aria-label={`Unidades sueltas de la talla ${row.size}`}
                                            />
                                        </label>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() => toggleSize(row.size)}
                                            aria-label={`Quitar la talla ${row.size}`}
                                        >
                                            <Trash2 className="size-4" aria-hidden />
                                        </Button>
                                    </div>
                                    <p className="mt-1 pl-14 text-xs text-ink-soft" aria-live="polite">
                                        {unitsOf(row)} {unitsOf(row) === 1 ? 'prenda' : 'prendas'} de la talla{' '}
                                        {row.size}
                                    </p>
                                </li>
                            ))}
                        </ul>
                    )}

                    {sizes.length > 0 && (
                        <p className="mt-3 font-display text-sm font-bold">
                            {sizes.reduce((total, row) => total + unitsOf(row), 0)} prendas en total
                        </p>
                    )}
                    {sizeErrors.length > 0 && (
                        <ul className="mt-2 space-y-1 text-xs font-semibold text-thread-dark">
                            {sizeErrors.map(([key, problem]) => (
                                <li key={key}>{problem}</li>
                            ))}
                        </ul>
                    )}
                </section>
            </main>

            <div className="fixed inset-x-0 bottom-0 z-20 border-t border-ink/15 bg-paper px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
                <div className="mx-auto flex max-w-xl items-center gap-3">
                    <Button
                        variant="primary"
                        onClick={publish}
                        disabled={publishing || uploading || ready.length === 0}
                        className="flex-1 py-3 text-base"
                    >
                        {publishing ? 'Publicando…' : uploading ? 'Subiendo fotos…' : 'Publicar en la vitrina'}
                    </Button>
                </div>
            </div>

            {camera && (
                <Camera
                    hint={profiles[shots.length] ?? `Foto ${shots.length + 1}`}
                    kind={categorySlug}
                    reading={reading}
                    onAccept={(file) => take([file])}
                    onClose={() => setCamera(false)}
                />
            )}
        </div>
    );
}
