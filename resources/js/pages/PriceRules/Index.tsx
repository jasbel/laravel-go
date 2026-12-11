import { Form, usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Button,
    Card,
    Cell,
    EmptyState,
    Field,
    Input,
    PageHeader,
    Row,
    Select,
    Table,
    useConfirm,
} from '@/components/ui';
import { allSizes } from '@/lib/prices';
import type { Category, PriceRule, SizeGroup } from '@/types';

type Props = { rules: PriceRule[]; categories: Category[]; sizeGroups: SizeGroup[] };

export default function Index({ rules, categories, sizeGroups }: Props) {
    const { props } = usePage();
    const confirmDestroy = useConfirm('¿Eliminar este precio sugerido?');
    const sizes = allSizes(sizeGroups);
    const problem = Object.values(props.errors)[0];

    return (
        <AppLayout title="Precios sugeridos">
            <PageHeader
                title="Precios sugeridos"
                description="Lo que la pantalla de captura propone al cargar un producto. Nunca obliga: el precio se escribe a mano."
            />

            {problem && (
                <p role="alert" className="seam mb-4 bg-linen px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem}
                </p>
            )}

            <Card title="Nuevo precio sugerido" className="mb-6">
                <Form action="/pricerules" method="post">
                    {({ processing }) => (
                        <>
                            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                                <Field label="Categoría" hint="Déjala en «Todas» para que valga en cualquiera.">
                                    <Select name="category_id" defaultValue="">
                                        <option value="">Todas</option>
                                        {categories.map((category) => (
                                            <option key={category.id} value={category.id}>
                                                {category.name}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field label="Palabra del nombre" hint="Opcional, por ejemplo «Nasdix».">
                                    <Input name="keyword" placeholder="Nasdix" />
                                </Field>
                                <div className="grid grid-cols-2 gap-3">
                                    <Field label="Desde la talla">
                                        <Select name="from_size" defaultValue="">
                                            <option value="">La más chica</option>
                                            {sizes.map((size) => (
                                                <option key={size} value={size}>
                                                    {size}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    <Field label="Hasta la talla">
                                        <Select name="to_size" defaultValue="">
                                            <option value="">La más grande</option>
                                            {sizes.map((size) => (
                                                <option key={size} value={size}>
                                                    {size}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                </div>
                                <Field label="Precio por unidad (Bs)">
                                    <Input name="unit_price" inputMode="decimal" required placeholder="70.00" />
                                </Field>
                                <Field label="Precio por docena (Bs)" hint="Déjalo en 0 si no se vende por docena.">
                                    <Input
                                        name="dozen_price"
                                        inputMode="decimal"
                                        defaultValue="0"
                                        placeholder="500.00"
                                    />
                                </Field>
                            </div>
                            <Button type="submit" variant="primary" disabled={processing} className="mt-4">
                                <Plus className="size-4" aria-hidden />
                                Guardar precio
                            </Button>
                        </>
                    )}
                </Form>
            </Card>

            {rules.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState
                        title="Sin precios sugeridos"
                        hint="Crea el primero arriba: por ejemplo, camisas de la 2 a la 8 a 70 Bs la unidad y 500 Bs la docena."
                    />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <Table head={['Cuándo se aplica', 'Unidad y docena (Bs)', '']}>
                        {rules.map((rule) => (
                            <Row key={rule.id}>
                                <Cell>
                                    <span className="font-semibold">
                                        {rule.category?.name ?? 'Todas las categorías'}
                                    </span>
                                    <span className="block text-xs text-ink-soft">
                                        {rule.keyword ? `Nombre con «${rule.keyword}»` : 'Cualquier nombre'} ·{' '}
                                        {rule.from_size ?? 'la más chica'} a {rule.to_size ?? 'la más grande'}
                                    </span>
                                </Cell>
                                <Cell>
                                    <Form action={`/pricerules/${rule.id}`} method="put">
                                        {({ processing }) => (
                                            <div className="flex items-center gap-2">
                                                <input
                                                    type="hidden"
                                                    name="category_id"
                                                    value={rule.category_id ?? ''}
                                                />
                                                <input type="hidden" name="keyword" value={rule.keyword ?? ''} />
                                                <input type="hidden" name="from_size" value={rule.from_size ?? ''} />
                                                <input type="hidden" name="to_size" value={rule.to_size ?? ''} />
                                                <Input
                                                    name="unit_price"
                                                    inputMode="decimal"
                                                    defaultValue={rule.unit_price}
                                                    aria-label="Precio por unidad"
                                                    placeholder="70.00"
                                                    className="max-w-28"
                                                />
                                                <Input
                                                    name="dozen_price"
                                                    inputMode="decimal"
                                                    defaultValue={rule.dozen_price}
                                                    aria-label="Precio por docena"
                                                    placeholder="500.00"
                                                    className="max-w-28"
                                                />
                                                <Button type="submit" size="sm" disabled={processing}>
                                                    Guardar
                                                </Button>
                                            </div>
                                        )}
                                    </Form>
                                </Cell>
                                <Cell className="text-right">
                                    <Form action={`/pricerules/${rule.id}`} method="delete" onBefore={confirmDestroy}>
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" variant="danger" disabled={processing}>
                                                Eliminar
                                            </Button>
                                        )}
                                    </Form>
                                </Cell>
                            </Row>
                        ))}
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}
