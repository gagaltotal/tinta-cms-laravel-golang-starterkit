import { useEffect, useRef } from 'react';

/** Wraps a callback so it runs once the caller has been quiet for `delay` ms. */
export function useDebouncedCallback<Args extends unknown[]>(callback: (...args: Args) => void, delay: number) {
    const latest = useRef(callback);
    const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

    useEffect(() => {
        latest.current = callback;
    });
    useEffect(() => () => clearTimeout(timer.current), []);

    return (...args: Args) => {
        clearTimeout(timer.current);
        timer.current = setTimeout(() => latest.current(...args), delay);
    };
}
