import { Link, router, usePage } from '@inertiajs/react';
import {
    Activity,
    BookOpen,
    ChevronsUpDown,
    ExternalLink,
    FileText,
    Folder,
    Image as ImageIcon,
    LayoutDashboard,
    LogOut,
    Menu as MenuIcon,
    Settings,
    ShieldCheck,
    Tags,
    UserCog,
    Users,
    X,
    type LucideIcon,
} from 'lucide-react';
import { AnimatePresence, LayoutGroup, motion } from 'motion/react';
import { useEffect, useState, type ReactNode } from 'react';
import { Logo } from '@/components/logo';
import { ThemeSwitch, ThemeToggle } from '@/components/theme-toggle';
import { Avatar } from '@/components/ui/feedback';
import { ConfirmDialog, Menu, menuItemClass } from '@/components/ui/overlay';
import { Toaster } from '@/components/ui/toaster';
import { useAuth, useSite } from '@/hooks/use-auth';
import { cn } from '@/lib/utils';

interface NavItem {
    href: string;
    label: string;
    icon: LucideIcon;
    exact?: boolean;
    permission?: string;
}

const groups: { label: string; items: NavItem[] }[] = [
    {
        label: 'Konten',
        items: [
            { href: '/admin', label: 'Dasbor', icon: LayoutDashboard, exact: true },
            { href: '/admin/posts', label: 'Tulisan', icon: FileText },
            { href: '/admin/categories', label: 'Kategori', icon: Folder, permission: 'categories.manage' },
            { href: '/admin/tags', label: 'Tag', icon: Tags, permission: 'tags.manage' },
            { href: '/admin/pages', label: 'Halaman', icon: BookOpen, permission: 'pages.manage' },
            { href: '/admin/media', label: 'Media', icon: ImageIcon, permission: 'media.view' },
        ],
    },
    {
        label: 'Sistem',
        items: [
            { href: '/admin/users', label: 'Pengguna', icon: Users, permission: 'users.view' },
            { href: '/admin/roles', label: 'Peran & akses', icon: ShieldCheck, permission: 'roles.manage' },
            { href: '/admin/settings', label: 'Pengaturan', icon: Settings, permission: 'settings.manage' },
            { href: '/admin/activity', label: 'Log aktivitas', icon: Activity, permission: 'activity.view' },
        ],
    },
];

function Sidebar({ path, id, onNavigate }: { path: string; id: string; onNavigate?: () => void }) {
    const site = useSite();
    const { can } = useAuth();

    return (
        <div className="flex h-full flex-col">
            <div className="flex h-16 shrink-0 items-center px-5">
                <Link href="/admin" onClick={onNavigate} aria-label="Dasbor">
                    <Logo name={site.name} src={site.logo_url} />
                </Link>
                <span className="eyebrow ml-2 rounded bg-sunken px-1.5 py-0.5 text-[10px]!">admin</span>
            </div>

            <LayoutGroup id={id}>
                <nav aria-label="Admin" className="flex-1 space-y-6 overflow-y-auto px-3 py-4">
                    {groups.map((group) => {
                        const items = group.items.filter((item) => !item.permission || can(item.permission));
                        if (items.length === 0) {
                            return null;
                        }

                        return (
                            <div key={group.label}>
                                <p className="eyebrow mb-2 px-3">{group.label}</p>
                                <ul className="space-y-0.5">
                                    {items.map((item) => {
                                        const active = item.exact
                                            ? path === item.href
                                            : path === item.href || path.startsWith(`${item.href}/`);
                                        const Icon = item.icon;

                                        return (
                                            <li key={item.href}>
                                                <Link
                                                    href={item.href}
                                                    onClick={onNavigate}
                                                    aria-current={active ? 'page' : undefined}
                                                    className={cn(
                                                        'group relative flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors',
                                                        active ? 'text-ink' : 'text-muted hover:text-ink',
                                                    )}
                                                >
                                                    {active && (
                                                        <motion.span
                                                            layoutId="admin-nav-active"
                                                            transition={{ type: 'spring', stiffness: 460, damping: 36 }}
                                                            className="absolute inset-0 rounded-lg bg-sunken"
                                                        >
                                                            <span className="absolute top-2 bottom-2 left-0 w-0.75 rounded-full bg-accent" />
                                                        </motion.span>
                                                    )}
                                                    <Icon
                                                        className={cn(
                                                            'relative size-4.25 transition-colors',
                                                            active ? 'text-accent' : 'text-muted group-hover:text-ink',
                                                        )}
                                                    />
                                                    <span className="relative">{item.label}</span>
                                                </Link>
                                            </li>
                                        );
                                    })}
                                </ul>
                            </div>
                        );
                    })}
                </nav>
            </LayoutGroup>

            <div className="shrink-0 border-t border-line p-3">
                <a
                    href="/"
                    target="_blank"
                    rel="noopener"
                    className="flex items-center gap-2 rounded-lg px-3 py-2 text-[13px] text-muted transition-colors hover:bg-sunken hover:text-ink"
                >
                    <ExternalLink className="size-3.5" /> Lihat situs
                </a>
            </div>
        </div>
    );
}

