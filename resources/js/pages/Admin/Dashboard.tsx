import { Link } from '@inertiajs/react';
import { Activity, ArrowRight, BookOpen, FileText, Image as ImageIcon, Plus, ShieldCheck, Users } from 'lucide-react';
import { motion } from 'motion/react';
import type { ReactNode } from 'react';
import { BarChart, CountUp } from '@/components/admin/stats';
import { PageHeader } from '@/components/admin/page-header';
import { ButtonLink } from '@/components/ui/button';
import { Card, CardHeader, EmptyState, StateBadge } from '@/components/ui/feedback';
import { useAuth } from '@/hooks/use-auth';
import AdminLayout from '@/layouts/admin-layout';
import { cn, formatDate, greeting, timeAgo } from '@/lib/utils';
import type { PostState } from '@/types';

interface Row {
    id: number;
    title: string;
    slug: string;
    state: PostState;
    author: string;
    updated_at: string;
    can_edit: boolean;
}

interface Props {
    stats: {
        posts: number;
        published: number;
        scheduled: number;
        drafts: number;
        pages: number | null;
        media: number | null;
        users: number | null;
        categories: number | null;
    };
    recent: Row[];
    chart: { label: string; count: number }[];
    activity: { id: number; action: string; description: string; user: string; created_at: string }[];
}

const tiles: { key: 'posts' | 'published' | 'drafts' | 'scheduled'; label: string; tone: string }[] = [
    { key: 'posts', label: 'Semua tulisan', tone: 'bg-ink' },
    { key: 'published', label: 'Terbit', tone: 'bg-success' },
    { key: 'drafts', label: 'Draf', tone: 'bg-muted' },
    { key: 'scheduled', label: 'Terjadwal', tone: 'bg-info' },
];

