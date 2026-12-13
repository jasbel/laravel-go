import { useId, useState, type ReactNode } from 'react';
import { Eye, EyeOff } from 'lucide-react';

type Props = {
    label: string;
    name: string;
    error?: string;
    hint?: string;
    optional?: boolean;
    children?: ReactNode;
} & Omit<React.InputHTMLAttributes<HTMLInputElement>, 'name' | 'className'>;

/** One labelled input of a form, with whatever the API said about it. */
export default function Field({ label, name, error, hint, optional, children, type, ...input }: Props) {
    const id = useId();
    const messageId = `${id}-msg`;
    const isPassword = !children && type === 'password';
    const [visible, setVisible] = useState(false);

    if (children) {
        return (
            <label className="block">
                <span className="mb-1.5 block text-sm font-semibold">
                    {label} {optional && <span className="font-normal text-ink-soft">(opcional)</span>}
                </span>
                {children}
                {error ? (
                    <span id={messageId} role="alert" className="mt-1 block text-xs font-semibold text-thread-dark">
                        {error}
                    </span>
                ) : (
                    hint && (
                        <span id={messageId} className="mt-1 block text-xs text-ink-soft">
                            {hint}
                        </span>
                    )
                )}
            </label>
        );
    }

    return (
        <div className="block">
            <label htmlFor={id} className="mb-1.5 block text-sm font-semibold">
                {label} {optional && <span className="font-normal text-ink-soft">(opcional)</span>}
            </label>
            {isPassword ? (
                <div className="relative">
                    <input
                        id={id}
                        className="input pr-12"
                        name={name}
                        type={visible ? 'text' : 'password'}
                        aria-invalid={error ? true : undefined}
                        aria-describedby={error || hint ? messageId : undefined}
                        {...input}
                    />
                    <button
                        type="button"
                        onClick={() => setVisible((shown) => !shown)}
                        aria-label={visible ? 'Ocultar contraseña' : 'Mostrar contraseña'}
                        aria-pressed={visible}
                        className="absolute top-1/2 right-0.5 flex size-11 -translate-y-1/2 items-center justify-center text-ink-soft transition-colors hover:text-ink"
                    >
                        {visible ? <EyeOff className="size-5" aria-hidden /> : <Eye className="size-5" aria-hidden />}
                    </button>
                </div>
            ) : (
                <input
                    id={id}
                    className="input"
                    name={name}
                    type={type}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={error || hint ? messageId : undefined}
                    {...input}
                />
            )}
            {error ? (
                <span id={messageId} role="alert" className="mt-1 block text-xs font-semibold text-thread-dark">
                    {error}
                </span>
            ) : (
                hint && (
                    <span id={messageId} className="mt-1 block text-xs text-ink-soft">
                        {hint}
                    </span>
                )
            )}
        </div>
    );
}
