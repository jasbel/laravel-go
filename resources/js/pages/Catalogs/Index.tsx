import { useMemo, useState } from 'react';
import { usePage } from '@inertiajs/react';
import { Download, Loader2 } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    List,
    PageHeader,
    Select,
    Thumb,
    type Column,
} from '@/components/ui';
import { money, productCondition, useAsset } from '@/lib/format';
import { printableImage } from '@/lib/image';
import type { MainStoreSection, ProductCondition } from '@/types';

type Item = {
    id: number;
    section?: MainStoreSection;
    condition?: ProductCondition | null;
    name: string;
    description: string | null;
    category_id: number;
    category: string;
    price: string;
    dozen_price: string;
    sizes: string[];
    stock: number;
    on_order: boolean;
    image: string | null;
};

type Agreed = { user_id: number; product_id: number; dozen_price: string };

type Props = {
    products: Item[];
    categories: { id: number; name: string; section?: MainStoreSection }[];
    customers: { id: number; name: string }[];
    prices: Agreed[];
};

const normalizeSection = (value?: string): MainStoreSection =>
    value === 'toys' ? 'toys' : value === 'bazar' ? 'bazar' : 'apparel';

/** Cómo va la escritura del PDF, que en datos móviles tarda lo suyo. */
type Progress = { done: number; total: number };

