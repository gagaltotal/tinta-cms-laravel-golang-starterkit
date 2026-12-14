import { router } from '@inertiajs/react';
import { useEffect, type RefObject } from 'react';

/**
 * Warns before leaving a form with unsaved edits, whether by closing the tab or
 * by following a link. Set `skip.current = true` just before submitting, so the
 * save itself is not mistaken for leaving.
 */
export function useUnsavedChanges(dirty: boolean, skip: RefObject<boolean>) {
    useEffect(() => {
        if (!dirty) {
            return;
        }
        const onUnload = (event: BeforeUnloadEvent) => {
            event.preventDefault();
        };
        window.addEventListener('beforeunload', onUnload);
        const off = router.on('before', (event) => {
            if (skip.current) {
                return;
            }
            const visit = event.detail.visit;
            if (visit.method !== 'get' || visit.prefetch) {
                return;
            }
            if (!window.confirm('Perubahan belum disimpan. Tinggalkan halaman ini?')) {
                event.preventDefault();
            }
        });

        return () => {
            window.removeEventListener('beforeunload', onUnload);
            off();
        };
    }, [dirty, skip]);
}
