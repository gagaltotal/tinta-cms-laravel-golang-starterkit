import { Link, usePage } from '@inertiajs/react';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { cn } from '@/lib/utils';
import type { Meta } from '@/types';

function pages(current: number, last: number): (number | '…')[] {
    if (last <= 7) {
        return Array.from({ length: last }, (_, i) => i + 1);
    }
    const out: (number | '…')[] = [1];
    const from = Math.max(2, current - 1);
    const to = Math.min(last - 1, current + 1);
    if (from > 2) {
        out.push('…');
    }
    for (let p = from; p <= to; p++) {
        out.push(p);
    }
    if (to < last - 1) {
        out.push('…');
    }
    out.push(last);

    return out;
}

/** Page links that keep the current filters. They are plain links, so they work with the keyboard and open in new tabs. */
export function Pagination({ meta, className }: { meta: Meta; className?: string }) {
    const { url } = usePage();
    if (meta.last_page <= 1) {
        return null;
    }

    const href = (page: number) => {
        const target = new URL(url, 'http://local');
        if (page <= 1) {
            target.searchParams.delete('page');
        } else {
            target.searchParams.set('page', String(page));
        }

        return target.pathname + target.search;
    };

    const item = 'grid h-9 min-w-9 place-items-center rounded-lg px-2 text-sm font-medium transition-colors';

    return (
        <nav aria-label="Halaman" className={cn('flex items-center justify-center gap-1', className)}>
            {meta.current_page > 1 ? (
                <Link
                    href={href(meta.current_page - 1)}
                    className={cn(item, 'text-ink-soft hover:bg-sunken')}
                    aria-label="Sebelumnya"
                >
                    <ChevronLeft className="size-4" />
                </Link>
            ) : (
                <span className={cn(item, 'text-muted/40')} aria-hidden>
                    <ChevronLeft className="size-4" />
                </span>
            )}
            {pages(meta.current_page, meta.last_page).map((p, i) =>
                p === '…' ? (
                    <span key={`gap-${i}`} className={cn(item, 'text-muted')}>
                        …
                    </span>
                ) : (
                    <Link
                        key={p}
                        href={href(p)}
                        aria-current={p === meta.current_page ? 'page' : undefined}
                        className={cn(
                            item,
                            p === meta.current_page ? 'bg-ink text-paper' : 'text-ink-soft hover:bg-sunken',
                        )}
                    >
                        {p}
                    </Link>
                ),
            )}
            {meta.current_page < meta.last_page ? (
                <Link
                    href={href(meta.current_page + 1)}
                    className={cn(item, 'text-ink-soft hover:bg-sunken')}
                    aria-label="Berikutnya"
                >
                    <ChevronRight className="size-4" />
                </Link>
            ) : (
                <span className={cn(item, 'text-muted/40')} aria-hidden>
                    <ChevronRight className="size-4" />
                </span>
            )}
        </nav>
    );
}

/** "Menampilkan 1–15 dari 42". */
export function ResultCount({ meta, noun }: { meta: Meta; noun: string }) {
    if (meta.total === 0) {
        return null;
    }

    return (
        <p className="text-[13px] text-muted">
            Menampilkan {meta.from}–{meta.to} dari {meta.total} {noun}
        </p>
    );
}
