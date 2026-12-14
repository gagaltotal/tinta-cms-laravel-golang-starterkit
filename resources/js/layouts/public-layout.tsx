import { Link, router, usePage } from '@inertiajs/react';
import { LayoutDashboard, LogIn, LogOut, Menu, Rss, Search, X } from 'lucide-react';
import { AnimatePresence, LayoutGroup, motion, useMotionValueEvent, useScroll } from 'motion/react';
import { useEffect, useState, type ReactNode } from 'react';
import { Logo } from '@/components/logo';
import { ThemeSwitch, ThemeToggle } from '@/components/theme-toggle';
import { ButtonLink } from '@/components/ui/button';
import { Toaster } from '@/components/ui/toaster';
import { useAuth, useSite } from '@/hooks/use-auth';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types';

const links = [
    { href: '/', label: 'Beranda' },
    { href: '/blog', label: 'Blog' },
];

function isActive(path: string, href: string): boolean {
    return href === '/' ? path === '/' : path === href || path.startsWith(`${href}/`);
}

export default function PublicLayout({ children }: { children: ReactNode }) {
    const { url, props } = usePage<SharedProps>();
    const path = url.split('?')[0];
    const site = useSite();
    const { user, can } = useAuth();
    const [open, setOpen] = useState(false);
    const [scrolled, setScrolled] = useState(false);
    const { scrollY } = useScroll();

    useMotionValueEvent(scrollY, 'change', (value) => setScrolled(value > 12));
    useEffect(() => setOpen(false), [path]);

    return (
        <div className="flex min-h-dvh flex-col">
            <a
                href="#isi"
                className="sr-only z-70 rounded-lg bg-ink px-4 py-2 text-sm text-paper focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
            >
                Lewati ke konten
            </a>

            <header
                className={cn(
                    'sticky top-0 z-40 border-b transition-[background-color,border-color,backdrop-filter] duration-300',
                    scrolled || open ? 'border-line bg-paper/85 backdrop-blur-md' : 'border-transparent bg-paper/0',
                )}
            >
                <div className="mx-auto flex h-17 max-w-295 items-center justify-between gap-6 px-5 sm:px-8">
                    <Link href="/" aria-label={`${site.name}, ke beranda`} className="shrink-0">
                        <Logo name={site.name} src={site.logo_url} />
                    </Link>

                    <LayoutGroup id="public-nav">
                        <nav aria-label="Utama" className="hidden items-center gap-1 md:flex">
                            {links.map((link) => {
                                const active = isActive(path, link.href);

                                return (
                                    <Link
                                        key={link.href}
                                        href={link.href}
                                        aria-current={active ? 'page' : undefined}
                                        className={cn(
                                            'relative rounded-lg px-3.5 py-2 text-sm font-medium transition-colors',
                                            active ? 'text-ink' : 'text-muted hover:text-ink',
                                        )}
                                    >
                                        {link.label}
                                        {active && (
                                            <motion.span
                                                layoutId="public-nav-dot"
                                                transition={{ type: 'spring', stiffness: 500, damping: 34 }}
                                                className="absolute bottom-0.5 left-1/2 size-1 -translate-x-1/2 rounded-full bg-accent"
                                            />
                                        )}
                                    </Link>
                                );
                            })}
                        </nav>
                    </LayoutGroup>

                    <div className="flex items-center gap-1.5">
                        <Link
                            href="/blog#cari"
                            aria-label="Cari tulisan"
                            className="grid size-9 place-items-center rounded-lg text-ink-soft transition-colors hover:bg-sunken hover:text-ink"
                        >
                            <Search className="size-4.5" />
                        </Link>
                        <ThemeToggle />
                        <div className="ml-1 hidden items-center gap-2 md:flex">
                            {user ? (
                                can('admin.access') ? (
                                    <ButtonLink href="/admin" size="sm" variant="primary">
                                        <LayoutDashboard className="size-3.5" />
                                        Dasbor
                                    </ButtonLink>
                                ) : (
                                    <button
                                        type="button"
                                        onClick={() => router.post('/logout')}
                                        className="inline-flex h-8 items-center gap-1.5 rounded-lg px-3 text-[13px] font-medium text-ink-soft transition-colors hover:bg-sunken"
                                    >
                                        <LogOut className="size-3.5" />
                                        Keluar
                                    </button>
                                )
                            ) : (
                                <>
                                    <ButtonLink href="/login" size="sm" variant="ghost">
                                        Masuk
                                    </ButtonLink>
                                    {site.allow_registration && (
                                        <ButtonLink href="/register" size="sm" variant="primary">
                                            Daftar
                                        </ButtonLink>
                                    )}
                                </>
                            )}
                        </div>
                        <button
                            type="button"
                            onClick={() => setOpen((v) => !v)}
                            aria-expanded={open}
                            aria-controls="menu-mobile"
                            aria-label={open ? 'Tutup menu' : 'Buka menu'}
                            className="grid size-9 place-items-center rounded-lg text-ink-soft transition-colors hover:bg-sunken md:hidden"
                        >
                            {open ? <X className="size-5" /> : <Menu className="size-5" />}
                        </button>
                    </div>
                </div>

                <AnimatePresence>
                    {open && (
                        <motion.nav
                            id="menu-mobile"
                            aria-label="Menu seluler"
                            initial={{ height: 0, opacity: 0 }}
                            animate={{ height: 'auto', opacity: 1 }}
                            exit={{ height: 0, opacity: 0 }}
                            transition={{ duration: 0.3, ease: [0.16, 1, 0.3, 1] }}
                            className="overflow-hidden border-t border-line md:hidden"
                        >
                            <div className="flex flex-col gap-1 px-5 py-4">
                                {links.map((link) => (
                                    <Link
                                        key={link.href}
                                        href={link.href}
                                        className={cn(
                                            'rounded-lg px-3 py-3 text-lg font-medium',
                                            isActive(path, link.href) ? 'bg-sunken text-ink' : 'text-ink-soft',
                                        )}
                                    >
                                        {link.label}
                                    </Link>
                                ))}
                                <div className="mt-2 flex gap-2 border-t border-line pt-4">
                                    {user ? (
                                        can('admin.access') ? (
                                            <ButtonLink href="/admin" variant="primary" className="flex-1">
                                                Dasbor
                                            </ButtonLink>
                                        ) : (
                                            <button
                                                type="button"
                                                onClick={() => router.post('/logout')}
                                                className="inline-flex h-10 flex-1 items-center justify-center gap-2 rounded-lg border border-line-strong text-sm font-medium"
                                            >
                                                <LogOut className="size-4" /> Keluar
                                            </button>
                                        )
                                    ) : (
                                        <>
                                            <ButtonLink href="/login" variant="secondary" className="flex-1">
                                                <LogIn className="size-4" /> Masuk
                                            </ButtonLink>
                                            {site.allow_registration && (
                                                <ButtonLink href="/register" variant="primary" className="flex-1">
                                                    Daftar
                                                </ButtonLink>
                                            )}
                                        </>
                                    )}
                                </div>
                            </div>
                        </motion.nav>
                    )}
                </AnimatePresence>
            </header>

            <motion.main
                id="isi"
                key={path}
                initial={{ opacity: 0, y: 12 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.55, ease: [0.16, 1, 0.3, 1] }}
                className="flex-1"
            >
                {children}
            </motion.main>

            <footer className="mt-24 border-t border-line">
                <div className="mx-auto grid max-w-295 gap-12 px-5 py-14 sm:px-8 md:grid-cols-[1.6fr_1fr_1fr_1fr]">
                    <div>
                        <Logo name={site.name} src={site.logo_url} />
                        <p className="display mt-5 max-w-xs text-[1.35rem] text-balance text-ink-soft italic">
                            {site.tagline}
                        </p>
                        <p className="mt-3 max-w-sm text-sm leading-relaxed text-muted">{site.description}</p>
                    </div>
                    <FooterColumn title="Jelajahi">
                        <FooterLink href="/">Beranda</FooterLink>
                        <FooterLink href="/blog">Semua tulisan</FooterLink>
                        <li>
                            <a
                                href="/feed.xml"
                                className="inline-flex items-center gap-1.5 text-sm text-ink-soft transition-colors hover:text-accent"
                            >
                                <Rss className="size-3.5" /> Umpan RSS
                            </a>
                        </li>
                    </FooterColumn>
                    <FooterColumn title="Halaman">
                        {(props.footerPages ?? []).length === 0 && (
                            <li className="text-sm text-muted">Belum ada halaman.</li>
                        )}
                        {(props.footerPages ?? []).map((page) => (
                            <FooterLink key={page.slug} href={`/p/${page.slug}`}>
                                {page.title}
                            </FooterLink>
                        ))}
                    </FooterColumn>
                    <FooterColumn title="Akun">
                        {user ? (
                            <>
                                {can('admin.access') && <FooterLink href="/admin">Dasbor admin</FooterLink>}
                                <li>
                                    <button
                                        type="button"
                                        onClick={() => router.post('/logout')}
                                        className="text-sm text-ink-soft transition-colors hover:text-accent"
                                    >
                                        Keluar
                                    </button>
                                </li>
                            </>
                        ) : (
                            <>
                                <FooterLink href="/login">Masuk</FooterLink>
                                {site.allow_registration && <FooterLink href="/register">Daftar</FooterLink>}
                            </>
                        )}
                    </FooterColumn>
                </div>
                <div className="border-t border-line">
                    <div className="mx-auto flex max-w-295 flex-col items-start justify-between gap-4 px-5 py-6 text-[13px] text-muted sm:flex-row sm:items-center sm:px-8">
                        <p>
                            © {new Date().getFullYear()} {site.name}. {site.footer_text}
                        </p>
                        <ThemeSwitch />
                    </div>
                </div>
            </footer>

            <Toaster />
        </div>
    );
}

function FooterColumn({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div>
            <h2 className="eyebrow">{title}</h2>
            <ul className="mt-4 space-y-2.5">{children}</ul>
        </div>
    );
}

function FooterLink({ href, children }: { href: string; children: ReactNode }) {
    return (
        <li>
            <Link href={href} className="text-sm text-ink-soft transition-colors hover:text-accent">
                {children}
            </Link>
        </li>
    );
}