function Dashboard({ stats, recent, chart, activity }: Props) {
    const { user, can } = useAuth();
    const firstName = user?.name.split(' ')[0] ?? '';

    const extras = [
        { label: 'Halaman', value: stats.pages, href: '/admin/pages', icon: BookOpen },
        { label: 'Media', value: stats.media, href: '/admin/media', icon: ImageIcon },
        { label: 'Pengguna', value: stats.users, href: '/admin/users', icon: Users },
        { label: 'Kategori', value: stats.categories, href: '/admin/categories', icon: ShieldCheck },
    ].filter((item): item is typeof item & { value: number } => item.value !== null);

    return (
        <>
            <PageHeader
                eyebrow={formatDate(new Date().toISOString())}
                title={`${greeting()}, ${firstName}.`}
                description="Ringkasan isi situs Anda hari ini."
                actions={
                    can('posts.create') && (
                        <ButtonLink href="/admin/posts/create" variant="accent">
                            <Plus className="size-4" /> Tulisan baru
                        </ButtonLink>
                    )
                }
            />

            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4 lg:gap-4">
                {tiles.map((tile, i) => (
                    <motion.div
                        key={tile.key}
                        initial={{ opacity: 0, y: 16 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ delay: i * 0.06, duration: 0.6, ease: [0.16, 1, 0.3, 1] }}
                        className="rounded-xl border border-line bg-surface p-5"
                    >
                        <p className="flex items-center gap-2 text-[13px] font-medium text-muted">
                            <span className={cn('size-2 rounded-full', tile.tone)} aria-hidden />
                            {tile.label}
                        </p>
                        <p className="display mt-3 text-[2.8rem] leading-none tabular-nums">
                            <CountUp value={stats[tile.key]} />
                        </p>
                    </motion.div>
                ))}
            </div>

            {extras.length > 0 && (
                <div className="mt-3 grid grid-cols-2 gap-3 sm:grid-cols-4 lg:gap-4">
                    {extras.map((item) => (
                        <Link
                            key={item.label}
                            href={item.href}
                            className="group flex items-center justify-between rounded-xl border border-line bg-surface px-4 py-3 transition-colors hover:border-line-strong hover:bg-sunken/60"
                        >
                            <span className="flex items-center gap-2.5 text-sm text-ink-soft">
                                <item.icon className="size-4 text-muted" />
                                {item.label}
                            </span>
                            <span className="text-sm font-semibold tabular-nums">{item.value}</span>
                        </Link>
                    ))}
                </div>
            )}

            <div className="mt-8 grid gap-6 lg:grid-cols-5">
                <div className="min-w-0 space-y-6 lg:col-span-3">
                    <Card>
                        <CardHeader title="Tulisan baru per bulan" description="Enam bulan terakhir" />
                        <div className="p-5">
                            <BarChart data={chart} caption="Jumlah tulisan baru per bulan dalam enam bulan terakhir" />
                        </div>
                    </Card>

                    <Card>
                        <CardHeader
                            title="Terakhir diperbarui"
                            action={
                                <Link
                                    href="/admin/posts"
                                    className="group inline-flex items-center gap-1 text-[13px] font-medium text-ink-soft hover:text-accent"
                                >
                                    Semua{' '}
                                    <ArrowRight className="size-3.5 transition-transform group-hover:translate-x-0.5" />
                                </Link>
                            }
                        />
                        {recent.length === 0 ? (
                            <EmptyState
                                icon={<FileText />}
                                title="Belum ada tulisan"
                                description="Mulai dengan menulis yang pertama."
                            />
                        ) : (
                            <ul>
                                {recent.map((post, i) => (
                                    <motion.li
                                        key={post.id}
                                        initial={{ opacity: 0, x: -8 }}
                                        animate={{ opacity: 1, x: 0 }}
                                        transition={{ delay: 0.25 + i * 0.05 }}
                                        className="border-t border-line first:border-t-0"
                                    >
                                        <Link
                                            href={post.can_edit ? `/admin/posts/${post.id}/edit` : `/blog/${post.slug}`}
                                            className="flex items-center justify-between gap-4 px-5 py-3.5 transition-colors hover:bg-sunken/50"
                                        >
                                            <span className="min-w-0">
                                                <span className="block truncate text-sm font-medium text-ink">
                                                    {post.title}
                                                </span>
                                                <span className="block text-xs text-muted">
                                                    {post.author} · {timeAgo(post.updated_at)}
                                                </span>
                                            </span>
                                            <StateBadge state={post.state} />
                                        </Link>
                                    </motion.li>
                                ))}
                            </ul>
                        )}
                    </Card>
                </div>

                <div className="min-w-0 space-y-6 lg:col-span-2">
                    {can('activity.view') && (
                        <Card>
                            <CardHeader
                                title="Aktivitas"
                                action={
                                    <Link
                                        href="/admin/activity"
                                        className="text-[13px] font-medium text-ink-soft hover:text-accent"
                                    >
                                        Lihat log
                                    </Link>
                                }
                            />
                            {activity.length === 0 ? (
                                <EmptyState icon={<Activity />} title="Belum ada aktivitas" />
                            ) : (
                                <ol className="relative px-5 py-4">
                                    <span className="absolute top-6 bottom-6 left-6.75 w-px bg-line" aria-hidden />
                                    {activity.map((entry, i) => (
                                        <motion.li
                                            key={entry.id}
                                            initial={{ opacity: 0, y: 8 }}
                                            animate={{ opacity: 1, y: 0 }}
                                            transition={{ delay: 0.3 + i * 0.05 }}
                                            className="relative flex min-w-0 gap-4 py-2.5"
                                        >
                                            <span
                                                className="relative z-10 mt-1.5 grid size-2.75 shrink-0 place-items-center rounded-full border-2 border-accent bg-surface"
                                                aria-hidden
                                            />
                                            <div className="min-w-0 flex-1">
                                                <p className="text-sm leading-snug text-ink wrap-anywhere">
                                                    {entry.description}
                                                </p>
                                                <p className="mt-0.5 text-xs text-muted wrap-anywhere">
                                                    {entry.user} · {timeAgo(entry.created_at)}
                                                </p>
                                            </div>
                                        </motion.li>
                                    ))}
                                </ol>
                            )}
                        </Card>
                    )}

                    <Card>
                        <CardHeader title="Pintasan" />
                        <div className="grid gap-1.5 p-3">
                            {[
                                { href: '/admin/posts/create', label: 'Tulis tulisan baru', show: can('posts.create') },
                                { href: '/admin/media', label: 'Buka pustaka media', show: can('media.view') },
                                {
                                    href: '/admin/settings',
                                    label: 'Ubah pengaturan situs',
                                    show: can('settings.manage'),
                                },
                                { href: '/admin/profile', label: 'Akun saya', show: true },
                            ]
                                .filter((link) => link.show)
                                .map((link) => (
                                    <Link
                                        key={link.href}
                                        href={link.href}
                                        className="group flex items-center justify-between rounded-lg px-3 py-2.5 text-sm text-ink-soft transition-colors hover:bg-sunken hover:text-ink"
                                    >
                                        {link.label}
                                        <ArrowRight className="size-4 text-muted transition-transform group-hover:translate-x-0.5 group-hover:text-accent" />
                                    </Link>
                                ))}
                        </div>
                    </Card>
                </div>
            </div>
        </>
    );
}

Dashboard.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Dashboard;
