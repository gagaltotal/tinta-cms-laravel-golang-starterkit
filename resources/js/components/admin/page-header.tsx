import type { ReactNode } from 'react';

/** The title row at the top of an admin page. */
export function PageHeader({
    eyebrow,
    title,
    description,
    actions,
}: {
    eyebrow?: string;
    title: string;
    description?: ReactNode;
    actions?: ReactNode;
}) {
    return (
        <div className="mb-8 flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
            <div className="min-w-0">
                {eyebrow && <p className="eyebrow mb-2 text-accent">{eyebrow}</p>}
                <h1 className="display text-[2.25rem] text-balance">{title}</h1>
                {description && <p className="mt-2 max-w-xl text-[15px] leading-relaxed text-muted">{description}</p>}
            </div>
            {actions && <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>}
        </div>
    );
}
