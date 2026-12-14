import { useCallback, useEffect, useSyncExternalStore } from 'react';

export type Theme = 'light' | 'dark' | 'system';

const KEY = 'tinta-theme';
const listeners = new Set<() => void>();

function read(): Theme {
    try {
        const value = localStorage.getItem(KEY);

        return value === 'light' || value === 'dark' ? value : 'system';
    } catch {
        return 'system';
    }
}

function prefersDark(): boolean {
    return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

export function isDark(theme: Theme): boolean {
    return theme === 'dark' || (theme === 'system' && prefersDark());
}

function apply(theme: Theme): void {
    const root = document.documentElement;
    const dark = isDark(theme);
    root.classList.toggle('dark', dark);
    root.style.colorScheme = dark ? 'dark' : 'light';
}

function subscribe(listener: () => void): () => void {
    listeners.add(listener);

    return () => listeners.delete(listener);
}

/** The saved theme and a way to change it. The choice is kept in localStorage. */
export function useTheme() {
    const theme = useSyncExternalStore(subscribe, read, (): Theme => 'system');

    const setTheme = useCallback((next: Theme) => {
        try {
            localStorage.setItem(KEY, next);
        } catch {
            // Storage can be blocked; the theme then lasts until the page closes.
        }
        apply(next);
        listeners.forEach((listener) => listener());
    }, []);

    // Follow the operating system while the theme is "system".
    useEffect(() => {
        if (theme !== 'system') {
            return;
        }
        const query = window.matchMedia('(prefers-color-scheme: dark)');
        const onChange = () => apply('system');
        query.addEventListener('change', onChange);

        return () => query.removeEventListener('change', onChange);
    }, [theme]);

    return { theme, setTheme, dark: typeof window !== 'undefined' && isDark(theme) };
}
