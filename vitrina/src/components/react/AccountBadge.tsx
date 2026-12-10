import { useEffect, useState } from 'react';
import { account, forgetAccount, knownAccount, onAccount, rememberAccount } from '../../lib/client';
import type { Account } from '../../lib/types';

/** The header's link to the account: the customer's name, or an invitation to sign in. */
export default function AccountBadge() {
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
