import { useEffect, useMemo, useRef, useState } from 'react';
import { Form, Link } from '@inertiajs/react';
import { Camera, Check, Plus, Scissors, Trash2 } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import Cutout from '@/components/Cutout';
import { Button, Card, Field, Input, PageHeader, Select, Textarea, Thumb } from '@/components/ui';
import { useAsset } from '@/lib/format';
import { allSizes } from '@/lib/prices';
import type { Category, Product, SizeGroup } from '@/types';

type Props = { product?: Product; categories: Category[]; sizeGroups: SizeGroup[] };

type SizeRow = { id: number; size: string; stock: string };

const emptyRow = (): SizeRow => ({ id: 0, size: '', stock: '' });

export default function ProductForm({ product, categories, sizeGroups }: Props) {
    const asset = useAsset();
    const editing = product !== undefined;
    const known = allSizes(sizeGroups);
    const [rows, setRows] = useState<SizeRow[]>(
        () =>
            product?.variants.map((variant) => ({
                id: variant.id,
                size: variant.size,
                stock: String(variant.stock),
            })) ?? [emptyRow()],
    );
    const [removed, setRemoved] = useState<number[]>([]);
    const [chosen, setChosen] = useState<File[]>([]);
    // Cuál de las fotos elegidas está abierta en el recortador, si alguna.
    const [cutting, setCutting] = useState<number | null>(null);
    // Las que ya pasaron por el recortador, para no ofrecerlo dos veces.
    const [cut, setCut] = useState<string[]>([]);
    const picker = useRef<HTMLInputElement>(null);

    const previews = useMemo(() => chosen.map((file) => URL.createObjectURL(file)), [chosen]);
    useEffect(() => () => previews.forEach((url) => URL.revokeObjectURL(url)), [previews]);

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

    return (
        <AppLayout title={editing ? 'Editar producto' : 'Nuevo producto'}>
            <PageHeader
                title={editing ? product.name : 'Nuevo producto'}
                description={
                    editing
                        ? 'Los cambios aparecen en la vitrina en cuanto guardas.'
                        : 'Sube las fotos, define las tallas y publica.'
                }
                actions={<Button href="/products">Volver a productos</Button>}
            />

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
                        <div className="space-y-6">
                            <Card title="Datos del producto">
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="Nombre" error={errors.name} className="sm:col-span-2">
                                        <Input
                                            name="name"
                                            defaultValue={product?.name}
                                            required
                                            placeholder="Camisa Oxford azul"
                                        />
                                    </Field>
                                    <Field label="Categoría" error={errors.category_id}>
                                        <Select name="category_id" defaultValue={product?.category_id} required>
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
                                        label="Precio por unidad (Bs)"
                                        error={errors.price}
                                        hint="Hasta dos decimales, por ejemplo 149.90"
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
                                    <Field
                                        label="Slug"
                                        error={errors.slug}
                                        hint="Se genera desde el nombre si lo dejas vacío."
                                        className="sm:col-span-2"
                                    >
                                        <Input
                                            name="slug"
                                            defaultValue={product?.slug}
                                            placeholder="camisa-oxford-azul"
                                        />
                                    </Field>
                                    <Field label="Descripción" error={errors.description} className="sm:col-span-2">
                                        <Textarea
                                            name="description"
                                            rows={5}
                                            defaultValue={product?.description ?? ''}
                                            placeholder="Tela, corte, cómo queda…"
                                        />
                                    </Field>
                                </div>
                            </Card>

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
                                                <input type="hidden" name={`variants[${index}][id]`} value={row.id} />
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
                                    una foto para dejar la prenda sola; verás el recorte antes de aceptarlo.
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
