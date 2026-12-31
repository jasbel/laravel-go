import { useState } from 'react';
import { Input } from '@/components/ui';

/** Lee «1:30», «0:90» o «90» como minutos; sin dos puntos son minutos. */
function parse(text: string): number {
    const [first, second] = text.trim().split(':');
    const minutes = second === undefined ? Number(first) : Number(first) * 60 + Number(second);

    return Number.isFinite(minutes) ? Math.max(Math.round(minutes), 0) : 0;
}

function format(minutes: number): string {
    return `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, '0')}`;
}

/** Una duración escrita en horas:minutos que se guarda en minutos. */
export default function DurationInput({ name, defaultMinutes }: { name: string; defaultMinutes: number }) {
    const [text, setText] = useState(format(defaultMinutes));
    const minutes = parse(text);

    return (
        <span className="flex items-center gap-3">
            <Input
                value={text}
                onChange={(event) => setText(event.target.value)}
                onBlur={() => setText(format(minutes))}
                inputMode="numeric"
                pattern="\d{1,2}(:\d{1,3})?|\d{1,3}"
                placeholder="1:30"
                required
            />
            <span className="shrink-0 text-sm text-ink-soft opacity-60 tabular-nums">{minutes} min</span>
            <input type="hidden" name={name} value={minutes} />
        </span>
    );
}
