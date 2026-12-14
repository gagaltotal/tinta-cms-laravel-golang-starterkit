import { Link, router } from '@inertiajs/react';
import { BookOpen, Eye, Pencil, Plus, Trash2 } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { Table, TableCard, td, th, row } from '@/components/admin/data';
import { ButtonLink } from '@/components/ui/button';
import { Badge, EmptyState } from '@/components/ui/feedback';
import { ConfirmDialog } from '@/components/ui/overlay';
import AdminLayout from '@/layouts/admin-layout';
import { timeAgo } from '@/lib/utils';

interface Row {
    id: number;
    title: string;
    slug: string;
    status: 'draft' | 'published';
    author: string;
    updated_at: string;
}

function Index({ pages }: { pages: Row[] }) {
    const [target, setTarget] = useState<Row | null>(null);
    const [busy, setBusy] = useState(false);

    return (
        <>
            <PageHeader
                title="Halaman"
                description="Halaman statis seperti Tentang atau Privasi. Halaman yang terbit tampil di footer situs."
                actions={
                    <ButtonLink href="/admin/pages/create" variant="accent">
                        <Plus className="size-4" /> Halaman baru
                    </ButtonLink>
                }
            />
            <TableCard>
                {pages.length === 0 ? (
                    <EmptyState
                        icon={<BookOpen />}
                        title="Belum ada halaman"
                        description="Buat halaman pertama, misalnya “Tentang”."
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <th className={th}>Judul</th>
                                <th className={th}>Status</th>
                                <th className={th}>Penulis</th>
                                <th className={th}>Diperbarui</th>
                                <th className={th}>
                                    <span className="sr-only">Aksi</span>
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {pages.map((page) => (
                                <tr key={page.id} className={row}>
                                    <td className={td}>
                                        <Link
                                            href={`/admin/pages/${page.id}/edit`}
                                            className="font-medium text-ink hover:text-accent"
                                        >
                                            {page.title}
                                        </Link>
                                        <p className="mt-0.5 font-mono text-xs text-muted">/p/{page.slug}</p>
                                    </td>
                                    <td className={td}>
                                        <Badge tone={page.status === 'published' ? 'success' : 'neutral'} dot>
                                            {page.status === 'published' ? 'Terbit' : 'Draf'}
                                        </Badge>
                                    </td>
                                    <td className={`${td} text-ink-soft`}>{page.author}</td>
                                    <td className={`${td} text-muted`}>{timeAgo(page.updated_at)}</td>
                                    <td className={`${td} text-right`}>
                                        <div className="flex justify-end gap-0.5">
                                            <Link
                                                href={`/p/${page.slug}`}
                                                aria-label={`Lihat ${page.title}`}
                                                className="grid size-8 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink"
                                            >
                                                <Eye className="size-4" />
                                            </Link>
                                            <Link
                                                href={`/admin/pages/${page.id}/edit`}
                                                aria-label={`Edit ${page.title}`}
                                                className="grid size-8 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink"
                                            >
                                                <Pencil className="size-4" />
                                            </Link>
                                            <button
                                                type="button"
                                                onClick={() => setTarget(page)}
                                                aria-label={`Hapus ${page.title}`}
                                                className="grid size-8 place-items-center rounded-md text-muted hover:bg-danger-soft hover:text-danger"
                                            >
                                                <Trash2 className="size-4" />
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
            </TableCard>

            <ConfirmDialog
                open={target !== null}
                onClose={() => setTarget(null)}
                loading={busy}
                title="Hapus halaman?"
                confirmLabel="Hapus halaman"
                description={
                    <>
                        Halaman <strong className="text-ink">“{target?.title}”</strong> akan dihapus permanen.
                    </>
                }
                onConfirm={() => {
                    if (!target) {
                        return;
                    }
                    router.delete(`/admin/pages/${target.id}`, {
                        onStart: () => setBusy(true),
                        onFinish: () => {
                            setBusy(false);
                            setTarget(null);
                        },
                    });
                }}
            />
        </>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Index;