export default function Index({ products, categories, customers, prices }: Props) {
    const asset = useAsset();
    const { props } = usePage();
    const scope = props.auth.user?.admin_scope ?? 'all';
    const lockedSection: MainStoreSection | null = scope === 'bazar' ? 'bazar' : scope === 'toys' ? 'toys' : null;
    const [section, setSection] = useState<MainStoreSection>(() => lockedSection ?? 'apparel');
    const [wholesale, setWholesale] = useState(false);
    const [customer, setCustomer] = useState(0);
    const [days, setDays] = useState(14);
    const [query, setQuery] = useState('');
    const [category, setCategory] = useState(0);
    const [progress, setProgress] = useState<Progress | null>(null);
    const [failed, setFailed] = useState(false);

    const availableSections = useMemo(() => {
        const present = new Set(products.map((p) => normalizeSection(p.section)));
        return (['apparel', 'toys', 'bazar'] as const).filter((s) => present.has(s));
    }, [products]);
    const inSection = useMemo(
        () => products.filter((product) => normalizeSection(product.section) === section),
        [products, section],
    );
    const sectionCategories = useMemo(
        () => categories.filter((c) => normalizeSection(c.section) === section),
        [categories, section],
    );

    // El mayoreo solo se imprime de los productos que tienen precio por docena.
    const sellable = useMemo(
        () =>
            wholesale && section === 'apparel'
                ? inSection.filter((product) => Number(product.dozen_price) > 0)
                : inSection,
        [inSection, wholesale, section],
    );

    // Lo que se puede ofrecer hoy entra marcado: lo que hay en stock y lo que
    // se cose por encargo.
    const [chosen, setChosen] = useState<number[]>(() =>
        products.filter((product) => product.stock > 0 || product.on_order).map((product) => product.id),
    );

    const picked = new Set(chosen);
    const search = query.trim().toLowerCase();
    const shown = sellable.filter(
        (product) =>
            (category === 0 || product.category_id === category) &&
            (search === '' || product.name.toLowerCase().includes(search)),
    );

    const agreed = useMemo(() => {
        const byProduct = new Map<number, string>();
        for (const price of prices) {
            if (price.user_id === customer) {
                byProduct.set(price.product_id, price.dozen_price);
            }
        }

        return byProduct;
    }, [prices, customer]);

    const priceOf = (product: Item) => (wholesale ? (agreed.get(product.id) ?? product.dozen_price) : product.price);

    function chooseSection(next: MainStoreSection) {
        setSection(next);
        setCategory(0);
        if (next !== 'apparel') {
            setWholesale(false);
        }
        const nextProducts = products.filter((p) => normalizeSection(p.section) === next);
        setChosen(nextProducts.filter((p) => p.stock > 0 || p.on_order).map((p) => p.id));
    }

    /** Al cambiar de modo se sueltan los productos que ese modo no imprime. */
    function chooseMode(next: boolean) {
        setWholesale(next);
        if (next) {
            const byDozen = new Set(inSection.filter((p) => Number(p.dozen_price) > 0).map((p) => p.id));
            setChosen((current) => current.filter((id) => byDozen.has(id)));
        }
    }

    function toggle(id: number) {
        setChosen((current) => (current.includes(id) ? current.filter((kept) => kept !== id) : [...current, id]));
    }

    const inCatalog = sellable.filter((product) => picked.has(product.id));

    async function generate() {
        setFailed(false);
        setProgress({ done: 0, total: inCatalog.length });

        try {
            // El motor del PDF pesa más que todo el backoffice: entra cuando se
            // pide un catálogo, no al abrir la pantalla.
            const { download } = await import('@/lib/catalog/document');

            const lines = [];
            for (const product of inCatalog) {
                const photo = product.image ? await printableImage(asset(product.image)) : null;
                lines.push({
                    name: product.name,
                    description: product.description,
                    category: product.category,
                    price: priceOf(product),
                    sizes: product.sizes,
                    stock: product.stock,
                    onOrder: product.on_order,
                    image: photo,
                });
                setProgress((current) => (current ? { ...current, done: current.done + 1 } : current));
            }

            const buyer = customers.find((person) => person.id === customer);
            await download(lines, { wholesale, customer: wholesale ? (buyer?.name ?? null) : null, days });
        } catch {
            setFailed(true);
        } finally {
            setProgress(null);
        }
    }

    const columns: Column<Item>[] = [
        {
            label: '',
            slot: 'media',
            className: 'w-24',
            cell: (product) => (
                <label className="flex cursor-pointer items-center gap-3">
                    <input
                        type="checkbox"
                        checked={picked.has(product.id)}
                        onChange={() => toggle(product.id)}
                        aria-label={`Incluir ${product.name}`}
                        className="size-5 shrink-0 accent-thread"
                    />
                    <Thumb src={asset(product.image)} alt={product.name} className="size-14 md:size-12" />
                </label>
            ),
        },
        {
            label: 'Producto',
            slot: 'title',
            cell: (product) => (
                <>
                    <span className="block truncate font-semibold">{product.name}</span>
                    <span className="block truncate text-xs font-normal text-ink-soft">
                        {product.sizes.length > 0
                            ? product.sizes.join(' · ')
                            : product.section === 'toys' || product.section === 'bazar'
                              ? [
                                    product.condition ? productCondition[product.condition].label : null,
                                    product.stock > 0 ? 'Unidad única' : 'Sin stock',
                                ]
                                    .filter(Boolean)
                                    .join(' · ')
                              : 'Sin tallas con stock'}
                    </span>
                </>
            ),
        },
        { label: 'Categoría', cell: (product) => product.category || '—' },
        {
            label: wholesale ? 'Por docena' : 'Precio',
            slot: 'amount',
            className: 'tabular-nums',
            cell: (product) => money(priceOf(product)),
        },
        {
            label: 'Stock',
            slot: 'badge',
            cell: (product) =>
                product.stock > 0 ? (
                    <Badge tone={product.stock < 6 ? 'ochre' : 'moss'}>{product.stock}</Badge>
                ) : product.on_order ? (
                    <Badge tone="denim">Bajo pedido</Badge>
                ) : (
                    <Badge tone="thread">Agotado</Badge>
                ),
        },
    ];

    return (
        <AppLayout title="Catálogo">
            <PageHeader
                title="Catálogo"
                description="Arma el catálogo del viaje y mándalo por WhatsApp. El PDF se escribe en este teléfono."
                actions={
                    <Button variant="primary" onClick={generate} disabled={progress !== null || inCatalog.length === 0}>
                        {progress ? (
                            <Loader2 className="size-4 animate-spin" aria-hidden />
                        ) : (
                            <Download className="size-4" aria-hidden />
                        )}
                        {progress ? `Armando ${progress.done} de ${progress.total}…` : 'Descargar catálogo'}
                    </Button>
                }
            />

            <Card className="mb-4">
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    {!lockedSection && availableSections.length > 1 && (
                        <Field label="Sección">
                            <Select
                                value={section}
                                onChange={(event) => chooseSection(normalizeSection(event.target.value))}
                            >
                                <option value="apparel">Ropa</option>
                                {availableSections.includes('toys') && <option value="toys">Juguetes</option>}
                                {availableSections.includes('bazar') && <option value="bazar">Bazar USA</option>}
                            </Select>
                        </Field>
                    )}

                    {section === 'apparel' && (
                        <Field label="Precios">
                            <Select
                                value={wholesale ? 'wholesale' : 'retail'}
                                onChange={(event) => chooseMode(event.target.value === 'wholesale')}
                            >
                                <option value="retail">Por unidad</option>
                                <option value="wholesale">Por docena</option>
                            </Select>
                        </Field>
                    )}

                    {section === 'apparel' && wholesale && (
                        <Field label="Cliente" hint="Usa el precio acordado con él, si tiene uno.">
                            <Select value={customer} onChange={(event) => setCustomer(Number(event.target.value))}>
                                <option value={0}>Precio general</option>
                                {customers.map((person) => (
                                    <option key={person.id} value={person.id}>
                                        {person.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                    )}

                    <Field label="Vigencia" hint="Días que valen los precios impresos.">
                        <Input
                            type="number"
                            min={1}
                            max={180}
                            value={days}
                            onChange={(event) => setDays(Math.max(1, Number(event.target.value) || 1))}
                        />
                    </Field>

                    <Field label="Buscar">
                        <Input
                            type="search"
                            value={query}
                            onChange={(event) => setQuery(event.target.value)}
                            placeholder="Nombre del producto…"
                        />
                    </Field>

                    <Field label="Categoría">
                        <Select value={category} onChange={(event) => setCategory(Number(event.target.value))}>
                            <option value={0}>Todas</option>
                            {sectionCategories.map((item) => (
                                <option key={item.id} value={item.id}>
                                    {item.name}
                                </option>
                            ))}
                        </Select>
                    </Field>
                </div>
            </Card>

            {failed && (
                <p
                    role="alert"
                    className="mb-4 border border-thread/50 bg-thread/10 px-4 py-3 text-sm font-semibold text-thread-dark"
                >
                    No se pudo armar el catálogo. Revisa la conexión y vuelve a intentarlo.
                </p>
            )}

            <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div className="flex gap-2">
                    <Button size="sm" onClick={() => setChosen(shown.map((product) => product.id))}>
                        Marcar los {shown.length}
                    </Button>
                    <Button size="sm" variant="ghost" onClick={() => setChosen([])}>
                        Quitar todo
                    </Button>
                </div>
                <span className="text-sm text-ink-soft">{inCatalog.length} en el catálogo</span>
            </div>

            {shown.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState
                        title={wholesale ? 'Ningún producto se vende por docena' : 'Sin productos'}
                        hint={
                            wholesale
                                ? 'Pon un precio por docena en el producto para ofrecerlo al por mayor.'
                                : 'Publica un producto para poder armar un catálogo.'
                        }
                    />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <List items={shown} columns={columns} itemKey={(product) => product.id} />
                </div>
            )}
        </AppLayout>
    );
}
