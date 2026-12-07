import { useEffect, useMemo, useRef, useState } from 'react';
import { Head, Link, router } from '@inertiajs/react';
import { Camera, Check, Copy, Loader, Mic, RotateCcw, Sparkles, Star, Trash2, X } from 'lucide-react';
import { Button, Field, Input, Select, Textarea } from '@/components/ui';
import { destroy, patchJSON, postJSON, upload } from '@/lib/http';
import { shrink } from '@/lib/image';
import type { Category, Product, ProductPhoto, ProductPreset, ProductSuggestion } from '@/types';

type Props = {
    categories: Category[];
    presets: ProductPreset[];
    last: Product | null;
    assistant: boolean;
};

type Shot = {
    key: string;
    preview: string;
    photo?: ProductPhoto;
    failed?: boolean;
    file: File;
};

type Size = { size: string; stock: string };

const commonSizes = ['S', 'M', 'L', 'XL', 'XXL', 'Única'];

/** What the last product this phone loaded used, so the next one starts filled in. */
const defaults = {
    read: (key: string) => (typeof window === 'undefined' ? null : window.localStorage.getItem(`capture.${key}`)),
    write: (key: string, value: string) => window.localStorage.setItem(`capture.${key}`, value),
};

function savedSizes(): Size[] {
    try {
        return JSON.parse(defaults.read('sizes') ?? '[]') as Size[];
    } catch {
        return [];
    }
}

