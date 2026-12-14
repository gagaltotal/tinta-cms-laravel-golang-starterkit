import { Link, router } from '@inertiajs/react';
import { KeyRound, Lock, Pencil, Plus, Trash2 } from 'lucide-react';
import { motion } from 'motion/react';
import { useState, type ReactNode } from 'react';
import { AccessTabs } from '@/components/admin/access-tabs';
import { PageHeader } from '@/components/admin/page-header';
import { ButtonLink } from '@/components/ui/button';
import { Badge, Card, CardHeader, EmptyState } from '@/components/ui/feedback';
import { ConfirmDialog } from '@/components/ui/overlay';
import { Pagination, ResultCount } from '@/components/ui/pagination';
import AdminLayout from '@/layouts/admin-layout';
import type { Meta } from '@/types';

interface Row {
    id: number;
    name: string;
    label: string;
    group: string;
    roles: number;
    core: boolean;
}

function Index({ permissions, meta, canManage }: { permissions: Row[]; meta: Meta; canManage: boolean }) {
    const [target, setTarget] = useState<Row | null>(null);
    const [busy, setBusy] = useState(false);

    const grouped = permissions.reduce<Map<string, Row[]>>((map, permission) => {
        const list = map.get(permission.group) ?? [];
        list.push(permission);
        map.set(permission.group, list);

        return map;
    }, new Map());

    return (
        <>
            <PageHeader
                title="Peran & hak akses"
                description="Hak akses adalah izin tunggal yang bisa dimiliki sebuah peran. Tambah atau ubah sesuai kebutuhan aplikasi."
                actions={
                    canManage ? (
                        <ButtonLink href="/admin/roles/permissions/create" variant="accent">
                            <Plus className="size-4" /> Hak akses baru
                        </ButtonLink>
                    ) : null
                }
            />

            <AccessTabs current="permissions" />

            {permissions.length === 0 ? (
                <Card>
                    <EmptyState
                        icon={<KeyRound />}
                        title="Belum ada hak akses"
                        description="Tambahkan hak akses pertama untuk mulai mengatur peran."
                        action={
                            canManage && (
                                <ButtonLink href="/admin/roles/permissions/create" variant="accent">
                                    Tambah hak akses
                                </ButtonLink>
                            )
                        }
                    />
                </Card>
            ) : (
                <div className="space-y-4">
                    {[...grouped.entries()].map(([group, items], gi) => (
                        <motion.div
                            key={group}
                            initial={{ opacity: 0, y: 16 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ delay: gi * 0.04, duration: 0.5, ease: [0.16, 1, 0.3, 1] }}
                        >
                            <Card>
                                <CardHeader title={group} description={`${items.length} hak akses`} />
                                <ul className="divide-y divide-line">
                                    {items.map((permission) => (
                                        <li
                                            key={permission.id}
                                            className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1 px-4 py-3.5 sm:grid-cols-[minmax(0,1fr)_auto_auto] sm:gap-x-5 sm:px-5"
                                        >
                                            <div className="col-start-1 row-start-1 min-w-0">
                                                <p className="flex flex-wrap items-center gap-x-2 gap-y-1 font-medium leading-snug text-ink">
                                                    {permission.label}
                                                    {permission.core && (
                                                        <Badge tone="neutral">
                                                            <Lock className="size-3" /> Bawaan
                                                        </Badge>
                                                    )}
                                                </p>
                                                <p className="mt-1 w-fit max-w-full rounded-md bg-sunken px-1.5 py-0.5 font-mono text-[11px] leading-relaxed break-all text-muted">
                                                    {permission.name}
                                                </p>
                                            </div>
                                            <p className="col-start-1 row-start-2 text-[12px] text-muted sm:col-start-2 sm:row-start-1 sm:whitespace-nowrap">
                                                Dipakai{' '}
                                                <strong className="font-semibold tabular-nums text-ink-soft">
                                                    {permission.roles}
                                                </strong>{' '}
                                                peran
                                            </p>
                                            {canManage && (
                                                <div className="col-start-2 row-span-2 row-start-1 flex gap-0.5 sm:row-span-1">
                                                    <Link
                                                        href={`/admin/roles/permissions/${permission.id}/edit`}
                                                        aria-label={`Edit ${permission.label}`}
                                                        title="Edit"
                                                        className="grid size-9 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent"
                                                    >
                                                        <Pencil className="size-4" />
                                                    </Link>
                                                    {!permission.core && (
                                                        <button
                                                            type="button"
                                                            onClick={() => setTarget(permission)}
                                                            aria-label={`Hapus ${permission.label}`}
                                                            title="Hapus"
                                                            className="grid size-9 place-items-center rounded-md text-muted transition-colors hover:bg-danger-soft hover:text-danger focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-danger"
                                                        >
                                                            <Trash2 className="size-4" />
                                                        </button>
                                                    )}
                                                </div>
                                            )}
                                        </li>
                                    ))}
                                </ul>
                            </Card>
                        </motion.div>
                    ))}
                </div>
            )}

            {meta.total > 0 && (
                <div className="mt-5 flex flex-col items-center justify-between gap-4 sm:flex-row">
                    <ResultCount meta={meta} noun="hak akses" />
                    <Pagination meta={meta} className="sm:justify-end" />
                </div>
            )}

            {!canManage && (
                <p className="mt-5 rounded-lg bg-sunken px-4 py-3 text-[13px] text-muted">
                    Hanya Super Admin yang dapat menambah, mengubah, atau menghapus hak akses.
                </p>
            )}

            <ConfirmDialog
                open={target !== null}
                onClose={() => setTarget(null)}
                loading={busy}
                title="Hapus hak akses?"
                confirmLabel="Hapus hak akses"
                description={
                    <>
                        Hak akses <strong className="text-ink">{target?.label}</strong> (
                        <span className="font-mono">{target?.name}</span>) akan dihapus. Hak akses yang masih dipakai
                        peran tidak bisa dihapus.
                    </>
                }
                onConfirm={() => {
                    if (!target) {
                        return;
                    }
                    router.delete(`/admin/roles/permissions/${target.id}`, {
                        preserveScroll: true,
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
