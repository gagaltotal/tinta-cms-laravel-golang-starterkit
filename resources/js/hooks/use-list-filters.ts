import { router } from '@inertiajs/react';
import { useState } from 'react';
import { useDebouncedCallback } from './use-debounced-callback';

/**
 * Keeps the text of a list's filters in state and sends them to the server. The
 * server filters the list; this only builds the query string. Sorting and other
 * parameters already in the address are kept, and the page number is reset.
 */
export function useListFilters<T extends Record<string, string>>(initial: T) {
    const [values, setValues] = useState(initial);

    const visit = (changed: Partial<T>) => {
        const target = new URL(window.location.href);
        for (const [key, value] of Object.entries(changed)) {
            if (value) {
                target.searchParams.set(key, value);
            } else {
                target.searchParams.delete(key);
            }
        }
        target.searchParams.delete('page');
        router.get(target.pathname + target.search, {}, { preserveState: true, preserveScroll: true, replace: true });
    };

    const typing = useDebouncedCallback(visit, 320);

    /** Updates a filter. Text waits until typing pauses; choices apply at once. */
    const set = (key: keyof T & string, value: string, options: { instant?: boolean } = {}) => {
        setValues((current) => ({ ...current, [key]: value }));
        const changed = { [key]: value } as Partial<T>;
        if (options.instant) {
            visit(changed);
        } else {
            typing(changed);
        }
    };

    return { values, set };
}
