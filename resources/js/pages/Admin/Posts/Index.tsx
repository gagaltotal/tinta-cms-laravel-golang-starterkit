import { Link, router } from '@inertiajs/react';
import { Eye, FileText, Pencil, Plus, Star, Trash2 } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { SearchBox, SortLink, Table, TableCard, td, th, row } from '@/components/admin/data';
import { ButtonLink } from '@/components/ui/button';
import { EmptyState, StateBadge } from '@/components/ui/feedback';
import { Select } from '@/components/ui/form';
import { ConfirmDialog } from '@/components/ui/overlay';
import { Pagination, ResultCount } from '@/components/ui/pagination';
import { useAuth } from '@/hooks/use-auth';
import { useListFilters } from '@/hooks/use-list-filters';
import AdminLayout from '@/layouts/admin-layout';
import { cn, formatDate, timeAgo } from '@/lib/utils';
import type { Option, Paged, PostState } from '@/types';

interface Row {
    id: number;
    title: string;
    slug: string;
    state: PostState;
    author: string;
    category: string | null;
    featured: boolean;
    published_at: string | null;
    updated_at: string;
    can_edit: boolean;
    can_delete: boolean;
}

interface Props {
    posts: Paged<Row>;
    filters: { q: string; status: string; category: string; sort: string; dir: string };
    counts: { all: number; published: number; scheduled: number; draft: number };
    categories: Option[];
}

const tabs: { key: string; label: string; count: keyof Props['counts'] }[] = [
    { key: '', label: 'Semua', count: 'all' },
    { key: 'published', label: 'Terbit', count: 'published' },
    { key: 'scheduled', label: 'Terjadwal', count: 'scheduled' },
    { key: 'draft', label: 'Draf', count: 'draft' },
];

