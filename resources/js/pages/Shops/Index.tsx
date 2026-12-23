import { useState } from 'react';
import { Form } from '@inertiajs/react';
import { ExternalLink, Package, Plus, Save, Trash2 } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, EmptyState, Field, Input, PageHeader, useConfirm } from '@/components/ui';
import type { Shop } from '@/types';

type Props = { shops: Shop[] };

export default function Index({ shops }: Props) {
    const [editing, setEditing] = useState<number | null>(null);

    return (
        <AppLayout title="Marcas">
            <PageHeader
                title="Marcas"
                description="Cada marca tiene su tienda propia en su dominio, donde solo se ven sus productos. La tienda general los vende todos, del mismo stock."
            />

            <div className="grid items-start gap-6 lg:grid-cols-[1.4fr_1fr]">
                <Card title={`Marcas · ${shops.length}`}>
                    {shops.length === 0 ? (
                        <EmptyState
                            title="Todavía no hay marcas"
                            hint="Crea la primera y después elige su marca en cada producto."
                        />
                    ) : (
                        <ul className="divide-y divide-ink/10">
                            {shops.map((shop) => (
                                <li key={shop.id} className="py-4">
                                    {editing === shop.id ? (
                                        <ShopForm shop={shop} onDone={() => setEditing(null)} />
                                    ) : (
                                        <ShopRow shop={shop} onEdit={() => setEditing(shop.id)} />
                                    )}
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>

                <Card title="Agregar una marca">
                    <ShopForm />
                </Card>
            </div>
        </AppLayout>
    );
}

function ShopRow({ shop, onEdit }: { shop: Shop; onEdit: () => void }) {
    const confirmDelete = useConfirm(`¿Eliminar la marca «${shop.name}»?`);

    return (
        <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex min-w-0 items-center gap-3">
                <span
                    className="flex size-12 shrink-0 items-center justify-center overflow-hidden border border-ink/15 font-display text-lg font-bold text-paper"
                    style={{ backgroundColor: shop.dark_color ?? '#1d2a3a' }}
                >
                    {shop.logo_url ? (
                        <img src={shop.logo_url} alt="" className="size-full bg-paper object-contain" />
                    ) : (
                        shop.name.slice(0, 1)
                    )}
                </span>
                <div className="min-w-0">
                    <p className="font-semibold">{shop.name}</p>
                    <a
                        href={`https://${shop.domain}`}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1 text-sm text-denim underline"
                    >
                        {shop.domain}
                        <ExternalLink className="size-3.5" aria-hidden />
                    </a>
                    <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                        <Badge tone={shop.active ? 'moss' : 'ink'}>{shop.active ? 'Tienda abierta' : 'Apagada'}</Badge>
                        <span className="text-xs text-ink-soft">
                            {shop.products_count ?? 0} {shop.products_count === 1 ? 'producto' : 'productos'}
                        </span>
                        {shop.accent_color && (
                            <span
                                className="size-4 border border-ink/20"
                                style={{ backgroundColor: shop.accent_color }}
                                aria-hidden
                            />
                        )}
                    </div>
                </div>
            </div>
            <div className="flex shrink-0 items-center gap-2">
                <Button size="sm" href={`/products?shop=${shop.id}`}>
                    <Package className="size-4" aria-hidden />
                    Productos
                </Button>
                <Button size="sm" onClick={onEdit}>
                    Editar
                </Button>
                <Form
                    action={`/shops/${shop.id}`}
                    method="delete"
                    onBefore={confirmDelete}
                    options={{ preserveScroll: true }}
                >
                    {({ processing, errors }) => (
                        <>
                            <Button type="submit" size="sm" variant="ghost" disabled={processing} aria-label="Eliminar">
                                <Trash2 className="size-4" aria-hidden />
                            </Button>
                            {errors.name && (
                                <p className="mt-1 max-w-56 text-xs font-semibold text-thread-dark">{errors.name}</p>
                            )}
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}

function ShopForm({ shop, onDone }: { shop?: Shop; onDone?: () => void }) {
    const [accent, setAccent] = useState(shop?.accent_color ?? '#b5402e');
    const [dark, setDark] = useState(shop?.dark_color ?? '#1d2a3a');

    return (
        <Form
            action={shop ? `/shops/${shop.id}` : '/shops'}
            method={shop ? 'patch' : 'post'}
            resetOnSuccess={!shop}
            options={{ preserveScroll: true }}
            onSuccess={onDone}
        >
            {({ errors, processing }) => (
                <div className="space-y-4">
                    <div className="grid gap-4 sm:grid-cols-2">
                        <Field label="Nombre" error={errors.name}>
                            <Input name="name" required maxLength={60} defaultValue={shop?.name} placeholder="Nasdix" />
                        </Field>
                        <Field label="Dominio" error={errors.domain} hint="Sin https://">
                            <Input
                                name="domain"
                                required
                                maxLength={120}
                                defaultValue={shop?.domain}
                                placeholder="nasdix.asbel.dev"
                                autoCapitalize="none"
                            />
                        </Field>
                    </div>

                    <Field label="Frase (opcional)" error={errors.tagline}>
                        <Input
                            name="tagline"
                            maxLength={160}
                            defaultValue={shop?.tagline ?? ''}
                            placeholder="Uniformes de cocina y trabajo"
                        />
                    </Field>

                    <div className="grid gap-4 sm:grid-cols-3">
                        <Field label="Color de acento" error={errors.accent_color}>
                            <Input
                                type="color"
                                name="accent_color"
                                value={accent}
                                onChange={(event) => setAccent(event.target.value)}
                                className="h-11 p-1"
                            />
                        </Field>
                        <Field label="Color oscuro" error={errors.dark_color}>
                            <Input
                                type="color"
                                name="dark_color"
                                value={dark}
                                onChange={(event) => setDark(event.target.value)}
                                className="h-11 p-1"
                            />
                        </Field>
                        <Field label="Logo (opcional)" error={errors.logo}>
                            <input type="file" name="logo" accept="image/*" className="w-full text-sm" />
                        </Field>
                    </div>

                    <div
                        className="flex items-center justify-between gap-3 px-4 py-3 text-sm font-semibold text-white"
                        style={{ backgroundColor: dark }}
                    >
                        <span>Así se verá la cabecera</span>
                        <span className="px-3 py-1" style={{ backgroundColor: accent }}>
                            Comprar
                        </span>
                    </div>

                    <label className="flex items-center gap-3 text-sm font-semibold">
                        <input
                            type="checkbox"
                            name="active"
                            value="1"
                            defaultChecked={shop?.active ?? true}
                            className="size-5 accent-thread"
                        />
                        Tienda abierta en su dominio
                    </label>

                    <div className="flex flex-wrap gap-2">
                        <Button type="submit" variant="primary" disabled={processing}>
                            {shop ? <Save className="size-4" aria-hidden /> : <Plus className="size-4" aria-hidden />}
                            {processing ? 'Guardando…' : shop ? 'Guardar' : 'Crear marca'}
                        </Button>
                        {onDone && (
                            <Button variant="ghost" onClick={onDone}>
                                Cancelar
                            </Button>
                        )}
                    </div>
                </div>
            )}
        </Form>
    );
}
