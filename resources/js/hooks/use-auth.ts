import { usePage } from '@inertiajs/react';
import { useMemo } from 'react';
import type { SharedProps } from '@/types';

/** The signed-in user and a permission check. Hiding a button is a courtesy: the server checks again. */
export function useAuth() {
    const { auth } = usePage<SharedProps>().props;
    const permissions = useMemo(() => new Set(auth?.permissions ?? []), [auth]);

    return {
        user: auth?.user ?? null,
        can: (permission: string) => permissions.has(permission),
    };
}

export function useSite() {
    return usePage<SharedProps>().props.site;
}
