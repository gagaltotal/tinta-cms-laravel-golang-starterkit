import { Loader2 } from 'lucide-react';
import { motion } from 'motion/react';
import type { ReactNode } from 'react';
import type { PostState } from '@/types';
import { cn } from '@/lib/utils';

export type Tone = 'neutral' | 'accent' | 'success' | 'warning' | 'danger' | 'info';

const tones: Record<Tone, { chip: string; dot: string }> = {
    neutral: { chip: 'bg-sunken text-ink-soft', dot: 'bg-muted' },
    accent: { chip: 'bg-accent-soft text-accent', dot: 'bg-accent' },
    success: { chip: 'bg-success-soft text-success', dot: 'bg-success' },
    warning: { chip: 'bg-warning-soft text-warning', dot: 'bg-warning' },
    danger: { chip: 'bg-danger-soft text-danger', dot: 'bg-danger' },
    info: { chip: 'bg-info-soft text-info', dot: 'bg-info' },
};

export function Badge({
    tone = 'neutral',
    dot,
    className,
    children,
}: {
    tone?: Tone;
    dot?: boolean;
    className?: string;
    children: ReactNode;
}) {
    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
                tones[tone].chip,
                className,
            )}
        >
            {dot && <span className={cn('size-1.5 rounded-full', tones[tone].dot)} aria-hidden />}
            {children}
        </span>
    );
}

const stateLabel: Record<PostState, { label: string; tone: Tone }> = {
    published: { label: 'Terbit', tone: 'success' },
    scheduled: { label: 'Terjadwal', tone: 'info' },
    draft: { label: 'Draf', tone: 'neutral' },
};

export function StateBadge({ state }: { state: PostState }) {
    const { label, tone } = stateLabel[state] ?? stateLabel.draft;

    return (
        <Badge tone={tone} dot>
            {label}
        </Badge>
    );
}

export function Avatar({
    initials,
    size = 'md',
    className,
}: {
    initials: string;
    size?: 'sm' | 'md' | 'lg';
    className?: string;
}) {
    const sizes = { sm: 'size-7 text-[11px]', md: 'size-9 text-[13px]', lg: 'size-14 text-lg' };

    return (
        <span
            aria-hidden
            className={cn(
                'inline-grid shrink-0 place-items-center rounded-full bg-ink font-medium tracking-wide text-paper select-none',
                sizes[size],
                className,
            )}
        >
            {initials}
        </span>
    );
}

export function Spinner({ className }: { className?: string }) {
    return <Loader2 className={cn('size-4 animate-spin text-muted', className)} aria-label="Memuat" />;
}

export function Skeleton({ className }: { className?: string }) {
    return <div className={cn('animate-pulse rounded-md bg-sunken', className)} aria-hidden />;
}

export function EmptyState({
    icon,
    title,
    description,
    action,
    className,
}: {
    icon?: ReactNode;
    title: string;
    description?: string;
    action?: ReactNode;
    className?: string;
}) {
    return (
        <motion.div
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            className={cn('flex flex-col items-center px-6 py-14 text-center', className)}
        >
            {icon && (
                <div className="mb-4 grid size-12 place-items-center rounded-full bg-sunken text-muted [&>svg]:size-5">
                    {icon}
                </div>
            )}
            <h3 className="display text-xl">{title}</h3>
            {description && <p className="mt-1.5 max-w-sm text-sm leading-relaxed text-muted">{description}</p>}
            {action && <div className="mt-5">{action}</div>}
        </motion.div>
    );
}

export function Card({ className, children }: { className?: string; children: ReactNode }) {
    return <div className={cn('rounded-xl border border-line bg-surface', className)}>{children}</div>;
}

export function CardHeader({
    title,
    description,
    action,
    className,
}: {
    title: ReactNode;
    description?: ReactNode;
    action?: ReactNode;
    className?: string;
}) {
    return (
        <div className={cn('flex items-start justify-between gap-4 border-b border-line px-5 py-4', className)}>
            <div>
                <h2 className="text-[15px] font-semibold text-ink">{title}</h2>
                {description && <p className="mt-0.5 text-[13px] text-muted">{description}</p>}
            </div>
            {action}
        </div>
    );
}
