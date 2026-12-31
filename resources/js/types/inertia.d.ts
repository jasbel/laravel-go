import type { PageProps as InertiaPageProps } from '@inertiajs/core';

import type { CashLink, User } from './index';

declare module '@inertiajs/core' {
    /** Lo que `inertia.Flash` deja en la página: viaja fuera de los props, así
        que se lee con `usePage().flash` y no con `usePage().props`. */
    interface InertiaConfig {
        flashDataType: {
            toast?: string;
            /** El enlace que solo se muestra una vez, como el de una deuda recién cargada. */
            link?: string;
            /** La vista previa o el resumen de una importación CSV del salón. */
            import?: unknown;
        };
    }

    interface PageProps {
        auth: { user: User | null };
        /** Las cajas prendidas que quien entra puede abrir: el menú solo muestra el módulo donde está encendido. */
        cash: CashLink[];
        /** El origen de las fotos del catálogo: /storage, o el dominio de R2 en producción. */
        assets: string;
        /** El dominio de la vitrina, donde el cliente abre su pedido. */
        storefront: string;
        salonHost: boolean;
        /** Avisos del salón sin atender. */
        salonNotices: number;
        name: string;
        status?: string | null;
        errors: Record<string, string>;
    }
}

export type SharedProps = InertiaPageProps;
