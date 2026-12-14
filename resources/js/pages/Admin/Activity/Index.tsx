import { Activity as ActivityIcon } from 'lucide-react';
import type { ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { SearchBox, Table, TableCard, td, th, row } from '@/components/admin/data';
import { Badge, EmptyState, type Tone } from '@/components/ui/feedback';
import { Select } from '@/components/ui/form';
import { Pagination, ResultCount } from '@/components/ui/pagination';
import { useListFilters } from '@/hooks/use-list-filters';
import AdminLayout from '@/layouts/admin-layout';
import { formatDate, timeAgo } from '@/lib/utils';
import type { Paged } from '@/types';

interface Log {
    id: number;
    action: string;
    description: string;
    user: string;
    ip: string;
    user_agent: string;
    created_at: string;
}

const scopes = [
    { value: 'auth', label: 'Masuk & keluar' },
    { value: 'post', label: 'Tulisan' },
    { value: 'page', label: 'Halaman' },
    { value: 'media', label: 'Media' },
    { value: 'category', label: 'Kategori' },
    { value: 'tag', label: 'Tag' },
    { value: 'user', label: 'Pengguna' },
    { value: 'role', label: 'Peran' },
    { value: 'settings', label: 'Pengaturan' },
];

function toneOf(action: string): Tone {
    if (action === 'auth.failed' || action === 'auth.throttled') {
        return 'danger';
    }
    if (action.endsWith('.deleted')) {
        return 'warning';
    }
    if (action.startsWith('auth.')) {
        return 'info';
    }
    if (action.endsWith('.created') || action.endsWith('.uploaded')) {
        return 'success';
    }

    return 'neutral';
}

function Index({ logs, filters }: { logs: Paged<Log>; filters: { q: string; scope: string } }) {
    const { values, set } = useListFilters({ q: filters.q, scope: filters.scope });

    return (
        <>
            <PageHeader
                title="Log aktivitas"
                description="Catatan siapa melakukan apa, dari alamat IP mana. Catatan hanya bisa ditambah, tidak diubah dari aplikasi."
            />

            <div className="mb-4 flex flex-col gap-3 sm:flex-row sm:items-center">
                <SearchBox
                    value={values.q}
                    onChange={(v) => set('q', v)}
                    placeholder="Cari deskripsi atau IP…"
                    label="Cari log"
                />
                <div className="sm:w-52">
                    <Select
                        value={values.scope}
                        onChange={(e) => set('scope', e.target.value, { instant: true })}
                        aria-label="Filter jenis aktivitas"
                    >
                        <option value="">Semua aktivitas</option>
                        {scopes.map((scope) => (
                            <option key={scope.value} value={scope.value}>
                                {scope.label}
                            </option>
                        ))}
                    </Select>
                </div>
            </div>

            <TableCard>
                {logs.data.length === 0 ? (
                    <EmptyState
                        icon={<ActivityIcon />}
                        title="Tidak ada catatan"
                        description="Aktivitas akan muncul di sini."
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <th className={th}>Waktu</th>
                                <th className={th}>Aktivitas</th>
                                <th className={th}>Pengguna</th>
                                <th className={th}>IP</th>
                            </tr>
                        </thead>
                        <tbody>
                            {logs.data.map((log) => (
                                <tr key={log.id} className={row}>
                                    <td
                                        className={`${td} whitespace-nowrap text-muted`}
                                        title={formatDate(log.created_at, 'datetime')}
                                    >
                                        {timeAgo(log.created_at)}
                                    </td>
                                    <td className={td}>
                                        <Badge tone={toneOf(log.action)} className="font-mono text-[11px]!">
                                            {log.action}
                                        </Badge>
                                        <p className="mt-1.5 text-ink">{log.description}</p>
                                    </td>
                                    <td className={`${td} whitespace-nowrap text-ink-soft`}>{log.user}</td>
                                    <td className={`${td} font-mono text-xs text-muted`} title={log.user_agent}>
                                        {log.ip}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
            </TableCard>

            <div className="mt-5 flex flex-col items-center justify-between gap-4 sm:flex-row">
                <ResultCount meta={logs.meta} noun="catatan" />
                <Pagination meta={logs.meta} />
            </div>
        </>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Index;