function Index({ posts, filters, counts, categories }: Props) {
    const { can } = useAuth();
    const { values, set } = useListFilters({ q: filters.q, category: filters.category });
    const [target, setTarget] = useState<Row | null>(null);
    const [deleting, setDeleting] = useState(false);

    const tabHref = (status: string) => {
        const url = new URL(window.location.href);
        if (status) {
            url.searchParams.set('status', status);
        } else {
            url.searchParams.delete('status');
        }
        url.searchParams.delete('page');

        return url.pathname + url.search;
    };

    const remove = () => {
        if (!target) {
            return;
        }
        router.delete(`/admin/posts/${target.id}`, {
            preserveScroll: true,
            onStart: () => setDeleting(true),
            onFinish: () => {
                setDeleting(false);
                setTarget(null);
            },
        });
    };

    return (
        <>
            <PageHeader
                title="Tulisan"
                description="Tulis, jadwalkan, dan kelola semua tulisan."
                actions={
                    can('posts.create') && (
                        <ButtonLink href="/admin/posts/create" variant="accent">
                            <Plus className="size-4" /> Tulisan baru
                        </ButtonLink>
                    )
                }
            />

            <nav aria-label="Status" className="mb-5 flex flex-wrap gap-1 border-b border-line">
                {tabs.map((tab) => {
                    const active = filters.status === tab.key;

                    return (
                        <Link
                            key={tab.key}
                            href={tabHref(tab.key)}
                            preserveScroll
                            aria-current={active ? 'page' : undefined}
                            className={cn(
                                '-mb-px inline-flex items-center gap-2 border-b-2 px-3.5 pt-2 pb-3 text-sm font-medium transition-colors',
                                active ? 'border-accent text-ink' : 'border-transparent text-muted hover:text-ink',
                            )}
                        >
                            {tab.label}
                            <span className="rounded-full bg-sunken px-1.5 py-px font-mono text-[11px] text-muted">
                                {counts[tab.count]}
                            </span>
                        </Link>
                    );
                })}
            </nav>

            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center">
                <SearchBox
                    value={values.q}
                    onChange={(v) => set('q', v)}
                    placeholder="Cari judul atau slug…"
                    label="Cari tulisan"
                />
                <div className="w-full sm:w-52">
                    <Select
                        value={values.category}
                        onChange={(e) => set('category', e.target.value, { instant: true })}
                        aria-label="Filter kategori"
                    >
                        <option value="">Semua kategori</option>
                        {categories.map((c) => (
                            <option key={c.id} value={c.id}>
                                {c.name}
                            </option>
                        ))}
                    </Select>
                </div>
            </div>

            <TableCard>
                {posts.data.length === 0 ? (
                    <EmptyState
                        icon={<FileText />}
                        title={
                            filters.q || filters.status || filters.category
                                ? 'Tidak ada yang cocok'
                                : 'Belum ada tulisan'
                        }
                        description={
                            filters.q || filters.status || filters.category
                                ? 'Ubah atau hapus filter untuk melihat lainnya.'
                                : 'Tulisan yang Anda buat akan muncul di sini.'
                        }
                        action={
                            can('posts.create') && (
                                <ButtonLink href="/admin/posts/create" variant="accent">
                                    Tulis sekarang
                                </ButtonLink>
                            )
                        }
                    />
                ) : (
                    <Table className="min-w-0 sm:min-w-150">
                        <thead>
                            <tr>
                                <th className={th}>
                                    <SortLink column="title" label="Judul" sort={filters.sort} dir={filters.dir} />
                                </th>
                                <th className={cn(th, 'hidden lg:table-cell')}>Penulis</th>
                                <th className={cn(th, 'hidden md:table-cell')}>Kategori</th>
                                <th className={cn(th, 'hidden sm:table-cell')}>
                                    <SortLink column="status" label="Status" sort={filters.sort} dir={filters.dir} />
                                </th>
                                <th className={cn(th, 'hidden sm:table-cell')}>
                                    <SortLink
                                        column="updated"
                                        label="Diperbarui"
                                        sort={filters.sort}
                                        dir={filters.dir}
                                    />
                                </th>
                                <th className={th}>
                                    <span className="sr-only">Aksi</span>
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {posts.data.map((post) => (
                                <tr key={post.id} className={row}>
                                    <td className={cn(td, 'max-w-56 sm:max-w-88')}>
                                        <div className="flex items-center gap-2">
                                            {post.featured && (
                                                <Star
                                                    className="size-3.5 shrink-0 fill-warning text-warning"
                                                    aria-label="Pilihan"
                                                />
                                            )}
                                            {post.can_edit ? (
                                                <Link
                                                    href={`/admin/posts/${post.id}/edit`}
                                                    className="truncate font-medium text-ink hover:text-accent"
                                                >
                                                    {post.title}
                                                </Link>
                                            ) : (
                                                <span className="truncate font-medium text-ink">{post.title}</span>
                                            )}
                                        </div>
                                        <p className="mt-0.5 truncate font-mono text-xs text-muted">
                                            /blog/{post.slug}
                                        </p>
                                        <div className="mt-2 sm:hidden">
                                            <StateBadge state={post.state} />
                                        </div>
                                    </td>
                                    <td className={cn(td, 'hidden text-ink-soft lg:table-cell')}>{post.author}</td>
                                    <td className={cn(td, 'hidden text-ink-soft md:table-cell')}>
                                        {post.category ?? <span className="text-muted">—</span>}
                                    </td>
                                    <td className={cn(td, 'hidden sm:table-cell')}>
                                        <StateBadge state={post.state} />
                                        {post.state === 'scheduled' && post.published_at && (
                                            <p className="mt-1 text-xs text-muted">
                                                {formatDate(post.published_at, 'datetime')}
                                            </p>
                                        )}
                                    </td>
                                    <td
                                        className={cn(td, 'hidden text-muted sm:table-cell')}
                                        title={formatDate(post.updated_at, 'datetime')}
                                    >
                                        {timeAgo(post.updated_at)}
                                    </td>
                                    <td className={cn(td, 'text-right')}>
                                        <div className="flex justify-end gap-0.5">
                                            <Link
                                                href={`/blog/${post.slug}`}
                                                aria-label={`Lihat ${post.title}`}
                                                title="Lihat"
                                                className="grid size-8 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
                                            >
                                                <Eye className="size-4" />
                                            </Link>
                                            {post.can_edit && (
                                                <Link
                                                    href={`/admin/posts/${post.id}/edit`}
                                                    aria-label={`Edit ${post.title}`}
                                                    title="Edit"
                                                    className="grid size-8 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
                                                >
                                                    <Pencil className="size-4" />
                                                </Link>
                                            )}
                                            {post.can_delete && (
                                                <button
                                                    type="button"
                                                    onClick={() => setTarget(post)}
                                                    aria-label={`Hapus ${post.title}`}
                                                    title="Hapus"
                                                    className="grid size-8 place-items-center rounded-md text-muted transition-colors hover:bg-danger-soft hover:text-danger"
                                                >
                                                    <Trash2 className="size-4" />
                                                </button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
            </TableCard>

            <div className="mt-5 flex flex-col items-center justify-between gap-4 sm:flex-row">
                <ResultCount meta={posts.meta} noun="tulisan" />
                <Pagination meta={posts.meta} className="sm:justify-end" />
            </div>

            <ConfirmDialog
                open={target !== null}
                onClose={() => setTarget(null)}
                onConfirm={remove}
                loading={deleting}
                title="Hapus tulisan?"
                confirmLabel="Hapus tulisan"
                description={
                    <>
                        Tulisan <strong className="text-ink">“{target?.title}”</strong> akan dihapus permanen. Tindakan
                        ini tidak dapat dibatalkan.
                    </>
                }
            />
        </>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Index;
