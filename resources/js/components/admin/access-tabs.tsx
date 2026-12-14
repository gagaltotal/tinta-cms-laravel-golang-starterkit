import { Link } from '@inertiajs/react';
import { cn } from '@/lib/utils';

const tabs = [
    { href: '/admin/roles', label: 'Peran' },
    { href: '/admin/roles/permissions', label: 'Hak akses' },
] as const;

/** Switches between the roles list and the permission list, which share one menu. */
export function AccessTabs({ current }: { current: 'roles' | 'permissions' }) {
    const active = current === 'roles' ? tabs[0] : tabs[1];

    return (
        <nav aria-label="Peran dan hak akses" className="mb-5 flex gap-1 overflow-x-auto border-b border-line">
            {tabs.map((tab) => (
                <Link
                    key={tab.href}
                    href={tab.href}
                    aria-current={tab.href === active.href ? 'page' : undefined}
                    className={cn(
                        '-mb-px shrink-0 border-b-2 px-3.5 pt-2 pb-3 text-sm font-medium transition-colors',
                        tab.href === active.href
                            ? 'border-accent text-ink'
                            : 'border-transparent text-muted hover:text-ink',
                    )}
                >
                    {tab.label}
                </Link>
            ))}
        </nav>
    );
}
