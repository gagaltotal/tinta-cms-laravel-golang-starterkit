import { Link, router } from '@inertiajs/react';
import { Pencil, Plus, Trash2, Users as UsersIcon } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { SearchBox, SortLink, Table, TableCard, td, th, row } from '@/components/admin/data';
import { ButtonLink } from '@/components/ui/button';
import { Avatar, Badge, EmptyState } from '@/components/ui/feedback';
import { Select } from '@/components/ui/form';
import { ConfirmDialog } from '@/components/ui/overlay';
import { Pagination, ResultCount } from '@/components/ui/pagination';
import { useAuth } from '@/hooks/use-auth';
import { useListFilters } from '@/hooks/use-list-filters';
import AdminLayout from '@/layouts/admin-layout';
import { cn, formatDate, timeAgo } from '@/lib/utils';
import type { Paged } from '@/types';

interface UserRow {
    id: number;
    name: string;
    email: string;
    initials: string;
    roles: string[];
    is_active: boolean;
    is_super: boolean;
    is_self: boolean;
    posts: number;
    last_login_at: string | null;
    created_at: string;
    can_edit: boolean;
    can_delete: boolean;
}

interface Props {
    users: Paged<UserRow>;
    filters: { q: string; role: string; status: string; sort: string; dir: string };
    roles: { id: number; name: string }[];
}

function Index({ users, filters, roles }: Props) {
    const { can } = useAuth();
    const { values, set } = useListFilters({ q: filters.q, role: filters.role, status: filters.status });
    const [target, setTarget] = useState<UserRow | null>(null);
    const [busy, setBusy] = useState(false);
    const filtered = !!(filters.q || filters.role || filters.status);

    return (
        <>
            <PageHeader
                title="Pengguna"
                description="Kelola akun dan peran yang menentukan apa yang boleh dilakukan setiap orang."
                actions={
                    can('users.create') && (
                        <ButtonLink href="/admin/users/create" variant="accent">
                            <Plus className="size-4" /> Tambah pengguna
                        </ButtonLink>
                    )
                }
            />

            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center">
                <SearchBox
                    value={values.q}
                    onChange={(v) => set('q', v)}
                    placeholder="Cari nama atau email…"
                    label="Cari pengguna"
                />
                <div className="grid grid-cols-2 gap-3 sm:flex">
                    <div className="sm:w-44">
                        <Select
                            value={values.role}
                            onChange={(e) => set('role', e.target.value, { instant: true })}
                            aria-label="Filter peran"
                        >
                            <option value="">Semua peran</option>
                            {roles.map((role) => (
                                <option key={role.id} value={role.id}>
                                    {role.name}
                                </option>
                            ))}
                        </Select>
                    </div>
                    <div className="sm:w-40">
                        <Select
                            value={values.status}
                            onChange={(e) => set('status', e.target.value, { instant: true })}
                            aria-label="Filter status"
                        >
                            <option value="">Semua status</option>
                            <option value="active">Aktif</option>
                            <option value="inactive">Nonaktif</option>
                        </Select>
                    </div>
                </div>
            </div>

            <TableCard>
                {users.data.length === 0 ? (
                    <EmptyState
                        icon={<UsersIcon />}
                        title="Tidak ada pengguna"
                        description={filtered ? 'Ubah atau hapus filter.' : 'Tambahkan pengguna pertama.'}
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <th className={th}>
                                    <SortLink column="name" label="Pengguna" sort={filters.sort} dir={filters.dir} />
                                </th>
                                <th className={th}>Peran</th>
                                <th className={th}>Status</th>
                                <th className={cn(th, 'hidden md:table-cell')}>
                                    <SortLink
                                        column="last_login"
                                        label="Terakhir masuk"
                                        sort={filters.sort}
                                        dir={filters.dir}
                                    />
                                </th>
                                <th className={cn(th, 'hidden lg:table-cell')}>
                                    <SortLink
                                        column="created"
                                        label="Bergabung"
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
                            {users.data.map((user) => (
                                <tr key={user.id} className={row}>
                                    <td className={td}>
                                        <div className="flex items-center gap-3">
                                            <Avatar initials={user.initials} />
                                            <div className="min-w-0">
                                                <p className="truncate font-medium text-ink">
                                                    {user.name}
                                                    {user.is_self && (
                                                        <span className="ml-2 text-xs font-normal text-muted">
                                                            (Anda)
                                                        </span>
                                                    )}
                                                </p>
                                                <p className="truncate text-xs text-muted">{user.email}</p>
                                            </div>
                                        </div>
                                    </td>
                                    <td className={td}>
                                        <div className="flex flex-wrap gap-1">
                                            {user.roles.length === 0 && <span className="text-muted">—</span>}
                                            {user.roles.map((role) => (
                                                <Badge key={role} tone={role === 'Super Admin' ? 'accent' : 'neutral'}>
                                                    {role}
                                                </Badge>
                                            ))}
                                        </div>
                                    </td>
                                    <td className={td}>
                                        <Badge tone={user.is_active ? 'success' : 'danger'} dot>
                                            {user.is_active ? 'Aktif' : 'Nonaktif'}
                                        </Badge>
                                    </td>
                                    <td
                                        className={cn(td, 'hidden text-muted md:table-cell')}
                                        title={
                                            user.last_login_at ? formatDate(user.last_login_at, 'datetime') : undefined
                                        }
                                    >
                                        {user.last_login_at ? timeAgo(user.last_login_at) : 'Belum pernah'}
                                    </td>
                                    <td className={cn(td, 'hidden text-muted lg:table-cell')}>
                                        {formatDate(user.created_at, 'short')}
                                    </td>
                                    <td className={`${td} text-right`}>
                                        <div className="flex justify-end gap-0.5">
                                            {user.can_edit && (
                                                <Link
                                                    href={`/admin/users/${user.id}/edit`}
                                                    aria-label={`Edit ${user.name}`}
                                                    className="grid size-8 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink"
                                                >
                                                    <Pencil className="size-4" />
                                                </Link>
                                            )}
                                            {user.can_delete && (
                                                <button
                                                    type="button"
                                                    onClick={() => setTarget(user)}
                                                    aria-label={`Hapus ${user.name}`}
                                                    className="grid size-8 place-items-center rounded-md text-muted hover:bg-danger-soft hover:text-danger"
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
                <ResultCount meta={users.meta} noun="pengguna" />
                <Pagination meta={users.meta} />
            </div>

            <ConfirmDialog
                open={target !== null}
                onClose={() => setTarget(null)}
                loading={busy}
                title="Hapus pengguna?"
                confirmLabel="Hapus pengguna"
                description={
                    <>
                        Akun <strong className="text-ink">{target?.name}</strong> ({target?.email}) akan dihapus.
                        Tulisan dan halaman miliknya dipindahkan ke akun Anda.
                    </>
                }
                onConfirm={() => {
                    if (!target) {
                        return;
                    }
                    router.delete(`/admin/users/${target.id}`, {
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