export default function Capture({ categories, presets, last, assistant }: Props) {
    const [draft, setDraft] = useState<number | null>(null);
    const [shots, setShots] = useState<Shot[]>([]);
    const [name, setName] = useState('');
    const [description, setDescription] = useState('');
    const [categoryId, setCategoryId] = useState(
        () => defaults.read('category') ?? String(last?.category_id ?? categories[0]?.id ?? ''),
    );
    const [price, setPrice] = useState(() => defaults.read('price') ?? '');
    const [sizes, setSizes] = useState<Size[]>(savedSizes);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [notice, setNotice] = useState('');
    const [suggesting, setSuggesting] = useState(false);
    const [publishing, setPublishing] = useState(false);
    const camera = useRef<HTMLInputElement>(null);

    const chips = useMemo(() => {
        const byKind = new Map<string, ProductPreset[]>();
        for (const preset of presets) {
            if (preset.category_id !== null && String(preset.category_id) !== String(categoryId)) {
                continue;
            }
            byKind.set(preset.kind, [...(byKind.get(preset.kind) ?? []), preset]);
        }

        return [...byKind.entries()];
    }, [presets, categoryId]);

    const uploading = shots.some((shot) => !shot.photo && !shot.failed);
    const ready = shots.filter((shot) => shot.photo);

    const previews = useRef<string[]>([]);
    useEffect(() => () => previews.current.forEach((url) => URL.revokeObjectURL(url)), []);

    // Keeps what the administrator typed, so a lost signal or a closed tab doesn't take it...
    useEffect(() => {
        if (draft === null) {
            return;
        }

        const saving = window.setTimeout(() => {
            const typed: Record<string, unknown> = {
                description: description === '' ? null : description,
                category_id: Number(categoryId),
                price: price === '' ? '0' : price,
            };
            if (name !== '') {
                typed.name = name;
            }

            void patchJSON(`/products/drafts/${draft}`, typed).catch(() => undefined);
        }, 1200);

        return () => window.clearTimeout(saving);
    }, [draft, name, description, categoryId, price]);

    async function draftID(): Promise<number> {
        if (draft !== null) {
            return draft;
        }

        const created = await postJSON<Product>('/products/drafts');
        setDraft(created.id);

        return created.id;
    }

    async function take(files: FileList | null) {
        if (!files || files.length === 0) {
            return;
        }
        setNotice('');

        let id: number;
        try {
            id = await draftID();
        } catch (failure) {
            setNotice(failure instanceof Error ? failure.message : 'No se pudo empezar el producto.');

            return;
        }

        for (const file of Array.from(files)) {
            const preview = URL.createObjectURL(file);
            previews.current.push(preview);

            const shot: Shot = { key: `${file.name}-${Date.now()}-${Math.random()}`, preview, file };
            setShots((current) => [...current, shot]);
            void sendShot(id, shot);
        }
    }

    async function sendShot(id: number, shot: Shot) {
        const form = new FormData();
        form.append('photo', await shrink(shot.file));

        try {
            const photo = await upload<ProductPhoto>(`/products/${id}/images`, form);
            setShots((current) =>
                current.map((one) => (one.key === shot.key ? { ...one, photo, failed: false } : one)),
            );
        } catch (failure) {
            setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, failed: true } : one)));
            setNotice(failure instanceof Error ? failure.message : 'Una foto no se pudo subir.');
        }
    }

    function retry(shot: Shot) {
        if (draft === null) {
            return;
        }

        setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, failed: false } : one)));
        void sendShot(draft, shot);
    }

    async function discard(shot: Shot) {
        if (shot.photo && draft !== null) {
            try {
                await destroy(`/products/${draft}/images/${shot.photo.id}`);
            } catch {
                setNotice('No se pudo quitar la foto. Intenta de nuevo.');

                return;
            }
        }

        setShots((current) => current.filter((one) => one.key !== shot.key));
    }

    async function makeCover(shot: Shot) {
        if (!shot.photo || draft === null) {
            return;
        }

        try {
            const photos = await patchJSON<ProductPhoto[]>(`/products/${draft}/images/${shot.photo.id}`, {
                position: 0,
            });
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

    async function suggest() {
        if (draft === null || ready.length === 0) {
            return;
        }

        setSuggesting(true);
        setNotice('');
        try {
            const read = await postJSON<ProductSuggestion>(`/products/${draft}/suggestion`);
            if (read.name) {
                setName(read.name);
            }
            if (read.description) {
                setDescription(read.description);
            }
            if (read.category_id !== null) {
                setCategoryId(String(read.category_id));
            }
        } catch (failure) {
            setNotice(failure instanceof Error ? failure.message : 'El asistente no pudo leer la foto.');
        } finally {
            setSuggesting(false);
        }
    }

    function addWord(word: string) {
        setName((current) => (current === '' ? word : `${current} ${word}`.replace(/\s+/g, ' ')));
    }

    function toggleSize(size: string) {
        setSizes((current) =>
            current.some((row) => row.size === size)
                ? current.filter((row) => row.size !== size)
                : [...current, { size, stock: '1' }],
        );
    }

    function setStock(size: string, stock: string) {
        setSizes((current) => current.map((row) => (row.size === size ? { ...row, stock } : row)));
    }

    function copyLast() {
        if (!last) {
            return;
        }

        setName(last.name);
        setDescription(last.description ?? '');
        setCategoryId(String(last.category_id));
        setPrice(last.price);
        setSizes(last.variants.map((variant) => ({ size: variant.size, stock: String(variant.stock) })));
    }

    function publish() {
        if (draft === null) {
            setNotice('Saca una foto del producto para empezar.');

            return;
        }

        defaults.write('category', String(categoryId));
        defaults.write('price', price);
        defaults.write('sizes', JSON.stringify(sizes.map((row) => ({ size: row.size, stock: row.stock }))));

        setPublishing(true);
        setErrors({});
        router.post(
            `/products/${draft}/publication`,
            {
                name,
                category_id: Number(categoryId),
                description: description === '' ? null : description,
                price,
                active: true,
                sizes: sizes.map((row) => ({ size: row.size, stock: Number(row.stock || 0) })),
            },
            {
                onError: (failed) => setErrors(failed as Record<string, string>),
                onFinish: () => setPublishing(false),
            },
        );
    }

    const sizeErrors = Object.entries(errors).filter(([key]) => key.startsWith('sizes'));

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
                {categories.length === 0 && (
                    <p className="border border-ochre/40 bg-ochre/10 px-3 py-2 text-sm font-semibold text-ochre">
                        Primero crea una categoría en el panel.
                    </p>
                )}

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">1. Fotos</h2>

                    <button
                        type="button"
                        onClick={() => camera.current?.click()}
                        disabled={shots.length >= 6}
                        className="flex w-full flex-col items-center justify-center gap-2 border-2 border-dashed border-thread/50 bg-thread/5 px-4 py-8 font-semibold text-thread-dark active:bg-thread/15 disabled:opacity-50"
                    >
                        <Camera className="size-8" aria-hidden />
                        {shots.length === 0 ? 'Sacar la foto principal' : 'Agregar otra toma'}
                        <span className="text-xs font-normal text-ink-soft">
                            {shots.length === 0 ? 'Se abre la cámara del celular' : `${ready.length} de 6 listas`}
                        </span>
                    </button>
                    <input
                        ref={camera}
                        type="file"
                        accept="image/*"
                        capture="environment"
                        multiple
                        className="sr-only"
                        onChange={(event) => {
                            void take(event.target.files);
                            event.target.value = '';
                        }}
                    />

                    {shots.length > 0 && (
                        <ul className="mt-3 grid grid-cols-3 gap-2">
                            {shots.map((shot, index) => (
                                <li key={shot.key} className="relative aspect-[3/4] overflow-hidden bg-linen">
                                    <img src={shot.preview} alt="" className="size-full object-cover" />
                                    {!shot.photo && !shot.failed && (
                                        <span className="absolute inset-0 flex items-center justify-center bg-ink/40 text-paper">
                                            <Loader className="size-5 animate-spin" aria-label="Subiendo" />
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
                                    {shot.photo && index === 0 && (
                                        <span className="absolute bottom-0 left-0 bg-ink/70 px-1.5 py-0.5 text-[10px] font-semibold text-paper uppercase">
                                            Portada
                                        </span>
                                    )}
                                    {shot.photo && index > 0 && (
                                        <button
                                            type="button"
                                            onClick={() => void makeCover(shot)}
                                            aria-label="Hacer portada"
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
                    )}
                    {errors.photos && <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.photos}</p>}
                </section>

                <section className="border border-ink/15 bg-paper p-4">
                    <div className="mb-3 flex items-center justify-between gap-3">
                        <h2 className="font-display text-base font-semibold">2. Nombre y descripción</h2>
                        {assistant && (
                            <Button
                                size="sm"
                                onClick={() => void suggest()}
                                disabled={suggesting || ready.length === 0}
                            >
                                <Sparkles className="size-4" aria-hidden />
                                {suggesting ? 'Leyendo…' : 'Sugerir'}
                            </Button>
                        )}
                    </div>

                    <Field label="Nombre" error={errors.name}>
                        <Input
                            value={name}
                            onChange={(event) => setName(event.target.value)}
                            placeholder="Camisa de lino blanca"
                            autoCapitalize="sentences"
                            enterKeyHint="done"
                        />
                    </Field>

                    <div className="mt-3 space-y-2">
                        {chips.map(([kind, words]) => (
                            <div key={kind} className="flex flex-wrap gap-1.5">
                                {words.map((word) => (
                                    <button
                                        key={word.id}
                                        type="button"
                                        onClick={() => addWord(word.value)}
                                        className="border border-ink/20 px-2.5 py-1 text-sm font-semibold text-ink active:bg-thread active:text-paper"
                                    >
                                        {word.value}
                                    </button>
                                ))}
                            </div>
                        ))}
                        {name !== '' && (
                            <button
                                type="button"
                                onClick={() => setName('')}
                                className="text-xs font-semibold text-ink-soft underline"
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
                            placeholder="Tela, corte, cómo queda…"
                            autoCapitalize="sentences"
                        />
                    </Field>
                    <p className="mt-1 flex items-center gap-1.5 text-xs text-ink-soft">
                        <Mic className="size-3.5" aria-hidden />
                        El dictado del teclado escribe por ti.
                    </p>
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
                        <Field label="Precio (Bs)" error={errors.price}>
                            <Input
                                value={price}
                                onChange={(event) => setPrice(event.target.value)}
                                type="text"
                                inputMode="decimal"
                                placeholder="149.90"
                            />
                        </Field>
                    </div>
                </section>

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">4. Tallas y stock</h2>
                    <div className="flex flex-wrap gap-2">
                        {commonSizes.map((size) => {
                            const chosen = sizes.some((row) => row.size === size);

                            return (
                                <button
                                    key={size}
                                    type="button"
                                    onClick={() => toggleSize(size)}
                                    aria-pressed={chosen}
                                    className={`flex min-w-14 items-center justify-center gap-1 border px-3 py-2 text-sm font-semibold ${
                                        chosen ? 'border-transparent bg-thread text-paper' : 'border-ink/20 text-ink'
                                    }`}
                                >
                                    {chosen && <Check className="size-3.5" aria-hidden />}
                                    {size}
                                </button>
                            );
                        })}
                    </div>

                    {sizes.length > 0 && (
                        <ul className="mt-3 space-y-2">
                            {sizes.map((row) => (
                                <li key={row.size} className="grid grid-cols-[3rem_1fr_auto] items-center gap-3">
                                    <span className="font-display text-base font-bold">{row.size}</span>
                                    <Input
                                        value={row.stock}
                                        onChange={(event) => setStock(row.size, event.target.value)}
                                        type="number"
                                        min="0"
                                        step="1"
                                        inputMode="numeric"
                                        aria-label={`Unidades de la talla ${row.size}`}
                                    />
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        onClick={() => toggleSize(row.size)}
                                        aria-label={`Quitar la talla ${row.size}`}
                                    >
                                        <Trash2 className="size-4" aria-hidden />
                                    </Button>
                                </li>
                            ))}
                        </ul>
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

            <div className="fixed inset-x-0 bottom-0 z-20 border-t border-ink/15 bg-paper px-4 py-3">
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
        </div>
    );
}
