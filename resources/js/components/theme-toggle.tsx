import { Monitor, Moon, Sun } from 'lucide-react';
import { AnimatePresence, motion } from 'motion/react';
import { useTheme, type Theme } from '@/lib/theme';
import { cn } from '@/lib/utils';

/** A button that flips between light and dark, with the icon turning into the other. */
export function ThemeToggle({ className }: { className?: string }) {
    const { dark, setTheme } = useTheme();

    return (
        <button
            type="button"
            onClick={() => setTheme(dark ? 'light' : 'dark')}
            aria-label={dark ? 'Ganti ke tema terang' : 'Ganti ke tema gelap'}
            className={cn(
                'relative grid size-9 place-items-center overflow-hidden rounded-lg text-ink-soft transition-colors hover:bg-sunken hover:text-ink',
                className,
            )}
        >
            <AnimatePresence mode="wait" initial={false}>
                <motion.span
                    key={dark ? 'moon' : 'sun'}
                    initial={{ y: 14, rotate: -50, opacity: 0 }}
                    animate={{ y: 0, rotate: 0, opacity: 1 }}
                    exit={{ y: -14, rotate: 50, opacity: 0 }}
                    transition={{ duration: 0.22, ease: [0.16, 1, 0.3, 1] }}
                    className="grid place-items-center"
                >
                    {dark ? <Moon className="size-4.5" /> : <Sun className="size-4.5" />}
                </motion.span>
            </AnimatePresence>
        </button>
    );
}

const options: { value: Theme; label: string; icon: typeof Sun }[] = [
    { value: 'light', label: 'Terang', icon: Sun },
    { value: 'system', label: 'Sistem', icon: Monitor },
    { value: 'dark', label: 'Gelap', icon: Moon },
];

/** Three choices: light, follow the system, dark. */
export function ThemeSwitch({ className }: { className?: string }) {
    const { theme, setTheme } = useTheme();

    return (
        <div
            role="radiogroup"
            aria-label="Tema"
            className={cn('relative inline-flex rounded-lg bg-sunken p-0.5', className)}
        >
            {options.map(({ value, label, icon: Icon }) => {
                const active = theme === value;

                return (
                    <button
                        key={value}
                        type="button"
                        role="radio"
                        aria-checked={active}
                        aria-label={label}
                        title={label}
                        onClick={() => setTheme(value)}
                        className={cn(
                            'relative grid h-7 w-9 place-items-center rounded-md transition-colors',
                            active ? 'text-ink' : 'text-muted hover:text-ink',
                        )}
                    >
                        {active && (
                            <motion.span
                                layoutId="theme-switch"
                                transition={{ type: 'spring', stiffness: 500, damping: 36 }}
                                className="absolute inset-0 rounded-md bg-surface shadow-sm ring-1 ring-line"
                            />
                        )}
                        <Icon className="relative size-3.75" />
                    </button>
                );
            })}
        </div>
    );
}