export default function AdminLayout({ children }: { children: ReactNode }) {
    const { url } = usePage();
    const path = url.split('?')[0];
    const site = useSite();
    const { user } = useAuth();
    const [drawer, setDrawer] = useState(false);
    const [loggingOut, setLoggingOut] = useState(false);

    useEffect(() => setDrawer(false), [path]);
    useEffect(() => {
        if (!drawer) {
            return;
        }
        const onKey = (event: KeyboardEvent) => event.key === 'Escape' && setDrawer(false);
        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, [drawer]);

    return (
        <div className="flex min-h-dvh flex-col bg-paper">
            <a
                href="#isi"
                className="sr-only z-70 rounded-lg bg-ink px-4 py-2 text-sm text-paper focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
            >
                Lewati ke konten
            </a>

            <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 border-r border-line bg-surface lg:block">
                <Sidebar path={path} id="desktop" />
            </aside>

            <AnimatePresence>
                {drawer && (
                    <>
                        <motion.div
                            key="scrim"
                            initial={{ opacity: 0 }}
                            animate={{ opacity: 1 }}
                            exit={{ opacity: 0 }}
                            onClick={() => setDrawer(false)}
                            className="fixed inset-0 z-40 bg-ink/45 backdrop-blur-[2px] lg:hidden"
                        />
                        <motion.aside
                            key="drawer"
                            initial={{ x: '-100%' }}
                            animate={{ x: 0 }}
                            exit={{ x: '-100%' }}
                            transition={{ type: 'spring', stiffness: 380, damping: 40 }}
                            className="fixed inset-y-0 left-0 z-50 w-72 border-r border-line bg-surface shadow-card lg:hidden"
                        >
                            <button
                                type="button"
                                onClick={() => setDrawer(false)}
                                aria-label="Tutup menu"
                                className="absolute top-3.5 right-3 grid size-9 place-items-center rounded-lg text-muted hover:bg-sunken"
                            >
                                <X className="size-4" />
                            </button>
                            <Sidebar path={path} id="mobile" onNavigate={() => setDrawer(false)} />
                        </motion.aside>
                    </>
                )}
            </AnimatePresence>

            <div className="flex min-h-dvh min-w-0 flex-1 flex-col lg:pl-64">
                <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-4 border-b border-line bg-paper/85 px-4 backdrop-blur-md sm:px-8">
                    <button
                        type="button"
                        onClick={() => setDrawer(true)}
                        aria-label="Buka menu"
                        className="grid size-9 place-items-center rounded-lg text-ink-soft hover:bg-sunken lg:hidden"
                    >
                        <MenuIcon className="size-5" />
                    </button>
                    <div className="hidden lg:block" />

                    <div className="flex items-center gap-1.5">
                        <ThemeToggle />
                        <Menu
                            label="Menu akun"
                            trigger={
                                <span className="flex items-center gap-2.5 rounded-lg py-1 pr-2 pl-1 transition-colors hover:bg-sunken">
                                    <Avatar initials={user?.initials ?? '?'} size="sm" />
                                    <span className="hidden text-left leading-tight sm:block">
                                        <span className="block text-[13px] font-medium text-ink">{user?.name}</span>
                                        <span className="block text-[11px] text-muted">
                                            {user?.roles.join(', ') || 'Pengguna'}
                                        </span>
                                    </span>
                                    <ChevronsUpDown className="size-3.5 text-muted" />
                                </span>
                            }
                        >
                            <div className="px-3 pt-2 pb-2.5">
                                <p className="truncate text-sm font-medium text-ink">{user?.name}</p>
                                <p className="truncate text-xs text-muted">{user?.email}</p>
                            </div>
                            <div className="my-1 h-px bg-line" />
                            <Link href="/admin/profile" className={menuItemClass}>
                                <UserCog /> Akun saya
                            </Link>
                            <a href="/" target="_blank" rel="noopener" className={menuItemClass}>
                                <ExternalLink /> Lihat situs
                            </a>
                            <div className="my-1 h-px bg-line" />
                            <div className="flex items-center justify-between px-3 py-1.5">
                                <span className="text-xs text-muted">Tema</span>
                                <ThemeSwitch />
                            </div>
                            <div className="my-1 h-px bg-line" />
                            <button
                                type="button"
                                onClick={() => setLoggingOut(true)}
                                className={cn(menuItemClass, 'text-danger [&>svg]:text-danger')}
                            >
                                <LogOut /> Keluar
                            </button>
                        </Menu>
                    </div>
                </header>

                <motion.main
                    id="isi"
                    key={path}
                    initial={{ opacity: 0, y: 10 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.4, ease: [0.16, 1, 0.3, 1] }}
                    className="mx-auto w-full max-w-295 min-w-0 flex-1 px-4 py-8 sm:px-8 sm:py-10"
                >
                    {children}
                </motion.main>

                <footer className="mt-auto border-t border-line px-4 py-6 sm:px-8">
                    <p className="text-center text-[13px] leading-relaxed text-muted">
                        © {new Date().getFullYear()} {site.name}. Hak cipta dilindungi. - Gagaltotal666
                    </p>
                </footer>
            </div>
            <Toaster />

            <ConfirmDialog
                open={loggingOut}
                onClose={() => setLoggingOut(false)}
                onConfirm={() => router.post('/logout')}
                title="Keluar aplikasi?"
                confirmLabel="Ya, keluar"
                description="Apakah kamu yakin ingin keluar aplikasi?"
            />
        </div>
    );
}
