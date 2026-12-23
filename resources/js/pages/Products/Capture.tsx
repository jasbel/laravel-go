import { useEffect, useMemo, useRef, useState } from 'react';
import { Head, Link, router } from '@inertiajs/react';
import {
    Camera as CameraIcon,
    Check,
    ChevronDown,
    Copy,
    ImagePlus,
    Loader,
    Plus,
    RotateCcw,
    Scissors,
    Sparkles,
    Star,
    Trash2,
    X,
} from 'lucide-react';
import { Button, Field, Input, Select, Textarea, Thumb } from '@/components/ui';
import Camera from '@/components/capture/Camera';
import Chips from '@/components/capture/Chips';
import { destroy, patchJSON, postJSON, upload } from '@/lib/http';
import { dateTime, PRODUCT_CONDITIONS, useAsset } from '@/lib/format';
import { shrink } from '@/lib/image';
import { suggest as suggestedPrice } from '@/lib/prices';
import type { Stage } from '@/lib/cutout';
import type {
    Category,
    MainStoreSection,
    PriceRule,
    Product,
    ProductCondition,
    ProductPhoto,
    ProductPreset,
    ProductSuggestion,
    ProductVariant,
    Shop,
    SizeGroup,
} from '@/types';

type Props = {
    section?: MainStoreSection;
    categories: Category[];
    shops?: Shop[];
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

type ToyVariantRow = { name: string; stock: string };

const SINGLE_VARIANT = 'Único';

type Shot = {
    key: string;
    preview: string;
    photo?: ProductPhoto;
    failed?: boolean;
    file?: File;
    /** Si el fondo se le está quitando en este momento. */
    cutting?: boolean;
};

/** Una talla cargada: casi todo entra por docenas, y las sueltas son el resto. */
type Size = { size: string; dozens: string; loose: string };

const decimal = new Intl.NumberFormat('es-BO', { maximumFractionDigits: 2 });

function count(total: number, one: string, many: string): string {
    return `${decimal.format(total)} ${total === 1 ? one : many}`;
}

/** Unas docenas tal como se escriben: coma o punto, y nunca más de dos decimales. */
function readDozens(typed: string): string {
    const cleaned = typed.replace(/[^\d,.]/g, '');
    const at = cleaned.search(/[,.]/);

    if (at === -1) {
        return cleaned;
    }

    const decimals = cleaned
        .slice(at + 1)
        .replace(/\D/g, '')
        .slice(0, 2);

    return `${cleaned.slice(0, at)}${cleaned[at]}${decimals}`;
}

/** Lo que dicen unas docenas escritas: el número tal cual y las prendas que son, siempre enteras. */
function dozenOf(typed: string): { written: number; units: number } {
    const written = Number(typed.replace(',', '.'));

    return Number.isNaN(written) ? { written: 0, units: 0 } : { written, units: Math.round(written * 12) };
}

const unitsOf = (row: Size) => dozenOf(row.dozens).units + (Number(row.loose) || 0);

const splitUnits = (stock: number): { dozens: string; loose: string } => ({
    dozens: Math.floor(stock / 12) === 0 ? '' : String(Math.floor(stock / 12)),
    loose: stock % 12 === 0 ? '' : String(stock % 12),
});

/** Reparte unas prendas entre tallas sin partir ninguna: las de más van a las tallas chicas. */
function shares(units: number, sizes: number): number[] {
    return Array.from({ length: sizes }, (_, index) => Math.floor(units / sizes) + (index < units % sizes ? 1 : 0));
}

/** Lo que dice la línea bajo cada talla: cuántas docenas son y a cuántas prendas sale. */
function described(row: Size): string {
    const { written, units: inDozens } = dozenOf(row.dozens);
    const units = unitsOf(row);
    if (units === 0) {
        return `Sin prendas de la talla ${row.size}`;
    }

    const parts = [
        written > 0 ? count(written, 'docena', 'docenas') : '',
        units > inDozens ? count(units - inDozens, 'suelta', 'sueltas') : '',
    ];

    return `${parts.filter(Boolean).join(' y ')} · ${count(units, 'prenda', 'prendas')} de la talla ${row.size}`;
}

/** Las tallas en el orden del catálogo, de la más chica a la más grande. */
function inOrder(rows: Size[], catalog: string[]): Size[] {
    const at = (size: string) => {
        const index = catalog.indexOf(size);

        return index === -1 ? catalog.length : index;
    };

    return [...rows].sort((a, b) => at(a.size) - at(b.size));
}

/** «Añero» era la talla 0 con otro nombre: lo que se cargó con los dos se junta en la 0. */
function knownSizes(rows: Size[], catalog: string[]): Size[] {
    const merged: Size[] = [];

    for (const row of rows) {
        const size = row.size === 'Añero' ? '0' : row.size;
        const found = merged.find((one) => one.size === size);

        if (found) {
            merged[merged.indexOf(found)] = { size, ...splitUnits(unitsOf(found) + unitsOf(row)) };
        } else {
            merged.push({ ...row, size });
        }
    }

    return inOrder(merged, catalog);
}

/** Las tallas de un producto guardado, listas para editarse en la captura. */
function ofVariants(variants: ProductVariant[]): Size[] {
    return variants.map((variant) => ({ size: variant.size, ...splitUnits(variant.stock) }));
}

function savedSizes(catalog: string[]): Size[] {
    try {
        const saved = JSON.parse(defaults.read('sizes') ?? '[]') as Partial<Size>[];

        return knownSizes(
            saved
                .filter((row): row is Size => typeof row.size === 'string')
                .map((row) => ({ size: row.size, dozens: row.dozens ?? '', loose: row.loose ?? '' })),
            catalog,
        );
    } catch {
        return [];
    }
}

/** What each photo is in the product, in the order they are usually taken. */
const profiles = ['Portada', 'Espalda', 'Detalle', 'Etiqueta', 'Foto 5', 'Foto 6'];

/** Lo que el recortador de fondos está haciendo, dicho para quien espera. */
function progressOf(stage: Stage): string {
    switch (stage.step) {
        case 'downloading':
            return `Bajando el recortador de fondos… ${Math.round(stage.ratio * 100)}%`;
        case 'starting':
            return 'Preparando el recortador de fondos…';
        case 'working':
            return 'Quitando el fondo de la foto…';
        case 'done':
            return '';
    }
}

/** What the last product this phone loaded used, so the next one starts filled in. */
const defaults = {
    read: (key: string) => (typeof window === 'undefined' ? null : window.localStorage.getItem(`capture.${key}`)),
    write: (key: string, value: string) => window.localStorage.setItem(`capture.${key}`, value),
};

export default function Capture({
    categories,
    shops = [],
    presets,
    sizeGroups,
    priceRules,
    last,
    assistant,
    drafts,
    draft,
    section: initialSection,
}: Props) {
    const asset = useAsset();
    const activeSection: MainStoreSection =
        draft?.section === 'toys' || initialSection === 'toys'
            ? 'toys'
            : draft?.section === 'bazar' || initialSection === 'bazar'
              ? 'bazar'
              : 'apparel';
    const isToy = activeSection === 'toys';
    const isBazar = activeSection === 'bazar';
    const isUnit = isToy || isBazar;
    // Cada sección guarda sus defaults aparte: lo que se repite cargando ropa
    // no tiene nada que ver con juguetes ni con Bazar USA.
    const memory = activeSection === 'apparel' ? 'capture' : `capture.${activeSection}`;
    const defaultsOf = {
        read: (key: string) => (typeof window === 'undefined' ? null : window.localStorage.getItem(`${memory}.${key}`)),
        write: (key: string, value: string) => window.localStorage.setItem(`${memory}.${key}`, value),
    };
    const [id, setId] = useState<number | null>(draft?.id ?? null);
    const [known, setKnown] = useState(presets);
    const [shots, setShots] = useState<Shot[]>(() =>
        (draft?.images ?? []).map((image) => ({
            key: `saved-${image.id}`,
            preview: asset(image.path),
            photo: { id: image.id, path: image.path, position: image.position, url: asset(image.path) },
        })),
    );
    const startingName = draft === undefined || draft.name === 'Borrador' ? '' : draft.name;
    const [name, setName] = useState(startingName);
    // Las palabras para armar el nombre a mano se pliegan en cuanto hay un
    // nombre, escrito a mano o leído por el asistente, para que no parezcan
    // etiquetas del producto.
    const [words, setWords] = useState(startingName === '');
    const [description, setDescription] = useState(draft?.description ?? '');
    const [condition, setCondition] = useState<ProductCondition>(() => draft?.condition ?? 'new');
    const [categoryId, setCategoryId] = useState(() =>
        String(draft?.category_id ?? defaultsOf.read('category') ?? last?.category_id ?? categories[0]?.id ?? ''),
    );
    // La marca se recuerda como la categoría: quien carga una tanda de Nasdix
    // no la elige en cada prenda.
    const [shopId, setShopId] = useState(() => (draft ? String(draft.shop_id ?? '') : (defaultsOf.read('shop') ?? '')));
    const [price, setPrice] = useState(() =>
        draft && Number(draft.price) > 0 ? String(Number(draft.price)) : (defaultsOf.read('price') ?? ''),
    );
    const [dozenPrice, setDozenPrice] = useState(() =>
        isUnit
            ? ''
            : draft && Number(draft.dozen_price) > 0
              ? String(Number(draft.dozen_price))
              : (defaultsOf.read('dozen') ?? ''),
    );
    const catalog = sizeGroups.flatMap((group) => group.sizes);
    const [sizes, setSizes] = useState<Size[]>(() =>
        draft && draft.variants.length > 0 ? knownSizes(ofVariants(draft.variants), catalog) : savedSizes(catalog),
    );
    // Un juguete se carga por unidad única salvo que tenga modelos o colores:
    // entonces cada uno es una variante con su propio stock.
    const singleSaved = (value: Product | null | undefined): boolean =>
        Boolean(value && value.variants.length === 1 && value.variants[0].size === SINGLE_VARIANT);
    // Un juguete nuevo abre por unidad única: es lo común. Solo arranca con
    // variantes si así lo cerró la captura anterior, y siempre con las filas
    // vacías: el stock de un juguete no se hereda de otro.
    const [toySingle, setToySingle] = useState<boolean>(() => defaultsOf.read('single') !== '0');
    const [toyStock, setToyStock] = useState<string>(() => {
        const saved = draft?.variants.find((variant) => variant.size === SINGLE_VARIANT);

        return saved ? String(saved.stock) : '';
    });
    const [toyVariants, setToyVariants] = useState<ToyVariantRow[]>(() =>
        draft && draft.variants.some((variant) => variant.size !== SINGLE_VARIANT)
            ? draft.variants
                  .filter((variant) => variant.size !== SINGLE_VARIANT)
                  .map((variant) => ({ name: variant.size, stock: String(variant.stock) }))
            : [{ name: '', stock: '' }],
    );
    // Las docenas escritas para repartir entre las tallas de cada grupo.
    const [dozensByGroup, setDozensByGroup] = useState<Record<string, string>>({});
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [notice, setNotice] = useState('');
    // Lo que el asistente está haciendo con la portada. Se ve en la pantalla y también
    // dentro de la cámara, que sigue abierta encima mientras él lee la foto.
    const [reading, setReading] = useState<{ busy: boolean; message: string }>({ busy: false, message: '' });
    const [publishing, setPublishing] = useState(false);
    const [camera, setCamera] = useState(false);
    // Quitar el fondo se queda prendido entre productos: quien lo usa lo usa
    // para todo el lote que está cargando.
    const [cutBackground, setCutBackground] = useState(() => defaultsOf.read('cutout') === '1');
    const [cutting, setCutting] = useState('');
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
    const total = sizes.reduce((sum, row) => sum + unitsOf(row), 0);

    // El precio sugerido es de la ropa: se recalcula solo con la categoría, el
    // nombre y las tallas, y llena los campos vacíos una vez por regla.
    const suggestion = useMemo(
        () =>
            isUnit
                ? null
                : suggestedPrice(priceRules, sizeGroups, { categoryId, name, sizes: sizes.map((row) => row.size) }),
        [isUnit, priceRules, sizeGroups, categoryId, name, sizes],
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
            shop_id: shopId === '' ? null : Number(shopId),
        };
        if (isBazar) {
            typed.condition = condition;
        }
        if (name !== '') {
            typed.name = name;
        }
        if (price !== '') {
            typed.price = price;
        }
        if (dozenPrice !== '' && !isUnit) {
            typed.dozen_price = dozenPrice;
        }

        const saving = window.setTimeout(() => {
            void patchJSON(`/products/drafts/${id}`, typed).catch(() => undefined);
        }, 1200);

        return () => window.clearTimeout(saving);
    }, [id, name, description, categoryId, shopId, condition, price, dozenPrice, isBazar, isUnit]);

    async function ensureDraft(): Promise<number> {
        if (id !== null) {
            return id;
        }

        const created = await postJSON<Product>(
            '/products/drafts',
            activeSection === 'apparel' ? undefined : { section: activeSection },
        );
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

    /**
     * Prende o apaga el recorte de fondo. Prenderlo baja el modelo en ese
     * momento, mientras el administrador encuadra la foto, para que el primer
     * recorte no sea el que lo hace esperar.
     */
    function toggleCutout(on: boolean) {
        setCutBackground(on);
        defaultsOf.write('cutout', on ? '1' : '');
        if (!on) {
            return;
        }

        void (async () => {
            try {
                const tool = await import('@/lib/cutout');
                if (!tool.supported()) {
                    setCutBackground(false);
                    defaultsOf.write('cutout', '');
                    setNotice('Este navegador no puede quitar el fondo. Las fotos se suben tal como salen.');

                    return;
                }

                await tool.warmUp((stage) => setCutting(progressOf(stage)));
            } catch {
                setNotice('No se pudo preparar el recortador de fondos. Revisa tu señal e intenta de nuevo.');
            } finally {
                setCutting('');
            }
        })();
    }

    /**
     * La foto con el fondo quitado, o la original si no se pudo. Un recorte
     * fallido no puede costarle la foto a quien la acaba de sacar.
     */
    async function withoutBackground(shot: Shot, file: File): Promise<File> {
        setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, cutting: true } : one)));

        try {
            const { cutout } = await import('@/lib/cutout');
            const cut = await cutout(file, (stage) => setCutting(progressOf(stage)));

            // La miniatura pasa a ser el recorte, que es lo que se va a publicar.
            const preview = URL.createObjectURL(cut);
            previews.current.push(preview);
            setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, preview } : one)));

            return cut;
        } catch {
            setNotice('No se pudo quitar el fondo de una foto. La subimos tal como está.');

            return file;
        } finally {
            setCutting('');
            setShots((current) => current.map((one) => (one.key === shot.key ? { ...one, cutting: false } : one)));
        }
    }

    async function sendShot(draftID: number, shot: Shot): Promise<boolean> {
        let file = shot.file ?? new File([], 'foto');
        if (cutBackground && shot.file) {
            file = await withoutBackground(shot, shot.file);
        }

        const form = new FormData();
        form.append('photo', await shrink(file));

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
                setWords(false);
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

    // Una palabra que el administrador acaba de enseñar se ofrece desde entonces.
    function remember(preset: ProductPreset) {
        setKnown((current) => (current.some((one) => one.id === preset.id) ? current : [...current, preset]));
    }

    function toggleSize(size: string) {
        setSizes((current) =>
            current.some((row) => row.size === size)
                ? current.filter((row) => row.size !== size)
                : inOrder([...current, { size, dozens: '1', loose: '' }], catalog),
        );
    }

    /** Reparte unas docenas parejo entre las tallas de un grupo, y las deja en orden de talla. */
    function spread(group: SizeGroup) {
        const units = dozenOf(dozensByGroup[group.name] ?? '').units;
        if (units === 0) {
            return;
        }

        const split = shares(units, group.sizes.length);
        const rows = group.sizes.map((size, index) => ({ size, ...splitUnits(split[index]) }));

        setSizes((current) => inOrder([...current.filter((row) => !group.sizes.includes(row.size)), ...rows], catalog));
        setDozensByGroup((current) => ({ ...current, [group.name]: '' }));
    }

    function setStock(size: string, change: Partial<Size>) {
        setSizes((current) => current.map((row) => (row.size === size ? { ...row, ...change } : row)));
    }

    function copyLast() {
        if (!last) {
            return;
        }

        setName(last.name);
        setWords(false);
        setDescription(last.description ?? '');
        setCategoryId(String(last.category_id));
        setPrice(last.price);
        if (isBazar && last.condition) {
            setCondition(last.condition);
        }
        if (isUnit) {
            setToySingle(singleSaved(last));
            const only = last.variants.find((variant) => variant.size === SINGLE_VARIANT);
            if (only) {
                setToyStock(String(only.stock));
            }
            setToyVariants(
                last.variants
                    .filter((variant) => variant.size !== SINGLE_VARIANT)
                    .map((variant) => ({ name: '', stock: String(variant.stock) })),
            );
            setDozenPrice('');

            return;
        }

        setDozenPrice(Number(last.dozen_price) > 0 ? String(Number(last.dozen_price)) : '');
        setSizes(knownSizes(ofVariants(last.variants), catalog));
    }

    /** Las variantes del producto por unidad tal como las pide la publicación. */
    function toySizes(): { size: string; stock: number }[] {
        if (toySingle) {
            return [{ size: SINGLE_VARIANT, stock: Number(toyStock) || 0 }];
        }

        return toyVariants.map((row) => ({ size: row.name.trim(), stock: Number(row.stock) || 0 }));
    }

    function publish() {
        if (id === null) {
            setNotice('Sacar una foto es el primer paso: abre la cámara para empezar.');

            return;
        }

        defaultsOf.write('category', String(categoryId));
        defaultsOf.write('price', price);
        if (isUnit) {
            defaultsOf.write('single', toySingle ? '1' : '0');
        } else {
            defaultsOf.write('dozen', dozenPrice);
            defaultsOf.write('sizes', JSON.stringify(sizes));
        }

        setPublishing(true);
        setErrors({});
        router.post(
            `/products/${id}/publication`,
            {
                name,
                category_id: Number(categoryId),
                shop_id: shopId === '' ? null : Number(shopId),
                ...(isBazar ? { condition } : {}),
                description: description === '' ? null : description,
                price,
                dozen_price: isUnit || dozenPrice === '' ? '0' : dozenPrice,
                active: true,
                sizes: isUnit ? toySizes() : sizes.map((row) => ({ size: row.size, stock: unitsOf(row) })),
            },
            {
                onError: (failed) => setErrors(failed as Record<string, string>),
                onFinish: () => setPublishing(false),
            },
        );
    }

    const listHref = activeSection === 'apparel' ? '/products' : `/products?section=${activeSection}`;
    const captureSelfHref =
        activeSection === 'apparel' ? '/products/capture' : `/products/capture?section=${activeSection}`;

    return (
        <div className="grain flex min-h-screen flex-col bg-linen">
            <Head
                title={
                    isToy
                        ? 'Agregar juguete · Hilo'
                        : isBazar
                          ? 'Agregar en Bazar USA · Hilo'
                          : 'Agregar producto · Hilo'
                }
            />

            <header className="sticky top-0 z-20 flex items-center justify-between gap-3 border-b border-ink/15 bg-paper px-4 py-3">
                <Link href={listHref} className="flex items-center gap-1.5 text-sm font-semibold text-ink-soft">
                    <X className="size-4" aria-hidden />
                    Salir
                </Link>
                <span className="font-display text-lg font-bold">
                    {isToy ? 'Agregar juguete' : isBazar ? 'Agregar en Bazar USA' : 'Agregar producto'}
                </span>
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

                {cutting && (
                    <p
                        role="status"
                        aria-live="polite"
                        className="flex items-start gap-2 border border-ink/20 bg-linen px-3 py-2 text-sm font-semibold text-ink"
                    >
                        <Loader className="mt-0.5 size-4 shrink-0 animate-spin" aria-hidden />
                        {cutting}
                    </p>
                )}

                {draft && (
                    <p className="border border-ochre/40 bg-ochre/10 px-3 py-2 text-sm text-ink">
                        Sigues con un producto que dejaste a medias.{' '}
                        <Link
                            href={captureSelfHref}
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
                                    href={listHref}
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
                        {isToy
                            ? 'Primero crea una categoría de juguetes en Categorías, sección Juguetes.'
                            : isBazar
                              ? 'Primero crea una categoría de Bazar USA en Categorías.'
                              : 'Primero crea una categoría en el panel.'}
                    </p>
                )}

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">1. Fotos</h2>

                    <label className="mb-3 flex items-start gap-3 border border-ink/15 bg-linen px-3 py-2.5">
                        <input
                            type="checkbox"
                            checked={cutBackground}
                            onChange={(event) => toggleCutout(event.target.checked)}
                            className="mt-0.5 size-5 shrink-0 accent-thread"
                        />
                        <span className="min-w-0 flex-1 text-sm">
                            <span className="flex items-center gap-1.5 font-semibold">
                                <Scissors className="size-4 shrink-0" aria-hidden />
                                Quitar el fondo
                            </span>
                            <span className="mt-0.5 block text-xs text-ink-soft">
                                {isToy
                                    ? 'El juguete queda solo, sin la mesa ni la mano. Pasa dentro del teléfono y la primera vez baja 4,5 MB.'
                                    : isBazar
                                      ? 'El producto queda solo, sin la mesa ni la mano. Pasa dentro del teléfono y la primera vez baja 4,5 MB.'
                                      : 'La prenda queda sola, sin la pared ni la mesa. Pasa dentro del teléfono y la primera vez baja 4,5 MB.'}
                            </span>
                        </span>
                    </label>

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
                                        {shot.cutting && (
                                            <span className="absolute inset-0 flex flex-col items-center justify-center gap-1 bg-ink/60 px-1 text-center text-[10px] font-semibold text-paper">
                                                <Scissors className="size-5 animate-pulse" aria-hidden />
                                                Quitando el fondo
                                            </span>
                                        )}
                                        {!shot.photo && !shot.failed && !shot.cutting && (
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
                            onChange={(event) => {
                                setName(event.target.value);
                                setWords(event.target.value === '');
                            }}
                            aria-busy={reading.busy}
                            placeholder={
                                reading.busy
                                    ? 'Leyendo la foto…'
                                    : isToy
                                      ? 'Auto clásico escala 1:64'
                                      : isBazar
                                        ? 'Termo térmico acero inoxidable 900 ml'
                                        : 'Camisa de lino blanca'
                            }
                            autoCapitalize="sentences"
                            enterKeyHint="done"
                        />
                    </Field>

                    {/* Las palabras solo sirven para armar el nombre a mano: en cuanto hay
                        un nombre quedan plegadas en un enlace, para que no parezcan
                        etiquetas del producto. Tocarlas las mantiene abiertas. */}
                    {!isUnit && (
                        <div className="mt-3">
                            {words ? (
                                <Chips presets={known} categoryId={categoryId} onPick={addWord} onLearned={remember} />
                            ) : (
                                <button
                                    type="button"
                                    onClick={() => setWords(true)}
                                    aria-expanded={false}
                                    className="flex w-full items-center justify-center gap-1.5 border border-dashed border-ink/25 px-3 py-2.5 text-sm font-semibold text-ink-soft"
                                >
                                    <ChevronDown className="size-4" aria-hidden />
                                    Armar el nombre con palabras
                                </button>
                            )}
                            {name !== '' && (
                                <div className="mt-2 flex items-center justify-between gap-3 text-xs font-semibold text-ink-soft">
                                    {words && (
                                        <button type="button" onClick={() => setWords(false)} className="underline">
                                            Ocultar las palabras
                                        </button>
                                    )}
                                    <button
                                        type="button"
                                        onClick={() => {
                                            setName('');
                                            setWords(true);
                                        }}
                                        className="ml-auto underline"
                                    >
                                        Borrar el nombre
                                    </button>
                                </div>
                            )}
                        </div>
                    )}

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
                            placeholder={
                                reading.busy
                                    ? 'Leyendo la foto…'
                                    : isToy
                                      ? 'Medidas aproximadas, material, escala…'
                                      : isBazar
                                        ? 'Marca, detalles, accesorios que incluye…'
                                        : 'Tela, corte, cómo queda…'
                            }
                            autoCapitalize="sentences"
                        />
                    </Field>
                </section>

                <section className="border border-ink/15 bg-paper p-4">
                    <h2 className="mb-3 font-display text-base font-semibold">
                        {isBazar ? '3. Categoría, estado y precio' : '3. Categoría y precio'}
                    </h2>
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
                        {shops.length > 0 && (
                            <Field label="Marca" error={errors.shop_id}>
                                <Select
                                    value={shopId}
                                    onChange={(event) => {
                                        setShopId(event.target.value);
                                        defaultsOf.write('shop', event.target.value);
                                    }}
                                >
                                    <option value="">Solo la tienda general</option>
                                    {shops.map((shop) => (
                                        <option key={shop.id} value={shop.id}>
                                            {shop.name}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                        )}
                        <Field
                            label={isUnit ? 'Precio por unidad (Bs)' : 'Precio sugerido por unidad (Bs)'}
                            error={errors.price}
                            hint={
                                isToy
                                    ? 'Lo que paga el cliente por cada juguete.'
                                    : isBazar
                                      ? 'Lo que paga el cliente por este producto.'
                                      : 'Es una sugerencia: cámbialo si este producto vale otra cosa.'
                            }
                        >
                            <Input
                                value={price}
                                onChange={(event) => setPrice(event.target.value)}
                                type="text"
                                inputMode="decimal"
                                placeholder={isToy ? '35.00' : isBazar ? '85.00' : '70.00'}
                                className="text-lg font-semibold"
                            />
                        </Field>
                        {isBazar && (
                            <Field label="Estado" error={errors.condition} className="sm:col-span-2">
                                <div
                                    className="inline-flex flex-wrap border border-ink/25 bg-paper"
                                    role="group"
                                    aria-label="Estado del producto"
                                >
                                    {PRODUCT_CONDITIONS.map((option) => (
                                        <button
                                            key={option.value}
                                            type="button"
                                            onClick={() => setCondition(option.value)}
                                            aria-pressed={condition === option.value}
                                            className={`flex min-h-11 items-center gap-1.5 px-3.5 py-2 text-sm font-semibold ${
                                                condition === option.value ? 'bg-denim text-paper' : 'text-ink-soft'
                                            }`}
                                        >
                                            {condition === option.value && <Check className="size-3.5" aria-hidden />}
                                            {option.label}
                                        </button>
                                    ))}
                                </div>
                            </Field>
                        )}
                        {!isUnit && (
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
                        )}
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

                {isUnit ? (
                    <section className="border border-ink/15 bg-paper p-4">
                        <h2 className="mb-3 font-display text-base font-semibold">4. Stock y variantes</h2>
                        <p className="mb-4 text-xs text-ink-soft">
                            {isBazar
                                ? 'Un producto sin modelos ni colores se vende directo por unidad. Si tiene versiones, cada una lleva su propio stock.'
                                : 'Un juguete sin modelos ni colores se vende directo por unidad. Si tiene versiones, cada una lleva su propio stock.'}
                        </p>
                        <div className="mb-4 inline-flex border border-ink/25" role="group" aria-label="Tipo de stock">
                            <button
                                type="button"
                                onClick={() => setToySingle(true)}
                                aria-pressed={toySingle}
                                className={`flex min-h-11 items-center gap-1.5 px-3.5 py-2 text-sm font-semibold ${
                                    toySingle ? 'bg-denim text-paper' : 'text-ink-soft'
                                }`}
                            >
                                {toySingle && <Check className="size-3.5" aria-hidden />}
                                Unidad única
                            </button>
                            <button
                                type="button"
                                onClick={() => setToySingle(false)}
                                aria-pressed={!toySingle}
                                className={`flex min-h-11 items-center gap-1.5 px-3.5 py-2 text-sm font-semibold ${
                                    !toySingle ? 'bg-denim text-paper' : 'text-ink-soft'
                                }`}
                            >
                                {!toySingle && <Check className="size-3.5" aria-hidden />}
                                Con variantes
                            </button>
                        </div>

                        {toySingle ? (
                            <label className="block text-[11px] font-semibold tracking-wider text-ink-soft uppercase">
                                Unidades disponibles
                                <Input
                                    value={toyStock}
                                    onChange={(event) => setToyStock(event.target.value.replace(/[^\d]/g, ''))}
                                    type="number"
                                    min="0"
                                    step="1"
                                    inputMode="numeric"
                                    placeholder="0"
                                    className="mt-1 text-base font-semibold"
                                />
                            </label>
                        ) : (
                            <>
                                <ul className="divide-y divide-ink/10 border-y border-ink/10">
                                    {toyVariants.map((row, index) => (
                                        <li
                                            key={index}
                                            className="grid grid-cols-[minmax(0,1fr)_5.5rem_auto] items-center gap-2 py-2.5"
                                        >
                                            <Input
                                                value={row.name}
                                                onChange={(event) =>
                                                    setToyVariants((current) =>
                                                        current.map((one, at) =>
                                                            at === index ? { ...one, name: event.target.value } : one,
                                                        ),
                                                    )
                                                }
                                                placeholder="Ej. Rojo, Modelo A…"
                                                aria-label={`Nombre de la variante ${index + 1}`}
                                                autoCapitalize="sentences"
                                            />
                                            <Input
                                                value={row.stock}
                                                onChange={(event) =>
                                                    setToyVariants((current) =>
                                                        current.map((one, at) =>
                                                            at === index ? { ...one, stock: event.target.value } : one,
                                                        ),
                                                    )
                                                }
                                                type="number"
                                                min="0"
                                                step="1"
                                                inputMode="numeric"
                                                placeholder="0"
                                                aria-label={`Stock de la variante ${index + 1}`}
                                                className="text-center"
                                            />
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() =>
                                                    setToyVariants((current) =>
                                                        current.length > 1
                                                            ? current.filter((_, at) => at !== index)
                                                            : current,
                                                    )
                                                }
                                                disabled={toyVariants.length === 1}
                                                aria-label={`Quitar la variante ${index + 1}`}
                                            >
                                                <Trash2 className="size-4" aria-hidden />
                                            </Button>
                                        </li>
                                    ))}
                                </ul>
                                <Button
                                    size="sm"
                                    onClick={() => setToyVariants((current) => [...current, { name: '', stock: '' }])}
                                    className="mt-3"
                                >
                                    <Plus className="size-4" aria-hidden />
                                    Agregar variante
                                </Button>
                                <p className="mt-3 font-display text-sm font-bold tabular-nums">
                                    {count(
                                        toyVariants.reduce((sum, row) => sum + (Number(row.stock) || 0), 0),
                                        'unidad',
                                        'unidades',
                                    )}{' '}
                                    en total
                                </p>
                            </>
                        )}
                        {sizeErrors.length > 0 && (
                            <ul className="mt-2 space-y-1 text-xs font-semibold text-thread-dark">
                                {sizeErrors.map(([key, problem]) => (
                                    <li key={key}>{problem}</li>
                                ))}
                            </ul>
                        )}
                    </section>
                ) : (
                    <section className="border border-ink/15 bg-paper p-4">
                        <h2 className="mb-3 font-display text-base font-semibold">4. Tallas y cantidad</h2>
                        <p className="mb-4 text-xs text-ink-soft">
                            Casi todo entra por docena. Escribe cuántas y repártelas entre las tallas del grupo: acepta
                            coma, y 1,33 docenas son 16 prendas.
                        </p>
                        {sizeGroups.map((group) => {
                            const typed = dozensByGroup[group.name] ?? '';
                            const dozen = dozenOf(typed);
                            const split = shares(dozen.units, group.sizes.length);

                            return (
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
                                    <div className="mt-2 flex flex-wrap items-center gap-2">
                                        <div className="w-28 shrink-0">
                                            <Input
                                                value={typed}
                                                onChange={(event) =>
                                                    setDozensByGroup((current) => ({
                                                        ...current,
                                                        [group.name]: readDozens(event.target.value),
                                                    }))
                                                }
                                                type="text"
                                                inputMode="decimal"
                                                placeholder="Docenas"
                                                aria-label={`Docenas para repartir entre las tallas de ${group.name}`}
                                            />
                                        </div>
                                        <Button size="sm" onClick={() => spread(group)} disabled={dozen.units === 0}>
                                            Repartir
                                        </Button>
                                        {dozen.units > 0 && (
                                            <span className="text-xs text-ink-soft tabular-nums">
                                                {count(dozen.written, 'docena', 'docenas')} ·{' '}
                                                {count(dozen.units, 'prenda', 'prendas')}
                                                {group.sizes.length > 1 &&
                                                    (split[0] === split[split.length - 1]
                                                        ? `: ${split[0]} en cada talla`
                                                        : `: ${split.slice(0, -1).join(', ')} y ${split[split.length - 1]}`)}
                                            </span>
                                        )}
                                    </div>
                                    {group.hint && <p className="mt-1.5 text-xs text-ink-soft">{group.hint}</p>}
                                </div>
                            );
                        })}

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
                                                    onChange={(event) =>
                                                        setStock(row.size, { dozens: readDozens(event.target.value) })
                                                    }
                                                    type="text"
                                                    inputMode="decimal"
                                                    placeholder="0"
                                                    aria-label={`Docenas de la talla ${row.size}`}
                                                />
                                            </label>
                                            <label className="min-w-0 flex-1 text-[11px] font-semibold tracking-wider text-ink-soft uppercase">
                                                Sueltas
                                                <Input
                                                    value={row.loose}
                                                    onChange={(event) =>
                                                        setStock(row.size, { loose: event.target.value })
                                                    }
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
                                            {described(row)}
                                        </p>
                                    </li>
                                ))}
                            </ul>
                        )}

                        {sizes.length > 0 && (
                            <p className="mt-3 font-display text-sm font-bold tabular-nums">
                                {count(total, 'prenda', 'prendas')} en total · {count(total / 12, 'docena', 'docenas')}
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
                )}
            </main>

            <div className="fixed inset-x-0 bottom-0 z-20 border-t border-ink/15 bg-paper px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
                <div className="mx-auto flex max-w-xl items-center gap-3">
                    <Button
                        variant="primary"
                        onClick={publish}
                        disabled={publishing || uploading || ready.length === 0}
                        className="flex-1 py-3 text-base"
                    >
                        {publishing
                            ? 'Publicando…'
                            : uploading
                              ? 'Subiendo fotos…'
                              : isToy
                                ? 'Publicar en juguetes'
                                : isBazar
                                  ? 'Publicar en Bazar USA'
                                  : 'Publicar en la vitrina'}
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
