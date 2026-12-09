import { useEffect, useState } from 'react';
import { onSession, session } from '../../lib/client';
import type { Session } from '../../lib/types';

/** The header's link to the account: the customer's name, or an invitation to sign in. */
export default function AccountBadge() {
    const [current, setCurrent] = useState<Session | null>(null);
    const [mounted, setMounted] = useState(false);

    useEffect(() => {
        const read = () => setCurrent(session());

        read();
        setMounted(true);

        return onSession(read);
    }, []);

    // Until the browser reads its own storage, nothing is drawn: a flash of
    // "Ingresar" to a customer who is signed in reads as being signed out.
    if (!mounted) {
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
            {current.account.name}
        </a>
    );
}
