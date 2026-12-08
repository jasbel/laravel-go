import { useState } from 'react';
import { Plus } from 'lucide-react';
import { postJSON } from '@/lib/http';
import type { ProductPreset } from '@/types';

const groups: Record<string, string> = {
    base: 'Prenda',
    tela: 'Tela',
    manga: 'Manga',
    corte: 'Corte',
    color: 'Color',
};

type Props = {
    presets: ProductPreset[];
    categoryId: string;
    /** Adds a tapped word to the product's name. */
    onPick: (value: string) => void;
    /** Receives a word the administrator just taught, to offer it from then on. */
    onLearned: (preset: ProductPreset) => void;
};

/** The words a product's name is built from. A word that is missing can be added here, once. */
export default function Chips({ presets, categoryId, onPick, onLearned }: Props) {
    const [adding, setAdding] = useState<string | null>(null);
    const [word, setWord] = useState('');
    const [problem, setProblem] = useState('');
    const [sending, setSending] = useState(false);

    const byKind = new Map<string, ProductPreset[]>();
    for (const preset of presets) {
        if (preset.category_id !== null && String(preset.category_id) !== categoryId) {
            continue;
        }
        byKind.set(preset.kind, [...(byKind.get(preset.kind) ?? []), preset]);
    }
    const kinds = [...new Set([...Object.keys(groups), ...byKind.keys()])];

    async function learn(kind: string) {
        const value = word.trim();
        if (value === '' || sending) {
            return;
        }

        setSending(true);
        setProblem('');

        try {
            const learned = await postJSON<ProductPreset>('/products/presets', { kind, value, category_id: null });
            onLearned(learned);
            onPick(learned.value);
            setWord('');
            setAdding(null);
        } catch (failure) {
            setProblem(failure instanceof Error ? failure.message : 'No se pudo guardar la palabra.');
        } finally {
            setSending(false);
        }
    }

    return (
        <div className="space-y-2.5">
            {kinds.map((kind) => (
                <div key={kind} className="flex flex-wrap items-center gap-1.5">
                    <span className="w-14 shrink-0 text-xs font-semibold text-ink-soft">{groups[kind] ?? kind}</span>
                    {(byKind.get(kind) ?? []).map((preset) => (
                        <button
                            key={preset.id}
                            type="button"
                            onClick={() => onPick(preset.value)}
                            className="border border-ink/20 px-2.5 py-1.5 text-sm font-semibold text-ink transition-colors active:bg-thread active:text-paper"
                        >
                            {preset.value}
                        </button>
                    ))}
                    <button
                        type="button"
                        onClick={() => {
                            setAdding(adding === kind ? null : kind);
                            setProblem('');
                        }}
                        aria-label={`Agregar una palabra en ${groups[kind] ?? kind}`}
                        aria-expanded={adding === kind}
                        className="flex size-8 items-center justify-center border border-dashed border-thread/60 text-thread-dark"
                    >
                        <Plus className="size-4" aria-hidden />
                    </button>
                </div>
            ))}

            {adding && (
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        void learn(adding);
                    }}
                    className="flex gap-2 pl-16"
                >
                    <input
                        value={word}
                        onChange={(event) => setWord(event.target.value)}
                        placeholder={`Nueva palabra para ${groups[adding] ?? adding}…`}
                        aria-label="Palabra nueva"
                        maxLength={40}
                        autoCapitalize="none"
                        className="input min-w-0 flex-1"
                    />
                    <button
                        type="submit"
                        disabled={sending || word.trim() === ''}
                        className="btn btn-primary px-4 py-2"
                    >
                        {sending ? '…' : 'Agregar'}
                    </button>
                </form>
            )}
            {problem && (
                <p role="alert" className="pl-16 text-xs font-semibold text-thread-dark">
                    {problem}
                </p>
            )}
        </div>
    );
}
