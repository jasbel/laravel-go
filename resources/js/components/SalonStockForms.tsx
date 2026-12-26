import { Form } from '@inertiajs/react';
import { PackagePlus, Save } from 'lucide-react';
import { useState } from 'react';
import { Button, Field, Input } from '@/components/ui';
import { money } from '@/lib/format';
import { methodLabels, productLabel } from '@/lib/salon';
import type { SalonMethod, SalonProduct } from '@/types';

/**
 * Los datos de un tinte: marca, tono, cuánto trae el tubo y a cuánto se compra y
 * se vende. Sirve para darlo de alta y para editarlo; el stock solo se escribe al
 * darlo de alta, después cambia con entradas y conteos.
 */
export function ProductForm({ product, onDone }: { product?: SalonProduct; onDone?: () => void }) {
    const editing = Boolean(product);
    const [sellable, setSellable] = useState(product?.sellable ?? true);

    return (
        <Form
            action={editing ? `/salon/products/${product!.id}` : '/salon/products'}
            method={editing ? 'patch' : 'post'}
            onSuccess={onDone}
            resetOnSuccess={!editing}
        >
            {({ errors, processing }) => (
                <div className="space-y-4">
                    <input type="hidden" name="category" value={product?.category ?? 'tintes'} />
                    <input type="hidden" name="unit" value={product?.unit ?? 'g'} />
                    <input type="hidden" name="active" value={product?.active === false ? '0' : '1'} />

                    <div className="grid gap-4 sm:grid-cols-3">
                        <Field label="Marca" error={errors.brand}>
                            <Input
                                name="brand"
                                required
                                maxLength={60}
                                defaultValue={product?.brand}
                                placeholder="Igora"
                            />
                        </Field>
                        <Field label="Línea (opcional)" error={errors.line}>
                            <Input name="line" maxLength={60} defaultValue={product?.line ?? ''} placeholder="Royal" />
                        </Field>
                        <Field label="Tono" error={errors.shade}>
                            <Input name="shade" maxLength={20} defaultValue={product?.shade ?? ''} placeholder="7.1" />
                        </Field>
                    </div>
                    <Field label="Nombre del color" error={errors.name}>
                        <Input
                            name="name"
                            required
                            maxLength={120}
                            defaultValue={product?.name}
                            placeholder="Rubio ceniza"
                        />
                    </Field>

                    <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
                        <Field label="Gramos por tubo" error={errors.package_size}>
                            <Input
                                name="package_size"
                                type="number"
                                inputMode="decimal"
                                min="1"
                                step="0.01"
                                required
                                defaultValue={product?.package_size ?? '60'}
                            />
                        </Field>
                        <Field label="Costo del tubo (Bs)" error={errors.package_cost}>
                            <Input
                                name="package_cost"
                                type="number"
                                inputMode="decimal"
                                min="0"
                                step="0.01"
                                defaultValue={product?.package_cost ?? ''}
                                placeholder="0.00"
                            />
                        </Field>
                        <Field label="Avisar con (g)" hint="Cuando quede esto o menos." error={errors.min_stock}>
                            <Input
                                name="min_stock"
                                type="number"
                                inputMode="decimal"
                                min="0"
                                step="1"
                                defaultValue={product?.min_stock ?? '60'}
                            />
                        </Field>
                        {!editing && (
                            <Field label="Tubos que hay hoy" error={errors.stock}>
                                <Input
                                    name="stock"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.5"
                                    placeholder="0"
                                />
                            </Field>
                        )}
                    </div>

                    <div className="grid items-end gap-4 sm:grid-cols-[auto_12rem]">
                        <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                            <input type="hidden" name="sellable" value={sellable ? '1' : '0'} />
                            <input
                                type="checkbox"
                                className="size-5"
                                checked={sellable}
                                onChange={(event) => setSellable(event.target.checked)}
                            />
                            También se vende a la clienta
                        </label>
                        {sellable && (
                            <Field label="Precio de venta del tubo (Bs)" error={errors.package_price}>
                                <Input
                                    name="package_price"
                                    type="number"
                                    inputMode="decimal"
                                    min="0"
                                    step="0.01"
                                    defaultValue={product?.package_price ?? ''}
                                    placeholder="0.00"
                                />
                            </Field>
                        )}
                    </div>

                    <Button type="submit" variant="primary" disabled={processing}>
                        <Save className="size-4" aria-hidden />
                        {processing ? 'Guardando…' : editing ? 'Guardar cambios' : 'Agregar tinte'}
                    </Button>
                </div>
            )}
        </Form>
    );
}

/**
 * La mercadería que llega: cuántos tubos y, si se pagaron con plata del salón,
 * cuánto y cómo. Lo pagado entra solo a los egresos como insumo.
 */
export function EntryForm({
    product,
    methods,
    onDone,
}: {
    product: SalonProduct;
    methods: SalonMethod[];
    onDone?: () => void;
}) {
    const [paid, setPaid] = useState(false);
    const [method, setMethod] = useState<SalonMethod>('cash');

    return (
        <Form
            action={`/salon/products/${product.id}/entries`}
            method="post"
            onSuccess={onDone}
            resetOnSuccess
            options={{ preserveScroll: true }}
        >
            {({ errors, processing }) => (
                <div className="space-y-3">
                    <p className="text-sm text-ink-soft">Llegaron tubos de {productLabel(product)}.</p>
                    <Field label="¿Cuántos tubos?" error={errors.packages}>
                        <Input
                            name="packages"
                            type="number"
                            inputMode="decimal"
                            min="0.5"
                            step="0.5"
                            required
                            placeholder="1"
                        />
                    </Field>

                    <label className="flex min-h-11 items-center gap-2 text-sm font-semibold">
                        <input
                            type="checkbox"
                            className="size-5"
                            checked={paid}
                            onChange={(event) => setPaid(event.target.checked)}
                        />
                        Se pagó con plata del salón
                    </label>
                    {paid && (
                        <div className="grid gap-3 sm:grid-cols-[10rem_1fr]">
                            <Field label="Total pagado (Bs)" error={errors.paid}>
                                <Input name="paid" type="number" inputMode="decimal" min="0" step="0.01" required />
                            </Field>
                            <div>
                                <p className="mb-2 text-sm font-semibold">¿Cómo se pagó?</p>
                                <input type="hidden" name="method" value={method} />
                                <div className="flex flex-wrap gap-2">
                                    {methods.map((option) => (
                                        <button
                                            key={option}
                                            type="button"
                                            aria-pressed={method === option}
                                            onClick={() => setMethod(option)}
                                            className={`min-h-11 border px-3 py-2 text-sm font-semibold ${
                                                method === option
                                                    ? 'border-denim bg-denim text-paper'
                                                    : 'border-ink/25 text-ink'
                                            }`}
                                        >
                                            {methodLabels[option]}
                                        </button>
                                    ))}
                                </div>
                                {errors.method && (
                                    <p className="mt-1 text-xs font-semibold text-thread-dark">{errors.method}</p>
                                )}
                            </div>
                        </div>
                    )}

                    <Field label="Nota (opcional)" error={errors.note}>
                        <Input name="note" maxLength={255} placeholder="Proveedor, factura…" />
                    </Field>

                    <Button type="submit" variant="primary" disabled={processing}>
                        <PackagePlus className="size-4" aria-hidden />
                        {processing ? 'Anotando…' : 'Anotar entrada'}
                    </Button>
                    {Number(product.package_price) > 0 && (
                        <p className="text-xs text-ink-soft">Se vende a {money(product.package_price)} el tubo.</p>
                    )}
                </div>
            )}
        </Form>
    );
}
