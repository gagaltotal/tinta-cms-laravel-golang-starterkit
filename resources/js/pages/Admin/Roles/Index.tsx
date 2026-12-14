import { Link, router } from '@inertiajs/react';
import { Lock, Pencil, Plus, ShieldCheck, Trash2, Users } from 'lucide-react';
import { motion } from 'motion/react';
import { useState, type ReactNode } from 'react';
import { AccessTabs } from '@/components/admin/access-tabs';
import { PageHeader } from '@/components/admin/page-header';
import { ButtonLink } from '@/components/ui/button';
import { Badge } from '@/components/ui/feedback';
import { ConfirmDialog } from '@/components/ui/overlay';
import AdminLayout from '@/layouts/admin-layout';

interface RoleRow {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    is_system: boolean;
    is_super: boolean;
    users: number;
    permissions: number;
}

function Index({ roles }: { roles: RoleRow[] }) {
    const [target, setTarget] = useState<RoleRow | null>(null);
    const [busy, setBusy] = useState(false);

    return (
        <>
            <PageHeader
                title="Peran & hak akses"
                description="Setiap peran adalah sekumpulan hak akses. Berikan peran kepada pengguna, bukan hak akses satu per satu."
                actions={
                    <ButtonLink href="/admin/roles/create" variant="accent">
                        <Plus className="size-4" /> Peran baru
                    </ButtonLink>
                }
            />

            <AccessTabs current="roles" />

            <ul className="grid gap-4 md:grid-cols-2">
                {roles.map((role, i) => (
                    <motion.li
                        key={role.id}
                        initial={{ opacity: 0, y: 16 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ delay: i * 0.05, duration: 0.6, ease: [0.16, 1, 0.3, 1] }}
                        className="group relative flex min-w-0 flex-col rounded-xl border border-line bg-surface p-5 transition-colors hover:border-line-strong"
                    >
                        <div className="flex flex-wrap items-start justify-between gap-3">
                            <div className="flex min-w-0 items-center gap-3">
                                <span className="grid size-10 place-items-center rounded-lg bg-accent-soft text-accent">
                                    {role.is_super ? <ShieldCheck className="size-5" /> : <Users className="size-5" />}
                                </span>
                                <div className="min-w-0">
                                    <h2 className="display text-xl wrap-break-word">{role.name}</h2>
                                    <p className="font-mono text-xs text-muted break-all">{role.slug}</p>
                                </div>
                            </div>
                            {role.is_system && (
                                <Badge tone="neutral">
                                    <Lock className="size-3" /> Bawaan
                                </Badge>
                            )}
                        </div>
                        <p className="mt-4 flex-1 text-sm leading-relaxed text-muted">
                            {role.description || 'Tanpa deskripsi.'}
                        </p>
                        <div className="mt-5 flex flex-wrap items-center justify-between gap-2 border-t border-line pt-4">
                            <p className="min-w-0 text-[13px] text-ink-soft">
                                <strong className="tabular-nums">{role.users}</strong> pengguna ·{' '}
                                <strong className="tabular-nums">{role.permissions}</strong> hak akses
                            </p>
                            <div className="flex shrink-0 gap-0.5">
                                {role.is_super ? (
                                    <span className="px-2 text-xs text-muted">Tidak dapat diubah</span>
                                ) : (
                                    <>
                                        <Link
                                            href={`/admin/roles/${role.id}/edit`}
                                            aria-label={`Edit ${role.name}`}
                                            className="grid size-8 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink"
                                        >
                                            <Pencil className="size-4" />
                                        </Link>
                                        {!role.is_system && (
                                            <button
                                                type="button"
                                                onClick={() => setTarget(role)}
                                                aria-label={`Hapus ${role.name}`}
                                                className="grid size-8 place-items-center rounded-md text-muted hover:bg-danger-soft hover:text-danger"
                                            >
                                                <Trash2 className="size-4" />
                                            </button>
                                        )}
                                    </>
                                )}
                            </div>
                        </div>
                    </motion.li>
                ))}
            </ul>

            <ConfirmDialog
                open={target !== null}
                onClose={() => setTarget(null)}
                loading={busy}
                title="Hapus peran?"
                confirmLabel="Hapus peran"
                description={
                    <>
                        Peran <strong className="text-ink">{target?.name}</strong> akan dihapus. Peran yang masih
                        dipakai pengguna tidak bisa dihapus.
                    </>
                }
                onConfirm={() => {
                    if (!target) {
                        return;
                    }
                    router.delete(`/admin/roles/${target.id}`, {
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
