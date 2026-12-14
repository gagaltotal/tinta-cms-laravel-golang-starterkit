import { cn } from '@/lib/utils';

/** The ink drop. It is the same mark as the favicon. */
export function LogoMark({ className }: { className?: string }) {
    return (
        <svg viewBox="0 0 32 32" className={cn('size-7', className)} aria-hidden>
            <path
                d="M16 2.5c3.9 5.300 7 8.900 7 13.400a7 7 0 0 1-14 0c0-4.500 3.100-8.100 7-13.400z"
                fill="var(--accent)"
            />
            <circle cx="13.300" cy="19" r="2" fill="var(--accent-ink)" opacity=".85" />
        </svg>
    );
}

export function Logo({
    name,
    src,
    className,
    markClassName,
}: {
    name: string;
    /** The logo an admin uploaded. Without it the built-in mark is drawn. */
    src?: string;
    className?: string;
    markClassName?: string;
}) {
    return (
        <span className={cn('inline-flex items-center gap-2', className)}>
            {src ? (
                <img src={src} alt="" className={cn('size-7 rounded-md object-contain', markClassName)} />
            ) : (
                <LogoMark className={markClassName} />
            )}
            <span className="display text-[1.55rem] leading-none font-[520] tracking-tight">{name}</span>
        </span>
    );
}
