import { router, usePage } from '@inertiajs/react';
import { Check, Download, FileUp, X } from 'lucide-react';
import { useState } from 'react';
import AppLayout from '@/layouts/AppLayout';
import { Badge, Button, Card, Field, PageHeader, Select } from '@/components/ui';

type Column = { name: string; required: boolean; example: string; hint: string; options?: string[] };

type ImportRow = { line: number; label: string; action: 'create' | 'update' | 'error'; errors: string[] | null };

type ImportResult = {
    kind: string;
    file: string;
    saved: boolean;
    created: number;
    updated: number;
    failed: number;
    rows: ImportRow[];
};

type Props = {
    kinds: string[];
    labels: Record<string, string>;
    columns: Record<string, Column[]>;
};

const actionLabels = { create: 'Nueva', update: 'Se actualiza', error: 'Con error' } as const;
const actionTones = { create: 'moss', update: 'denim', error: 'thread' } as const;

export default function Index({ kinds, labels, columns }: Props) {
    const { flash, props } = usePage();
    const errors = (props.errors ?? {}) as Record<string, string>;
    const result = (flash?.import ?? null) as ImportResult | null;

    const [kind, setKind] = useState(result?.kind ?? kinds[0]);
    const [file, setFile] = useState<File | null>(null);
    const [processing, setProcessing] = useState(false);
    const [onlyErrors, setOnlyErrors] = useState(false);

    // La vista previa vale para el archivo que se eligió: cambiar de archivo o de
    // tipo pide revisarla de nuevo antes de guardar.
    const preview = result && !result.saved && result.kind === kind && file?.name === result.file ? result : null;

    function send(confirm: boolean) {
        if (!file) {
            return;
        }
        router.post(
            '/salon/imports',
            { kind, file, confirm: confirm ? 1 : 0 },
            {
                forceFormData: true,
                preserveScroll: true,
                onStart: () => setProcessing(true),
                onFinish: () => setProcessing(false),
                onSuccess: () => {
                    if (confirm) {
                        setFile(null);
                    }
                },
            },
        );
    }

    const shown = result ? result.rows.filter((row) => !onlyErrors || row.action === 'error') : [];

    return (
        <AppLayout title="Importar datos">
            <PageHeader
                title="Importar datos"
                description="Sube tus clientas, servicios, especialistas o productos desde Excel. Primero ves qué pasará con cada fila; nada se guarda hasta que confirmas."
            />

            <div className="grid items-start gap-6 lg:grid-cols-3">
                <Card title="1. Elige y sube el archivo" className="lg:col-span-2">
                    <div className="space-y-4">
                        <Field label="¿Qué vas a importar?" error={errors.kind}>
                            <Select value={kind} onChange={(event) => setKind(event.target.value)}>
                                {kinds.map((option) => (
                                    <option key={option} value={option}>
                                        {labels[option]}
                                    </option>
                                ))}
                            </Select>
                        </Field>

                        <Field
                            label="Archivo de Excel"
                            error={errors.file}
                            hint="Lo más fácil: descarga la plantilla, llénala en Excel y súbela tal cual (.xlsx). También sirve un CSV."
                        >
                            <input
                                type="file"
                                accept=".xlsx,.csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,text/csv"
                                key={kind}
                                onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                                className="block w-full border border-ink/25 bg-paper p-2 text-sm file:mr-3 file:border-0 file:bg-ink file:px-3 file:py-1.5 file:text-paper"
                            />
                        </Field>

                        <div className="flex flex-wrap gap-2">
                            <Button variant="primary" onClick={() => send(false)} disabled={!file || processing}>
                                <FileUp className="size-4" aria-hidden />
                                {processing && !preview ? 'Revisando…' : 'Revisar archivo'}
                            </Button>
                            <Button onClick={() => window.location.assign(`/salon/imports/${kind}/template`)}>
                                <Download className="size-4" aria-hidden />
                                Descargar plantilla de Excel
                            </Button>
                        </div>
                    </div>
                </Card>

                <Card title={`Columnas de ${labels[kind]?.toLowerCase()}`}>
                    <ul className="space-y-2 text-sm">
                        {columns[kind]?.map((column) => (
                            <li key={column.name}>
                                <span className="font-mono font-semibold">{column.name}</span>
                                {column.required && <span className="ml-1 text-thread-dark">*</span>}
                                <p className="text-ink-soft">{column.hint}</p>
                                {column.options && (
                                    <p className="text-xs text-ink-soft">
                                        Se elige de la lista: {column.options.join(', ')}.
                                    </p>
                                )}
                            </li>
                        ))}
                    </ul>
                    <p className="mt-4 border-t border-ink/15 pt-3 text-xs text-ink-soft">
                        * Obligatoria. El orden de las columnas no importa, y las que no uses puedes borrarlas. Si una
                        fila ya existe, se actualiza con lo que escribas; lo que dejes vacío queda como estaba.
                    </p>
                </Card>
            </div>

            {result && result.kind === kind && (
                <Card
                    title={result.saved ? `Guardado · ${result.file}` : `2. Revisa · ${result.file}`}
                    className="mt-6"
                    actions={
                        result.failed > 0 && (
                            <Button size="sm" onClick={() => setOnlyErrors((current) => !current)}>
                                {onlyErrors ? 'Ver todas' : 'Ver solo errores'}
                            </Button>
                        )
                    }
                >
                    <div className="mb-4 flex flex-wrap gap-2">
                        <Badge tone="moss">
                            {result.created} {result.saved ? 'creadas' : 'nuevas'}
                        </Badge>
                        <Badge tone="denim">
                            {result.updated} {result.saved ? 'actualizadas' : 'se actualizan'}
                        </Badge>
                        {result.failed > 0 && (
                            <Badge tone="thread">
                                {result.failed} con error{result.saved ? ', saltadas' : ''}
                            </Badge>
                        )}
                    </div>

                    <ul className="max-h-[28rem] divide-y divide-ink/10 overflow-y-auto">
                        {shown.map((row) => (
                            <li key={row.line} className="flex items-start justify-between gap-3 py-2.5 text-sm">
                                <div className="min-w-0">
                                    <p className="font-semibold">
                                        <span className="mr-2 text-ink-soft tabular-nums">Fila {row.line}</span>
                                        {row.label || '—'}
                                    </p>
                                    {row.errors?.map((error) => (
                                        <p key={error} className="text-xs font-semibold text-thread-dark">
                                            {error}
                                        </p>
                                    ))}
                                </div>
                                <Badge tone={actionTones[row.action]}>{actionLabels[row.action]}</Badge>
                            </li>
                        ))}
                    </ul>

                    {preview && (
                        <div className="mt-4 flex flex-wrap items-center gap-3 border-t border-ink/15 pt-4">
                            <Button
                                variant="primary"
                                onClick={() => send(true)}
                                disabled={processing || preview.created + preview.updated === 0}
                            >
                                <Check className="size-4" aria-hidden />
                                {processing ? 'Guardando…' : `Guardar ${preview.created + preview.updated} filas`}
                            </Button>
                            <Button onClick={() => setFile(null)}>
                                <X className="size-4" aria-hidden />
                                Cancelar
                            </Button>
                            {preview.failed > 0 && (
                                <p className="text-sm text-ink-soft">
                                    {preview.failed === 1
                                        ? 'La fila con error se salta.'
                                        : `Las ${preview.failed} filas con error se saltan.`}{' '}
                                    Puedes corregirlas en Excel y subirlas después.
                                </p>
                            )}
                        </div>
                    )}
                </Card>
            )}
        </AppLayout>
    );
}
