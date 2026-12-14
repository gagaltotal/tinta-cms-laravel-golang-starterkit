import { Link, usePage } from '@inertiajs/react';
import { ArrowDown, ArrowUp, ChevronsUpDown, Search, X } from 'lucide-react';
import type { ReactNode } from 'react';
import { Input } from '@/components/ui/form';
import { cn } from '@/lib/utils';

/** A search box that sits above a list. */
export function SearchBox({
    value,
    onChange,
    placeholder = 'Cari…',
    label = 'Cari',
    className,
}: {
    value: string;
    onChange: (value: string) => void;
    placeholder?: string;
    label?: string;
    className?: string;
}) {
    return (
        <div className={cn('relative w-full sm:max-w-xs', className)}>
            <Search
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
                aria-hidden
            />
            <Input
                type="search"
                value={value}
                onChange={(event) => onChange(event.target.value)}
                placeholder={placeholder}
                aria-label={label}
                maxLength={80}
                className="pr-9 pl-9"
            />
            {value && (
                <button
                    type="button"
                    onClick={() => onChange('')}
                    aria-label="Hapus pencarian"
                    className="absolute top-1/2 right-1.5 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink"
                >
                    <X className="size-3.5" />
                </button>
            )}
        </div>
    );
}

/** A column heading that sorts the list when clicked. */
export function SortLink({ column, label, sort, dir }: { column: string; label: string; sort: string; dir: string }) {
    const { url } = usePage();
    const active = sort === column;
    const next = active && dir === 'asc' ? 'desc' : 'asc';

    const target = new URL(url, 'http://local');
    target.searchParams.set('sort', column);
    target.searchParams.set('dir', next);
    target.searchParams.delete('page');

    const Icon = !active ? ChevronsUpDown : dir === 'asc' ? ArrowUp : ArrowDown;

    return (
        <Link
            href={target.pathname + target.search}
            preserveScroll
            aria-label={`Urutkan menurut ${label}`}
            className={cn('inline-flex items-center gap-1 transition-colors hover:text-ink', active && 'text-ink')}
        >
            {label}
            <Icon className={cn('size-3', !active && 'opacity-50')} aria-hidden />
        </Link>
    );
}

export function TableCard({ children, className }: { children: ReactNode; className?: string }) {
    return <div className={cn('overflow-hidden rounded-xl border border-line bg-surface', className)}>{children}</div>;
}

export const th =
    'whitespace-nowrap px-4 py-3 text-left text-[11.5px] font-semibold tracking-wider text-muted uppercase';
export const td = 'px-4 py-3.5 align-middle text-sm';
export const row = 'border-t border-line transition-colors hover:bg-sunken/50';

export function Table({ children, className }: { children: ReactNode; className?: string }) {
    return (
        <div className="scroll-x relative min-w-0 max-w-full overscroll-x-contain">
            <table className={cn('w-full border-collapse', className ?? 'min-w-140')}>{children}</table>
        </div>
    );
}
