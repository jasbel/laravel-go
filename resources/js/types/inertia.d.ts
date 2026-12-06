import type { PageProps as InertiaPageProps } from '@inertiajs/core';

import type { User } from './index';

declare module '@inertiajs/core' {
    interface PageProps {
        auth: { user: User | null };
        name: string;
        status?: string | null;
        flash?: { toast?: string };
        errors: Record<string, string>;
    }
}

export type SharedProps = InertiaPageProps;
