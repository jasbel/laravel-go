import { useEffect, useMemo, useRef, useState } from 'react';
import { Form, Link } from '@inertiajs/react';
import { Camera, Check, Scissors } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import Cutout from '@/components/Cutout';
import { Button, Card, Field, Input, PageHeader, Select, Textarea, Thumb } from '@/components/ui';
import { money, useAsset } from '@/lib/format';
import type { Category, Product } from '@/types';

type Props = {
    product?: Product;
    categories: Category[];
    brands: string[];
    genders: string[];
    fragranceTypes: string[];
};

const genderLabels: Record<string, string> = {
    mujer: 'Mujer',
    hombre: 'Hombre',
    unisex: 'Unisex',
};

export default function PerfumeForm({ product, categories, brands, genders, fragranceTypes }: Props) {
    const asset = useAsset();
    const editing = product !== undefined;

    const [brand, setBrand] = useState(product?.brand ?? 'Yanbal');
    const [price, setPrice] = useState(product?.price ?? '');
    const [costPrice, setCostPrice] = useState(product?.cost_price ?? '');
    const [minPrice, setMinPrice] = useState(product?.min_price ?? '');
    const [removed, setRemoved] = useState<number[]>([]);
    const [chosen, setChosen] = useState<File[]>([]);
    const [cutting, setCutting] = useState<number | null>(null);
    const [cut, setCut] = useState<string[]>([]);
    const picker = useRef<HTMLInputElement>(null);

    const previews = useMemo(() => chosen.map((file) => URL.createObjectURL(file)), [chosen]);
    useEffect(() => () => previews.forEach((url) => URL.revokeObjectURL(url)), [previews]);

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

    const toggleRemoved = (id: number) =>
        setRemoved((current) => (current.includes(id) ? current.filter((value) => value !== id) : [...current, id]));

    const numPrice = Number(price) || 0;
    const numCost = Number(costPrice) || 0;
    const numMin = Number(minPrice) || 0;
    const regularProfit = numPrice > 0 && numCost > 0 ? numPrice - numCost : null;
    const minProfit = numMin > 0 && numCost > 0 ? numMin - numCost : null;
    const currentStock = product?.variants?.[0]?.stock ?? 1;

    return (
        <AppLayout title={editing ? 'Editar perfume' : 'Nuevo perfume'}>
            <PageHeader
                title={editing ? product.name : 'Nuevo perfume'}
                description="El costo y el precio mínimo son privados: nunca se muestran al cliente en la vitrina."
                actions={<Button href="/perfumes/products">Volver a perfumes</Button>}
            />

            {categories.length === 0 && (
                <div className="seam mb-6 bg-ochre/10 px-4 py-3 text-sm">
                    Primero crea una categoría en{' '}
                    <Link
                        href="/perfumes/categories"
                        className="font-semibold text-thread-dark underline underline-offset-4"
                    >
                        Categorías de perfumería
                    </Link>{' '}
                    (por ejemplo «Perfumes Mujer» o «Perfumes Hombre»).
                </div>
            )}

            <Form
                action={editing ? `/perfumes/products/${product.id}` : '/perfumes/products'}
                method={editing ? 'put' : 'post'}
            >
                {({ errors, processing }) => (
                    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
                        <div className="space-y-6">
                            <Card title="Datos del perfume">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="Nombre" error={errors.name} className="sm:col-span-2">
                                        <Input
                                            name="name"
                                            defaultValue={product?.name}
                                            required
                                            placeholder="Ccori Rosé, Ohm, Temptation…"
                                        />
                                    </Field>

                                    <Field label="Marca" error={errors.brand} className="sm:col-span-2">
                                        <div className="mb-2 flex flex-wrap gap-1.5">
                                            {brands.map((item) => (
                                                <button
                                                    key={item}
                                                    type="button"
                                                    onClick={() => setBrand(item)}
                                                    className={`border px-2.5 py-1 text-xs font-semibold transition-colors ${
                                                        brand === item
                                                            ? 'border-denim bg-denim text-paper'
                                                            : 'border-ink/20 bg-paper text-ink hover:border-ink'
                                                    }`}
                                                >
                                                    {item}
                                                </button>
                                            ))}
                                        </div>
                                        <Input
                                            name="brand"
                                            value={brand}
                                            onChange={(event) => setBrand(event.target.value)}
                                            required
                                            placeholder="Yanbal"
                                        />
                                    </Field>

                                    <Field label="Categoría" error={errors.category_id}>
                                        <Select
                                            name="category_id"
                                            defaultValue={product?.category_id ?? categories[0]?.id ?? ''}
                                            required
                                        >
                                            <option value="" disabled>
                                                Elige una categoría
                                            </option>
                                            {categories.map((category) => (
                                                <option key={category.id} value={category.id}>
                                                    {category.name}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    <Field
                                        label="Presentación / volumen"
                                        error={errors.volume}
                                        hint="Ej: 50 ml, 100 ml, Set 2 piezas"
                                    >
                                        <Input
                                            name="volume"
                                            defaultValue={product?.volume ?? product?.variants?.[0]?.size ?? '50 ml'}
                                            required
                                            placeholder="50 ml"
                                        />
                                    </Field>

                                    <Field label="Género" error={errors.gender}>
                                        <Select name="gender" defaultValue={product?.gender ?? 'mujer'}>
                                            <option value="">Sin especificar</option>
                                            {genders.map((g) => (
                                                <option key={g} value={g}>
                                                    {genderLabels[g] ?? g}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    <Field label="Tipo" error={errors.fragrance_type}>
                                        <Select
                                            name="fragrance_type"
                                            defaultValue={product?.fragrance_type ?? 'Eau de Parfum'}
                                        >
                                            <option value="">Sin especificar</option>
                                            {fragranceTypes.map((ft) => (
                                                <option key={ft} value={ft}>
                                                    {ft}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>

                                    <Field
                                        label="Descripción / notas olfativas"
                                        error={errors.description}
                                        className="sm:col-span-2"
                                    >
                                        <Textarea
                                            name="description"
                                            rows={4}
                                            defaultValue={product?.description ?? ''}
                                            placeholder="Aroma dulce floral, notas de vainilla, ideal para regalo…"
                                        />
                                    </Field>

                                    <Field
                                        label="Slug (opcional)"
                                        error={errors.slug}
                                        hint="Se genera automáticamente desde el nombre si lo dejas vacío."
                                        className="sm:col-span-2"
                                    >
                                        <Input
                                            name="slug"
                                            defaultValue={product?.slug}
                                            placeholder="ccori-rose-yanbal"
                                        />
                                    </Field>
                                </div>
                            </Card>

                            <Card title="Precios, margen y rebajas automáticas">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field
                                        label="Precio ofrecido al público (Bs)"
                                        error={errors.price}
                                        hint="El precio principal al que lo ofreces en la tienda."
                                    >
                                        <Input
                                            name="price"
                                            type="text"
                                            inputMode="decimal"
                                            value={price}
                                            onChange={(e) => setPrice(e.target.value)}
                                            required
                                            placeholder="255.00"
                                        />
                                    </Field>

                                    <Field
                                        label="Precio catálogo / tachado (Bs, opcional)"
                                        error={errors.catalog_price}
                                        hint="Si es mayor al precio ofrecido, se muestra tachado."
                                    >
                                        <Input
                                            name="catalog_price"
                                            type="text"
                                            inputMode="decimal"
                                            defaultValue={product?.catalog_price ?? ''}
                                            placeholder="320.00"
                                        />
                                    </Field>

                                    <Field
                                        label="Tu costo / consultora (Bs, privado)"
                                        error={errors.cost_price}
                                        hint="Solo lo ves tú para calcular tu ganancia en cada venta o rebaja."
                                    >
                                        <Input
                                            name="cost_price"
                                            type="text"
                                            inputMode="decimal"
                                            value={costPrice}
                                            onChange={(e) => setCostPrice(e.target.value)}
                                            placeholder="165.00"
                                        />
                                    </Field>

                                    <Field
                                        label="Precio mínimo / piso (Bs, privado)"
                                        error={errors.min_price}
                                        hint="Hasta qué precio se puede auto-aprobar una propuesta desde la web."
                                    >
                                        <Input
                                            name="min_price"
                                            type="text"
                                            inputMode="decimal"
                                            value={minPrice}
                                            onChange={(e) => setMinPrice(e.target.value)}
                                            placeholder="220.00"
                                        />
                                    </Field>
                                </div>

                                {(regularProfit !== null || minProfit !== null) && (
                                    <div className="mt-4 flex flex-wrap gap-4 border border-ink/15 bg-linen/60 px-4 py-3 text-sm">
                                        {regularProfit !== null && (
                                            <span>
                                                Ganancia a precio normal:{' '}
                                                <strong
                                                    className={regularProfit >= 0 ? 'text-moss' : 'text-thread-dark'}
                                                >
                                                    {money(regularProfit)}
                                                </strong>
                                            </span>
                                        )}
                                        {minProfit !== null && (
                                            <span>
                                                Ganancia en precio mínimo:{' '}
                                                <strong className={minProfit >= 0 ? 'text-moss' : 'text-thread-dark'}>
                                                    {money(minProfit)}
                                                </strong>
                                            </span>
                                        )}
                                    </div>
                                )}

                                <div className="mt-4 border-t border-ink/15 pt-4">
                                    <label className="flex items-start gap-3 text-sm font-semibold">
                                        <input
                                            type="checkbox"
                                            name="auto_approve_offers"
                                            defaultChecked={product?.auto_approve_offers ?? false}
                                            className="mt-0.5 size-5 accent-thread"
                                        />
                                        <span>
                                            Auto-aprobar propuestas desde el precio mínimo
                                            <span className="mt-0.5 block text-xs font-normal text-ink-soft">
                                                Si un cliente ofrece al menos el precio mínimo, el sistema le aprueba la
                                                rebaja al instante. Si ofrece menos, te llega a «Acuerdos» para que tú
                                                decidas.
                                            </span>
                                        </span>
                                    </label>
                                </div>
                            </Card>
                        </div>

                        <div className="space-y-6">
                            <Card title="Stock y disponibilidad">
                                <div className="space-y-4">
                                    <Field label="Unidades disponibles ahora" error={errors.stock}>
                                        <Input
                                            name="stock"
                                            type="number"
                                            min="0"
                                            step="1"
                                            defaultValue={String(currentStock)}
                                            required
                                        />
                                    </Field>
                                    <label className="flex items-center gap-3 text-sm font-semibold">
                                        <input
                                            type="checkbox"
                                            name="active"
                                            defaultChecked={product?.active ?? true}
                                            className="size-5 accent-thread"
                                        />
                                        Visible en la sección Perfumes
                                    </label>
                                    <div>
                                        <label className="flex items-center gap-3 text-sm font-semibold">
                                            <input
                                                type="checkbox"
                                                name="on_order"
                                                defaultChecked={product?.on_order ?? true}
                                                className="size-5 accent-thread"
                                            />
                                            Disponible bajo pedido / campaña
                                        </label>
                                        <p className="mt-1 pl-8 text-xs text-ink-soft">
                                            Si el stock llega a 0, el cliente puede pedirlo por WhatsApp para la próxima
                                            campaña.
                                        </p>
                                    </div>
                                </div>
                            </Card>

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

                                <div className="mt-5 flex flex-col gap-2">
                                    <Button
                                        type="submit"
                                        variant="primary"
                                        disabled={processing || categories.length === 0}
                                    >
                                        {processing ? 'Guardando…' : editing ? 'Guardar cambios' : 'Guardar perfume'}
                                    </Button>
                                    <Button href="/perfumes/products" disabled={processing}>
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
