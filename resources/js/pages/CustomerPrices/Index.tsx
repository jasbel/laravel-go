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
import { money } from '@/lib/format';
import type { CustomerPrice, Product, User } from '@/types';

type Props = { prices: CustomerPrice[]; customers: User[]; products: Product[] };

export default function Index({ prices, customers, products }: Props) {
    const { props } = usePage();
    const confirmDestroy = useConfirm('¿Quitar este precio? El cliente vuelve al precio del producto.');
    const problem = Object.values(props.errors)[0];

    return (
        <AppLayout title="Precios por cliente">
            <PageHeader
                title="Precios por cliente"
                description="Lo que cada cliente mayorista paga por una docena. Quien no tenga uno acordado paga el precio del producto."
            />

            {problem && (
                <p role="alert" className="seam mb-4 bg-linen px-4 py-3 text-sm font-semibold text-thread-dark">
                    {problem}
                </p>
            )}

            {products.length === 0 ? (
                <div className="mb-6 border border-dashed border-ink/30">
                    <EmptyState
                        title="Ningún producto se vende por docena"
                        hint="Ponle un precio por docena a un producto y aquí podrás acordar el de cada cliente."
                    />
                </div>
            ) : (
                <Card title="Acordar un precio" className="mb-6">
                    <Form action="/customerprices" method="post">
                        {({ processing }) => (
                            <>
                                <div className="grid gap-4 sm:grid-cols-3">
                                    <Field label="Cliente">
                                        <Select name="user_id" required defaultValue="">
                                            <option value="" disabled>
                                                Elige un cliente
                                            </option>
                                            {customers.map((customer) => (
                                                <option key={customer.id} value={customer.id}>
                                                    {customer.name} · {customer.email}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    <Field label="Producto">
                                        <Select name="product_id" required defaultValue="">
                                            <option value="" disabled>
                                                Elige un producto
                                            </option>
                                            {products.map((product) => (
                                                <option key={product.id} value={product.id}>
                                                    {product.name} · docena {money(product.dozen_price)}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    <Field
                                        label="Precio por docena (Bs)"
                                        hint="Sube si el cliente tarda en pagar, baja si paga al contado."
                                    >
                                        <Input name="dozen_price" inputMode="decimal" required placeholder="500.00" />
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
            )}

            {prices.length === 0 ? (
                <div className="border border-dashed border-ink/30">
                    <EmptyState title="Sin precios acordados" hint="Todos los clientes pagan el precio del producto." />
                </div>
            ) : (
                <div className="border border-ink/15 bg-paper">
                    <Table head={['Cliente', 'Producto', 'Su docena (Bs)', '']}>
                        {prices.map((price) => (
                            <Row key={price.id}>
                                <Cell>
                                    <span className="font-semibold">
                                        {price.user?.name ?? `Cliente ${price.user_id}`}
                                    </span>
                                    <span className="block text-xs text-ink-soft">{price.user?.email}</span>
                                </Cell>
                                <Cell>
                                    <span>{price.product?.name ?? `Producto ${price.product_id}`}</span>
                                    {price.product && (
                                        <span className="block text-xs text-ink-soft">
                                            Docena del producto: {money(price.product.dozen_price)}
                                        </span>
                                    )}
                                </Cell>
                                <Cell>
                                    <Form action={`/customerprices/${price.id}`} method="put">
                                        {({ processing }) => (
                                            <div className="flex items-center gap-2">
                                                <Input
                                                    name="dozen_price"
                                                    inputMode="decimal"
                                                    defaultValue={price.dozen_price}
                                                    aria-label={`Precio por docena de ${price.user?.name ?? 'el cliente'}`}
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
                                    <Form
                                        action={`/customerprices/${price.id}`}
                                        method="delete"
                                        onBefore={confirmDestroy}
                                    >
                                        {({ processing }) => (
                                            <Button type="submit" size="sm" variant="danger" disabled={processing}>
                                                Quitar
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
