import { router, usePage } from '@inertiajs/react';
import { AlertTriangle, CheckCircle2, X } from 'lucide-react';
import { AnimatePresence, motion } from 'motion/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { cn } from '@/lib/utils';
import type { Toast } from '@/types';

interface Item extends Toast {
    id: number;
}

function toastOf(flash: unknown): Toast | null {
    const toast = (flash as { toast?: Toast } | null | undefined)?.toast;

    return toast && typeof toast.message === 'string' ? toast : null;
}

/** Shows the message a handler flashed with support.Success or support.Failure. */
export function Toaster() {
    const [items, setItems] = useState<Item[]>([]);
    const next = useRef(0);
    const timers = useRef(new Map<number, ReturnType<typeof setTimeout>>());
    const initial = usePage().flash;

    const dismiss = useCallback((id: number) => {
        clearTimeout(timers.current.get(id));
        timers.current.delete(id);
        setItems((list) => list.filter((item) => item.id !== id));
    }, []);

    const push = useCallback(
        (toast: Toast) => {
            const id = ++next.current;
            setItems((list) => [...list.slice(-2), { ...toast, id }]);
            timers.current.set(
                id,
                setTimeout(() => dismiss(id), toast.type === 'error' ? 8000 : 4500),
            );
        },
        [dismiss],
    );

    useEffect(() => {
        const first = toastOf(initial);
        if (first) {
            push(first);
        }
        // Only the flash that came with the first page load; later ones arrive as events.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(
        () =>
            router.on('flash', (event) => {
                const toast = toastOf(event.detail.flash);
                if (toast) {
                    push(toast);
                }
            }),
        [push],
    );

    useEffect(() => {
        const pending = timers.current;

        return () => pending.forEach((timer) => clearTimeout(timer));
    }, []);

    return (
        <div
            aria-live="polite"
            className="pointer-events-none fixed inset-x-0 bottom-0 z-60 flex flex-col items-center gap-2 p-4 sm:items-end sm:p-6"
        >
            <AnimatePresence initial={false}>
                {items.map((item) => (
                    <motion.div
                        key={item.id}
                        layout
                        role={item.type === 'error' ? 'alert' : 'status'}
                        initial={{ opacity: 0, y: 24, scale: 0.96 }}
                        animate={{ opacity: 1, y: 0, scale: 1 }}
                        exit={{ opacity: 0, x: 24, scale: 0.96 }}
                        transition={{ type: 'spring', stiffness: 420, damping: 34 }}
                        className={cn(
                            'pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-xl border bg-surface p-3.5 pr-2.5 shadow-card',
                            item.type === 'error' ? 'border-danger/40' : 'border-line',
                        )}
                    >
                        {item.type === 'error' ? (
                            <AlertTriangle className="mt-0.5 size-4.5 shrink-0 text-danger" aria-hidden />
                        ) : (
                            <CheckCircle2 className="mt-0.5 size-4.5 shrink-0 text-success" aria-hidden />
                        )}
                        <p className="flex-1 text-sm leading-snug text-ink">{item.message}</p>
                        <button
                            type="button"
                            onClick={() => dismiss(item.id)}
                            aria-label="Tutup pesan"
                            className="grid size-6 shrink-0 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
                        >
                            <X className="size-3.5" />
                        </button>
                    </motion.div>
                ))}
            </AnimatePresence>
        </div>
    );
}
