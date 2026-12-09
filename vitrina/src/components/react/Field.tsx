import type { ReactNode } from 'react';

type Props = {
    label: string;
    name: string;
    error?: string;
    hint?: string;
    optional?: boolean;
    children?: ReactNode;
} & Omit<React.InputHTMLAttributes<HTMLInputElement>, 'name' | 'className'>;

/** One labelled input of a form, with whatever the API said about it. */
export default function Field({ label, name, error, hint, optional, children, ...input }: Props) {
    return (
        <label className="block">
            <span className="mb-1.5 block text-sm font-semibold">
                {label} {optional && <span className="font-normal text-ink-soft">(opcional)</span>}
            </span>
            {children ?? <input className="input" name={name} {...input} />}
            {error ? (
                <span className="mt-1 block text-xs font-semibold text-thread-dark">{error}</span>
            ) : (
                hint && <span className="mt-1 block text-xs text-ink-soft">{hint}</span>
            )}
        </label>
    );
}
