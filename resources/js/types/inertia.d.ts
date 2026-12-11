import type { PageProps as InertiaPageProps } from '@inertiajs/core';

import type { User } from './index';

declare module '@inertiajs/core' {
    interface PageProps {
        auth: { user: User | null };
        /** El origen de las fotos del catálogo: /storage, o el dominio de R2 en producción. */
        assets: string;
        /** El dominio de la vitrina, donde el cliente abre su pedido. */
        storefront: string;
        name: string;
        status?: string | null;
        flash?: { toast?: string };
        errors: Record<string, string>;
    }
}

export type SharedProps = InertiaPageProps;
