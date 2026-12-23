import { useEffect, useMemo, useRef, useState } from 'react';
import { Form, Link, usePage } from '@inertiajs/react';
import { Camera, Check, Plus, Scissors, Trash2 } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import Cutout from '@/components/Cutout';
import { Button, Card, Field, Input, PageHeader, Select, Textarea, Thumb } from '@/components/ui';
import { PRODUCT_CONDITIONS, useAsset } from '@/lib/format';
import { allSizes } from '@/lib/prices';
import type { Category, MainStoreSection, Product, ProductCondition, Shop, SizeGroup } from '@/types';

type Props = {
    product?: Product;
    categories: Category[];
    sizeGroups: SizeGroup[];
    section?: MainStoreSection;
    shops?: Shop[];
};

type SizeRow = { id: number; size: string; stock: string };

const SINGLE_VARIANT = 'Único';

const emptyRow = (): SizeRow => ({ id: 0, size: '', stock: '' });

const normalizeSection = (value?: string): MainStoreSection =>
    value === 'toys' ? 'toys' : value === 'bazar' ? 'bazar' : 'apparel';

export default function ProductForm({ product, categories, sizeGroups, section: initialSection, shops = [] }: Props) {
    const asset = useAsset();
    const { props } = usePage();
    const scope = props.auth.user?.admin_scope ?? 'all';
    const lockedSection: MainStoreSection | null = scope === 'bazar' ? 'bazar' : scope === 'toys' ? 'toys' : null;
    const editing = product !== undefined;
    const known = allSizes(sizeGroups);
    const [section, setSection] = useState<MainStoreSection>(() => {
        if (product) {
            return normalizeSection(product.section);
        }
        if (lockedSection) {
            return lockedSection;
        }

        return normalizeSection(initialSection);
    });
    const isToy = section === 'toys';
    const isBazar = section === 'bazar';
    const isUnit = isToy || isBazar;
    const [condition, setCondition] = useState<ProductCondition>(() => product?.condition ?? 'new');
    const sectionCategories = useMemo(
        () => categories.filter((category) => normalizeSection(category.section) === section),
        [categories, section],
    );
    const [categoryId, setCategoryId] = useState<string>(() => (product ? String(product.category_id) : ''));
    const productIsUnit = product ? product.section === 'toys' || product.section === 'bazar' : false;
    const [singleUnit, setSingleUnit] = useState<boolean>(() => {
        if (product) {
            return productIsUnit && product.variants.length === 1 && product.variants[0].size === SINGLE_VARIANT;
        }

        return isUnit;
    });
    const [singleStock, setSingleStock] = useState<string>(() =>
        product && productIsUnit && product.variants.length === 1 && product.variants[0].size === SINGLE_VARIANT
            ? String(product.variants[0].stock)
            : '',
    );
    const singleVariantId =
        product && productIsUnit && product.variants.length === 1 && product.variants[0].size === SINGLE_VARIANT
            ? product.variants[0].id
            : 0;
    const [rows, setRows] = useState<SizeRow[]>(() => {
        if (product && product.variants.length > 0) {
            return product.variants.map((variant) => ({
                id: variant.id,
                size: variant.size,
                stock: String(variant.stock),
            }));
        }

        return [emptyRow()];
    });
    const [removed, setRemoved] = useState<number[]>([]);
    const [chosen, setChosen] = useState<File[]>([]);
    // Cuál de las fotos elegidas está abierta en el recortador, si alguna.
    const [cutting, setCutting] = useState<number | null>(null);
    // Las que ya pasaron por el recortador, para no ofrecerlo dos veces.
    const [cut, setCut] = useState<string[]>([]);
    const picker = useRef<HTMLInputElement>(null);

    const previews = useMemo(() => chosen.map((file) => URL.createObjectURL(file)), [chosen]);
    useEffect(() => () => previews.forEach((url) => URL.revokeObjectURL(url)), [previews]);

    function switchSection(next: MainStoreSection) {
        if (editing || lockedSection || next === section) {
            return;
        }
        setSection(next);
        setCategoryId('');
        if (next === 'toys' || next === 'bazar') {
            setSingleUnit(true);
            setSingleStock('');
            setRows([emptyRow()]);
        } else {
            setSingleUnit(false);
            setRows([emptyRow()]);
        }
    }

    function switchVariantMode(simple: boolean) {
        setSingleUnit(simple);
        if (!simple && rows.length === 1 && rows[0].size === SINGLE_VARIANT) {
            setRows([{ id: 0, size: '', stock: singleStock }]);
        }
    }

    /**
     * Cambia una de las fotos elegidas por su recorte. El formulario sube lo que
     * tenga el input, así que hay que reemplazarlo ahí también.
     */
    function replace(index: number, file: File) {
        const files = chosen.map((one, at) => (at === index ? file : one));

        const box = new DataTransfer();
        files.forEach((one) => box.items.add(one));
        if (picker.current) {
            picker.current.files = box.files;
        }

        setChosen(files);
        setCut((current) => [...current, file.name]);
        setCutting(null);
    }

    const updateRow = (index: number, change: Partial<SizeRow>) =>
        setRows((current) => current.map((row, i) => (i === index ? { ...row, ...change } : row)));

    // Casi todo entra por docenas, así que el botón multiplica lo escrito por 12
    // en lugar de obligar a sumar a mano.
    const byDozen = (index: number, stock: string) => updateRow(index, { stock: String((Number(stock) || 1) * 12) });

    const removeRow = (index: number) =>
        setRows((current) => (current.length > 1 ? current.filter((_, i) => i !== index) : current));

    const toggleRemoved = (id: number) =>
        setRemoved((current) => (current.includes(id) ? current.filter((value) => value !== id) : [...current, id]));

    const backHref = section === 'apparel' ? '/products' : `/products?section=${section}`;

    return (
        <AppLayout
            title={
                editing
                    ? 'Editar producto'
                    : isToy
                      ? 'Nuevo juguete'
                      : isBazar
                        ? 'Nuevo en Bazar USA'
                        : 'Nuevo producto'
            }
        >
            <PageHeader
                title={
                    editing ? product.name : isToy ? 'Nuevo juguete' : isBazar ? 'Nuevo en Bazar USA' : 'Nuevo producto'
                }
                description={
                    editing
                        ? 'Los cambios aparecen en la vitrina en cuanto guardas.'
                        : isToy
                          ? 'Sube las fotos, define el stock (o variantes) y publica en la sección de juguetes.'
                          : isBazar
                            ? 'Sube las fotos, elige el estado (nuevo o usado), define el stock y publica en Bazar USA.'
                            : 'Sube las fotos, define las tallas y publica.'
                }
                actions={<Button href={backHref}>Volver a productos</Button>}
            />

            {!editing && !lockedSection && (
                <div
                    className="mb-6 inline-flex flex-wrap border border-ink/25 bg-paper"
                    role="group"
                    aria-label="Sección del producto"
                >
                    <button
                        type="button"
                        onClick={() => switchSection('apparel')}
                        aria-pressed={section === 'apparel'}
                        className={`px-4 py-2 text-sm font-semibold transition-colors ${
                            section === 'apparel' ? 'bg-denim text-paper' : 'text-ink-soft hover:text-ink'
                        }`}
                    >
                        Ropa
                    </button>
                    <button
                        type="button"
                        onClick={() => switchSection('toys')}
                        aria-pressed={isToy}
                        className={`px-4 py-2 text-sm font-semibold transition-colors ${
                            isToy ? 'bg-denim text-paper' : 'text-ink-soft hover:text-ink'
                        }`}
                    >
                        Juguetes diminutos
                    </button>
                    <button
                        type="button"
                        onClick={() => switchSection('bazar')}
                        aria-pressed={isBazar}
                        className={`px-4 py-2 text-sm font-semibold transition-colors ${
                            isBazar ? 'bg-denim text-paper' : 'text-ink-soft hover:text-ink'
                        }`}
                    >
                        Bazar USA
                    </button>
                </div>
            )}

            {product?.status === 'draft' && (
                <p className="seam mb-6 bg-linen px-4 py-3 text-sm text-ink">
                    Este producto aún es un borrador: no se ve en la vitrina. Se publica al guardar con «Visible en la
                    vitrina» activado, o puedes{' '}
                    <Link
                        href={`/products/capture?product=${product.id}`}
                        className="font-semibold text-thread-dark underline underline-offset-4"
                    >
                        terminarlo desde la captura
                    </Link>
                    .
                </p>
            )}

            <Form action={editing ? `/products/${product.id}` : '/products'} method={editing ? 'put' : 'post'}>
                {({ errors, processing }) => (
                    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_380px]">
                        <input type="hidden" name="section" value={section} />
                        {isUnit && <input type="hidden" name="dozen_price" value="0" />}
                        {isBazar && <input type="hidden" name="condition" value={condition} />}

                        <div className="space-y-6">
                            <Card
                                title={
                                    isToy
                                        ? 'Datos del juguete'
                                        : isBazar
                                          ? 'Datos del producto (Bazar USA)'
                                          : 'Datos del producto'
                                }
                            >
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="Nombre" error={errors.name} className="sm:col-span-2">
                                        <Input
                                            name="name"
                                            defaultValue={product?.name}
                                            required
                                            placeholder={
                                                isToy
                                                    ? 'Auto clásico escala 1:64'
                                                    : isBazar
                                                      ? 'Termo térmico acero inoxidable 900 ml'
                                                      : 'Camisa Oxford azul'
                                            }
                                        />
                                    </Field>
                                    <Field label="Categoría" error={errors.category_id}>
                                        <Select
                                            name="category_id"
                                            value={categoryId}
                                            onChange={(event) => setCategoryId(event.target.value)}
                                            required
                                        >
                                            <option value="" disabled>
                                                Elige una categoría
                                            </option>
                                            {sectionCategories.map((category) => (
                                                <option key={category.id} value={category.id}>
                                                    {category.name}
                                                </option>
                                            ))}
                                        </Select>
                                        {sectionCategories.length === 0 && (
                                            <p className="mt-2 text-xs text-ink-soft">
                                                No hay categorías de{' '}
                                                {isToy ? 'juguetes' : isBazar ? 'Bazar USA' : 'ropa'} aún.{' '}
                                                <Link
                                                    href="/categories"
                                                    className="font-semibold text-thread-dark underline"
                                                >
                                                    Crear una
                                                </Link>
                                            </p>
                                        )}
                                    </Field>
                                    {shops.length > 0 && (
                                        <ShopField shops={shops} value={product?.shop_id} error={errors.shop_id} />
                                    )}
                                    <Field
                                        label="Precio por unidad (Bs)"
                                        error={errors.price}
                                        hint="Hasta dos decimales, por ejemplo 85.00"
                                    >
                                        <Input
                                            name="price"
                                            type="text"
                                            inputMode="decimal"
                                            defaultValue={product?.price}
                                            required
                                            placeholder="0.00"
                                        />
                                    </Field>
                                    {isBazar && (
                                        <Field
                                            label="Estado del producto"
                                            error={errors.condition}
                                            hint="Se muestra al cliente en la vitrina."
                                            className="sm:col-span-2"
                                        >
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
                                                        className={`flex items-center gap-1.5 px-3.5 py-2 text-sm font-semibold transition-colors ${
                                                            condition === option.value
                                                                ? 'bg-denim text-paper'
                                                                : 'text-ink-soft hover:text-ink'
                                                        }`}
                                                    >
                                                        {condition === option.value && (
                                                            <Check className="size-3.5" aria-hidden />
                                                        )}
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
                                            hint="Solo lo ven los clientes con cuenta. En 0 no se vende por docena."
                                        >
                                            <Input
                                                name="dozen_price"
                                                type="text"
                                                inputMode="decimal"
                                                defaultValue={product?.dozen_price ?? '0'}
                                                placeholder="500.00"
                                            />
                                        </Field>
                                    )}
                                    <Field
                                        label="Slug"
                                        error={errors.slug}
                                        hint="Se genera desde el nombre si lo dejas vacío."
                                        className="sm:col-span-2"
                                    >
                                        <Input
                                            name="slug"
                                            defaultValue={product?.slug}
                                            placeholder={
                                                isToy
                                                    ? 'auto-clasico-escala-1-64'
                                                    : isBazar
                                                      ? 'termo-termico-900-ml'
                                                      : 'camisa-oxford-azul'
                                            }
                                        />
                                    </Field>
                                    <Field label="Descripción" error={errors.description} className="sm:col-span-2">
                                        <Textarea
                                            name="description"
                                            rows={5}
                                            defaultValue={product?.description ?? ''}
                                            placeholder={
                                                isToy
                                                    ? 'Medidas aproximadas, material, escala, detalles…'
                                                    : isBazar
                                                      ? 'Marca, detalles, accesorios que incluye, si la caja tiene algún detalle…'
                                                      : 'Tela, corte, cómo queda…'
                                            }
                                        />
                                    </Field>
                                </div>
                            </Card>

                            {isUnit ? (
                                <Card title="Stock y variantes">
                                    <div
                                        className="mb-4 inline-flex border border-ink/25"
                                        role="group"
                                        aria-label="Tipo de stock"
                                    >
                                        <button
                                            type="button"
                                            onClick={() => switchVariantMode(true)}
                                            aria-pressed={singleUnit}
                                            className={`px-3.5 py-2 text-xs font-semibold transition-colors ${
                                                singleUnit ? 'bg-denim text-paper' : 'text-ink-soft hover:text-ink'
                                            }`}
                                        >
                                            Unidad única
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => switchVariantMode(false)}
                                            aria-pressed={!singleUnit}
                                            className={`px-3.5 py-2 text-xs font-semibold transition-colors ${
                                                !singleUnit ? 'bg-denim text-paper' : 'text-ink-soft hover:text-ink'
                                            }`}
                                        >
                                            Con variantes (modelos / colores)
                                        </button>
                                    </div>

                                    {singleUnit ? (
                                        <div>
                                            <input type="hidden" name="variants[0][size]" value={SINGLE_VARIANT} />
                                            {singleVariantId > 0 && (
                                                <input type="hidden" name="variants[0][id]" value={singleVariantId} />
                                            )}
                                            <Field
                                                label="Stock disponible (unidades)"
                                                error={errors['variants.0.stock']}
                                                hint="En la vitrina se compra directo sin selector de talla ni variante."
                                            >
                                                <Input
                                                    name="variants[0][stock]"
                                                    type="number"
                                                    min="0"
                                                    step="1"
                                                    value={singleStock}
                                                    onChange={(event) => setSingleStock(event.target.value)}
                                                    placeholder="0"
                                                    required
                                                    className="sm:max-w-xs"
                                                />
                                            </Field>
                                        </div>
                                    ) : (
                                        <>
                                            <div className="mb-3 hidden grid-cols-[1fr_1fr_auto] gap-3 text-xs font-semibold tracking-wider text-ink-soft uppercase sm:grid">
                                                <span>Modelo / color</span>
                                                <span>Stock</span>
                                                <span />
                                            </div>
                                            <div className="space-y-2">
                                                {rows.map((row, index) => (
                                                    <div
                                                        key={row.id || `new-${index}`}
                                                        className="grid grid-cols-[1fr_1fr_auto] items-center gap-3"
                                                    >
                                                        <Input
                                                            name={`variants[${index}][size]`}
                                                            value={row.size}
                                                            onChange={(event) =>
                                                                updateRow(index, { size: event.target.value })
                                                            }
                                                            placeholder="Ej. Rojo, Modelo A…"
                                                            required
                                                        />
                                                        <Input
                                                            name={`variants[${index}][stock]`}
                                                            type="number"
                                                            min="0"
                                                            step="1"
                                                            value={row.stock}
                                                            onChange={(event) =>
                                                                updateRow(index, { stock: event.target.value })
                                                            }
                                                            placeholder="0"
                                                            required
                                                        />
                                                        <Button
                                                            variant="ghost"
                                                            size="sm"
                                                            onClick={() => removeRow(index)}
                                                            disabled={rows.length === 1}
                                                            aria-label="Quitar variante"
                                                        >
                                                            <Trash2 className="size-4" aria-hidden />
                                                        </Button>
                                                        {row.id > 0 && (
                                                            <input
                                                                type="hidden"
                                                                name={`variants[${index}][id]`}
                                                                value={row.id}
                                                            />
                                                        )}
                                                    </div>
                                                ))}
                                            </div>
                                            <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                                                <Button onClick={() => setRows((current) => [...current, emptyRow()])}>
                                                    <Plus className="size-4" aria-hidden />
                                                    Agregar variante
                                                </Button>
                                                <span className="text-xs text-ink-soft">
                                                    Cada variante tiene su propio stock.
                                                </span>
                                            </div>
                                        </>
                                    )}

                                    {(errors.variants ||
                                        Object.keys(errors).some((key) => key.startsWith('variants.'))) && (
                                        <ul className="mt-3 space-y-1 text-xs font-semibold text-thread-dark">
                                            {Object.entries(errors)
                                                .filter(([key]) => key.startsWith('variants'))
                                                .map(([key, message]) => (
                                                    <li key={key}>{message}</li>
                                                ))}
                                        </ul>
                                    )}
                                </Card>
                            ) : (
                                <Card title="Tallas y stock">
                                    <datalist id="tallas">
                                        {known.map((size) => (
                                            <option key={size} value={size} />
                                        ))}
                                    </datalist>
                                    <div className="mb-3 hidden grid-cols-[1fr_1fr_auto] gap-3 text-xs font-semibold tracking-wider text-ink-soft uppercase sm:grid">
                                        <span>Talla</span>
                                        <span>Unidades</span>
                                        <span />
                                    </div>
                                    <div className="space-y-2">
                                        {rows.map((row, index) => (
                                            <div
                                                key={row.id || `new-${index}`}
                                                className="grid grid-cols-[1fr_1fr_auto] items-center gap-3"
                                            >
                                                <Input
                                                    name={`variants[${index}][size]`}
                                                    list="tallas"
                                                    value={row.size}
                                                    onChange={(event) => updateRow(index, { size: event.target.value })}
                                                    placeholder="4"
                                                    required
                                                />
                                                <div className="flex items-center gap-2">
                                                    <Input
                                                        name={`variants[${index}][stock]`}
                                                        type="number"
                                                        min="0"
                                                        step="1"
                                                        value={row.stock}
                                                        onChange={(event) =>
                                                            updateRow(index, { stock: event.target.value })
                                                        }
                                                        placeholder="0"
                                                        required
                                                    />
                                                    <Button
                                                        size="sm"
                                                        onClick={() => byDozen(index, row.stock)}
                                                        title="Multiplicar por 12"
                                                        aria-label={`Multiplicar por 12 las unidades de la talla ${row.size || index + 1}`}
                                                    >
                                                        ×12
                                                    </Button>
                                                </div>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => removeRow(index)}
                                                    disabled={rows.length === 1}
                                                    aria-label="Quitar talla"
                                                >
                                                    <Trash2 className="size-4" aria-hidden />
                                                </Button>
                                                {row.id > 0 && (
                                                    <input
                                                        type="hidden"
                                                        name={`variants[${index}][id]`}
                                                        value={row.id}
                                                    />
                                                )}
                                            </div>
                                        ))}
                                    </div>
                                    <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                                        <Button onClick={() => setRows((current) => [...current, emptyRow()])}>
                                            <Plus className="size-4" aria-hidden />
                                            Agregar talla
                                        </Button>
                                        <span className="text-xs text-ink-soft">
                                            «×12» convierte lo escrito en docenas. Quitar una talla libera su stock.
                                        </span>
                                    </div>
                                    {(errors.variants ||
                                        Object.keys(errors).some((key) => key.startsWith('variants.'))) && (
                                        <ul className="mt-3 space-y-1 text-xs font-semibold text-thread-dark">
                                            {Object.entries(errors)
                                                .filter(([key]) => key.startsWith('variants'))
                                                .map(([key, message]) => (
                                                    <li key={key}>{message}</li>
                                                ))}
                                        </ul>
                                    )}
                                </Card>
                            )}
                        </div>

                        <div className="space-y-6">
                            <Card title="Fotos">
                                <div className="grid grid-cols-3 gap-2">
                                    {product?.images
                                        .filter((image) => !removed.includes(image.id))
                                        .map((image) => (
                                            <Thumb
                                                key={image.id}
                                                src={asset(image.path)}
                                                alt={product.name}
                                                className="aspect-[3/4] w-full"
                                            />
                                        ))}
                                    {previews.map((url, index) => (
                                        <div key={url} className="relative">
                                            <Thumb src={url} alt={chosen[index].name} className="aspect-[3/4] w-full" />
                                            {cut.includes(chosen[index].name) ? (
                                                <span className="absolute inset-x-0 bottom-0 flex items-center justify-center gap-1 bg-thread/90 py-1 text-[10px] font-semibold text-paper">
                                                    <Check className="size-3" aria-hidden />
                                                    Sin fondo
                                                </span>
                                            ) : (
                                                <button
                                                    type="button"
                                                    onClick={() => setCutting(index)}
                                                    className="absolute inset-x-0 bottom-0 flex items-center justify-center gap-1 bg-ink/80 py-1 text-[10px] font-semibold text-paper"
                                                >
                                                    <Scissors className="size-3" aria-hidden />
                                                    Quitar fondo
                                                </button>
                                            )}
                                        </div>
                                    ))}
                                </div>
                                <label className="mt-4 flex cursor-pointer items-center justify-center gap-2 border border-dashed border-ink/30 px-3 py-4 text-sm font-semibold text-ink-soft transition-colors hover:border-thread hover:text-thread-dark">
                                    <Camera className="size-4" aria-hidden />
                                    {chosen.length > 0
                                        ? `${chosen.length} ${chosen.length > 1 ? 'fotos listas' : 'foto lista'} para subir`
                                        : 'Elegir fotos'}
                                    <input
                                        ref={picker}
                                        type="file"
                                        name="images"
                                        accept="image/jpeg,image/png,image/webp"
                                        multiple
                                        className="sr-only"
                                        onChange={(event) => {
                                            setChosen(Array.from(event.target.files ?? []));
                                            setCut([]);
                                        }}
                                    />
                                </label>
                                <p className="mt-2 text-xs text-ink-soft">
                                    JPG, PNG o WebP de hasta 4 MB. La primera foto es la portada. Toca «Quitar fondo» en
                                    una foto para dejar{' '}
                                    {isToy ? 'el juguete solo' : isBazar ? 'el producto solo' : 'la prenda sola'}; verás
                                    el recorte antes de aceptarlo.
                                </p>
                                {errors.images && (
                                    <p className="mt-2 text-xs font-semibold text-thread-dark">{errors.images}</p>
                                )}

                                {product && product.images.length > 0 && (
                                    <fieldset className="mt-4 border-t border-ink/15 pt-3">
                                        <legend className="text-xs font-semibold tracking-wider text-ink-soft uppercase">
                                            Quitar fotos actuales
                                        </legend>
                                        <div className="mt-2 flex flex-wrap gap-2">
                                            {product.images.map((image) => (
                                                <label
                                                    key={image.id}
                                                    className="flex items-center gap-1.5 text-xs font-semibold"
                                                >
                                                    <input
                                                        type="checkbox"
                                                        checked={removed.includes(image.id)}
                                                        onChange={() => toggleRemoved(image.id)}
                                                        className="size-4 accent-thread"
                                                    />
                                                    Foto {image.position + 1}
                                                </label>
                                            ))}
                                        </div>
                                    </fieldset>
                                )}
                                {removed.map((id) => (
                                    <input key={id} type="hidden" name="removed_images[]" value={id} />
                                ))}
                            </Card>

                            <Card title="Publicación">
                                <div className="space-y-4">
                                    <label className="flex items-center gap-3 text-sm font-semibold">
                                        <input
                                            type="checkbox"
                                            name="active"
                                            defaultChecked={product?.active ?? true}
                                            className="size-5 accent-thread"
                                        />
                                        Visible en la vitrina
                                    </label>
                                    <div>
                                        <label className="flex items-center gap-3 text-sm font-semibold">
                                            <input
                                                type="checkbox"
                                                name="on_order"
                                                defaultChecked={product?.on_order ?? false}
                                                className="size-5 accent-thread"
                                            />
                                            Disponible por encargo
                                        </label>
                                        <p className="mt-1 pl-8 text-xs text-ink-soft">
                                            Cuando se agota el stock, la vitrina muestra «Por encargo» y permite pedirlo
                                            por WhatsApp.
                                        </p>
                                    </div>
                                </div>
                                <div className="mt-5 flex flex-col gap-2">
                                    <Button type="submit" variant="primary" disabled={processing}>
                                        {processing ? 'Guardando…' : editing ? 'Guardar cambios' : 'Crear producto'}
                                    </Button>
                                    <Button href="/products" disabled={processing}>
                                        Cancelar
                                    </Button>
                                </div>
                            </Card>
                        </div>
                    </div>
                )}
            </Form>

            {cutting !== null && chosen[cutting] && (
                <Cutout
                    file={chosen[cutting]}
                    onAccept={(file) => replace(cutting, file)}
                    onClose={() => setCutting(null)}
                />
            )}
        </AppLayout>
    );
}

/** La marca con tienda propia que vende el producto. La tienda general lo vende igual, del mismo stock. */
export function ShopField({
    shops,
    value,
    error,
    onChange,
}: {
    shops: Shop[];
    value?: number | null;
    error?: string;
    onChange?: (value: string) => void;
}) {
    return (
        <Field label="Marca" error={error} hint="Con marca, también se vende en la tienda propia de la marca.">
            <Select
                name="shop_id"
                defaultValue={value ? String(value) : ''}
                onChange={(event) => onChange?.(event.target.value)}
            >
                <option value="">Solo la tienda general</option>
                {shops.map((shop) => (
                    <option key={shop.id} value={shop.id}>
                        {shop.name}
                        {shop.active ? '' : ' (apagada)'}
                    </option>
                ))}
            </Select>
        </Field>
    );
}
