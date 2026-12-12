import { useEffect, useState } from 'react';
import { User } from 'lucide-react';
import { account, forgetAccount, knownAccount, onAccount, rememberAccount } from '../../lib/client';
import type { Account } from '../../lib/types';

type Props = {
    variant?: 'header' | 'mobile';
    active?: boolean;
};

/** The header's link to the account: the customer's name, or an invitation to sign in. */
export default function AccountBadge({ variant = 'header', active = false }: Props) {
    const [current, setCurrent] = useState<Account | null>(null);
    const [known, setKnown] = useState(false);

    useEffect(() => {
        let wanted = true;

        // The name the browser remembers is drawn first, so a signed-in customer
        // never sees «Ingresar» flash. Then the API settles it: the session is a
        // cookie this code can't read, so asking is the only way to be sure.
        setCurrent(knownAccount());
        setKnown(true);

        account()
            .then((found) => {
                if (wanted) {
                    setCurrent(found);
                    rememberAccount(found);
                }
            })
            .catch(() => {
                if (wanted) {
                    setCurrent(null);
                    forgetAccount();
                }
            });

        const stop = onAccount(() => wanted && setCurrent(knownAccount()));

        return () => {
            wanted = false;
            stop();
        };
    }, []);

    if (variant === 'mobile') {
        const href = known && current ? '/cuenta' : '/cuenta/ingresar';
        const label = known && current ? current.name.split(' ')[0] : 'Cuenta';

        return (
            <a
                href={href}
                aria-current={active ? 'page' : undefined}
                className={`relative flex min-h-14 flex-col items-center justify-center gap-1 px-1 text-[11px] font-semibold transition-colors ${
                    active ? 'text-thread-dark' : 'text-ink-soft hover:text-ink'
                }`}
            >
                {active && <span className="absolute inset-x-3 top-0 h-0.5 bg-thread" aria-hidden="true" />}
                <span className="relative">
                    <User className="size-5" aria-hidden="true" />
                    {known && current && (
                        <span className="absolute -top-0.5 -right-1 size-2 rounded-full bg-moss ring-2 ring-paper" aria-hidden="true" />
                    )}
                </span>
                <span className="max-w-full truncate">{label}</span>
            </a>
        );
    }

    // Until the browser has looked, nothing is drawn: the server has no way to
    // know whose session this is, so it would only ever guess.
    if (!known) {
        return null;
    }

    if (!current) {
        return (
            <a href="/cuenta/ingresar" className="text-sm font-semibold underline-offset-4 hover:text-thread-dark hover:underline">
                Ingresar
            </a>
        );
    }

    return (
        <a href="/cuenta" className="text-sm font-semibold underline-offset-4 hover:text-thread-dark hover:underline">
            {current.name}
        </a>
    );
}
