import { useState } from 'react';
import { Form } from '@inertiajs/react';
import { Banknote, Plus, QrCode } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';
import {
    Badge,
    Button,
    Card,
    EmptyState,
    Field,
    Input,
    PageHeader,
    Select,
    Textarea,
    Thumb,
    useConfirm,
} from '@/components/ui';
import type { PaymentMethod, PaymentMethodKind } from '@/types';

type Props = { methods: PaymentMethod[]; accountKinds: string[] };

export default function Index({ methods, accountKinds }: Props) {
    return (
        <AppLayout title="Formas de pago">
            <PageHeader
                title="Formas de pago"
                description="El QR simple y las cuentas a las que el cliente transfiere. Lo que está activo se ve en la vitrina, y cada pago entra con su comprobante para que lo verifiques a mano."
            />

            <MethodForm accountKinds={accountKinds} />

            {methods.length === 0 ? (
                <div className="mt-6 border border-dashed border-ink/30">
                    <EmptyState
                        title="Sin formas de pago"
                        hint="Sube tu QR o carga una cuenta bancaria: hasta entonces, el cliente solo puede pagar con el QR del banco."
                    />
                </div>
            ) : (
                <div className="mt-6 grid gap-5 lg:grid-cols-2">
                    {methods.map((method) => (
                        <MethodForm key={method.id} method={method} accountKinds={accountKinds} />
                    ))}
                </div>
            )}
        </AppLayout>
    );
}

/** El mismo formulario crea una forma de pago y edita la que ya existe. */
function MethodForm({ method, accountKinds }: { method?: PaymentMethod; accountKinds: string[] }) {
    const editing = method !== undefined;
    const [kind, setKind] = useState<PaymentMethodKind>(method?.kind ?? 'qr');
    const confirmDestroy = useConfirm('¿Eliminar esta forma de pago? Los clientes dejarán de verla.');

    return (
        <Card
            title={editing ? method.bank : 'Nueva forma de pago'}
            actions={
                editing ? (
                    <Badge tone={method.active ? 'moss' : 'ink'}>{method.active ? 'Visible' : 'Oculta'}</Badge>
                ) : undefined
            }
        >
            <Form
                action={editing ? `/paymentmethods/${method.id}` : '/paymentmethods'}
                method={editing ? 'put' : 'post'}
            >
                {({ errors, processing }) => (
                    <div className="grid gap-4">
                        <Field label="Tipo" error={errors.kind}>
                            <Select
                                name="kind"
                                value={kind}
                                onChange={(event) => setKind(event.target.value as PaymentMethodKind)}
                            >
                                <option value="qr">QR para escanear</option>
                                <option value="bank">Cuenta bancaria</option>
                            </Select>
                        </Field>

                        <div className="grid gap-4 sm:grid-cols-2">
                            <Field label="Banco" error={errors.bank}>
                                <Input name="bank" defaultValue={method?.bank} required placeholder="Banco Económico" />
                            </Field>
                            <Field label="Titular" error={errors.holder} hint="Como figura en la cuenta.">
                                <Input name="holder" defaultValue={method?.holder} required placeholder="Hilo SRL" />
                            </Field>
                        </div>

                        {kind === 'bank' ? (
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="Número de cuenta" error={errors.account}>
                                    <Input
                                        name="account"
                                        defaultValue={method?.account ?? ''}
                                        inputMode="numeric"
                                        placeholder="1234567890"
                                    />
                                </Field>
                                <Field label="Tipo de cuenta" error={errors.account_kind}>
                                    <Select name="account_kind" defaultValue={method?.account_kind ?? ''}>
                                        <option value="">Sin especificar</option>
                                        {accountKinds.map((name) => (
                                            <option key={name} value={name}>
                                                {name}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                            </div>
                        ) : (
                            <input type="hidden" name="account" value="" />
                        )}

                        <Field
                            label="NIT o CI del titular"
                            error={errors.document}
                            hint="Opcional, pero varios bancos lo piden para dar de alta la cuenta."
                        >
                            <Input name="document" defaultValue={method?.document ?? ''} placeholder="1234567 LP" />
                        </Field>

                        <Field
                            label={kind === 'qr' ? 'Imagen del QR' : 'Imagen (opcional)'}
                            error={errors.image}
                            hint={
                                editing && method.image_url
                                    ? 'Elige otra imagen solo si quieres reemplazar la actual.'
                                    : 'JPG, PNG o WebP de hasta 4 MB. La captura del QR que te dio el banco.'
                            }
                        >
                            <div className="flex items-center gap-3">
                                {method?.image_url && (
                                    <Thumb
                                        src={method.image_url}
                                        alt={method.bank}
                                        className="size-20 shrink-0 object-contain"
                                    />
                                )}
                                <Input
                                    type="file"
                                    name="image"
                                    accept="image/jpeg,image/png,image/webp"
                                    className="file:mr-3 file:border-0 file:bg-linen file:px-3 file:py-1 file:text-sm file:font-semibold"
                                />
                            </div>
                        </Field>

                        <Field
                            label="Nota para el cliente"
                            error={errors.note}
                            hint="Una línea corta: «Pon el código de tu pedido en el detalle»."
                        >
                            <Textarea name="note" defaultValue={method?.note ?? ''} rows={2} maxLength={200} />
                        </Field>

                        <label className="flex items-center gap-3 text-sm font-semibold">
                            <input
                                type="checkbox"
                                name="active"
                                defaultChecked={method?.active ?? true}
                                className="size-5 accent-thread"
                            />
                            {kind === 'qr' ? 'Mostrar este QR en la vitrina' : 'Mostrar esta cuenta en la vitrina'}
                        </label>

                        <div className="flex flex-wrap gap-2">
                            <Button type="submit" variant="primary" disabled={processing}>
                                {editing ? (
                                    processing ? (
                                        'Guardando…'
                                    ) : (
                                        'Guardar cambios'
                                    )
                                ) : (
                                    <>
                                        {kind === 'qr' ? (
                                            <QrCode className="size-4" aria-hidden />
                                        ) : (
                                            <Banknote className="size-4" aria-hidden />
                                        )}
                                        {processing ? 'Creando…' : 'Crear forma de pago'}
                                    </>
                                )}
                            </Button>
                            {!editing && (
                                <span className="inline-flex items-center gap-1.5 text-xs text-ink-soft">
                                    <Plus className="size-3.5" aria-hidden />
                                    Puedes cargar varias cuentas y un QR.
                                </span>
                            )}
                        </div>
                    </div>
                )}
            </Form>

            {editing && (
                <Form
                    action={`/paymentmethods/${method.id}`}
                    method="delete"
                    onBefore={confirmDestroy}
                    className="mt-4 border-t border-ink/15 pt-4"
                >
                    {({ processing }) => (
                        <Button type="submit" size="sm" variant="danger" disabled={processing}>
                            Eliminar
                        </Button>
                    )}
                </Form>
            )}
        </Card>
    );
}
