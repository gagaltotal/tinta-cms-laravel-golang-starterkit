import { router, useForm } from '@inertiajs/react';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import { Table, TableCard, td, th, row } from '@/components/admin/data';
import { Button } from '@/components/ui/button';
import { Card, CardHeader, EmptyState } from '@/components/ui/feedback';
import { Field, Input, Textarea } from '@/components/ui/form';
import { ConfirmDialog, Modal } from '@/components/ui/overlay';

export interface TaxonomyItem {
    id: number;
    name: string;
    slug: string;
    description?: string | null;
    posts: number;
}

interface Config {
    /** "kategori" or "tag" */
    noun: string;
    /** "/admin/categories" */
    basePath: string;
    withDescription: boolean;
    items: TaxonomyItem[];
    icon: React.ReactNode;
}

function EditDialog({ config, item, onClose }: { config: Config; item: TaxonomyItem | null; onClose: () => void }) {
    const form = useForm({ name: item?.name ?? '', slug: item?.slug ?? '', description: item?.description ?? '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        if (!item) {
            return;
        }
        form.put(`${config.basePath}/${item.id}`, { preserveScroll: true, onSuccess: onClose });
    };

    return (
        <Modal
            open={item !== null}
            onClose={onClose}
            title={`Edit ${config.noun}`}
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Batal
                    </Button>
                    <Button variant="primary" loading={form.processing} onClick={submit}>
                        Simpan
                    </Button>
                </>
            }
        >
            <form onSubmit={submit} className="space-y-4" noValidate>
                <Field label="Nama" htmlFor="edit-name" error={form.errors.name} required>
                    <Input
                        id="edit-name"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        invalid={!!form.errors.name}
                        autoFocus
                        maxLength={80}
                    />
                </Field>
                {config.withDescription && (
                    <>
                        <Field
                            label="Slug"
                            htmlFor="edit-slug"
                            error={form.errors.slug}
                            hint="Bagian alamat URL. Kosongkan untuk membuat ulang dari nama."
                        >
                            <Input
                                id="edit-slug"
                                value={form.data.slug}
                                onChange={(e) => form.setData('slug', e.target.value)}
                                maxLength={100}
                                className="font-mono"
                            />
                        </Field>
                        <Field label="Deskripsi" htmlFor="edit-description" error={form.errors.description}>
                            <Textarea
                                id="edit-description"
                                rows={3}
                                maxLength={250}
                                value={form.data.description}
                                onChange={(e) => form.setData('description', e.target.value)}
                            />
                        </Field>
                    </>
                )}
                <button type="submit" className="sr-only" tabIndex={-1}>
                    Simpan
                </button>
            </form>
        </Modal>
    );
}

/** One screen for managing a flat list of named things: categories or tags. */
export function TaxonomyManager(config: Config) {
    const create = useForm({ name: '', slug: '', description: '' });
    const [editing, setEditing] = useState<TaxonomyItem | null>(null);
    const [removing, setRemoving] = useState<TaxonomyItem | null>(null);
    const [busy, setBusy] = useState(false);

    const add = (event: FormEvent) => {
        event.preventDefault();
        create.post(config.basePath, { preserveScroll: true, onSuccess: () => create.reset() });
    };

    return (
        <div className="grid items-start gap-6 lg:grid-cols-[1fr_20rem]">
            <TableCard>
                {config.items.length === 0 ? (
                    <EmptyState
                        icon={config.icon}
                        title={`Belum ada ${config.noun}`}
                        description={`Tambahkan ${config.noun} pertama di formulir.`}
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <th className={th}>Nama</th>
                                <th className={th}>Slug</th>
                                <th className={th}>Tulisan</th>
                                <th className={th}>
                                    <span className="sr-only">Aksi</span>
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            {config.items.map((item) => (
                                <tr key={item.id} className={row}>
                                    <td className={td}>
                                        <p className="font-medium text-ink">{item.name}</p>
                                        {item.description && (
                                            <p className="mt-0.5 line-clamp-1 max-w-xs text-xs text-muted">
                                                {item.description}
                                            </p>
                                        )}
                                    </td>
                                    <td className={`${td} font-mono text-xs text-muted`}>{item.slug}</td>
                                    <td className={`${td} tabular-nums text-ink-soft`}>{item.posts}</td>
                                    <td className={`${td} text-right`}>
                                        <div className="flex justify-end gap-0.5">
                                            <button
                                                type="button"
                                                onClick={() => setEditing(item)}
                                                aria-label={`Edit ${item.name}`}
                                                className="grid size-8 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
                                            >
                                                <Pencil className="size-4" />
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => setRemoving(item)}
                                                aria-label={`Hapus ${item.name}`}
                                                className="grid size-8 place-items-center rounded-md text-muted transition-colors hover:bg-danger-soft hover:text-danger"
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

            <Card className="lg:sticky lg:top-24">
                <CardHeader title={`Tambah ${config.noun}`} />
                <form onSubmit={add} className="space-y-4 p-5" noValidate>
                    <Field label="Nama" htmlFor="new-name" error={create.errors.name} required>
                        <Input
                            id="new-name"
                            value={create.data.name}
                            onChange={(e) => create.setData('name', e.target.value)}
                            invalid={!!create.errors.name}
                            maxLength={80}
                        />
                    </Field>
                    {config.withDescription && (
                        <Field
                            label="Deskripsi"
                            htmlFor="new-description"
                            error={create.errors.description}
                            hint="Opsional."
                        >
                            <Textarea
                                id="new-description"
                                rows={3}
                                maxLength={250}
                                value={create.data.description}
                                onChange={(e) => create.setData('description', e.target.value)}
                            />
                        </Field>
                    )}
                    <Button type="submit" variant="primary" className="w-full" loading={create.processing}>
                        <Plus className="size-4" /> Tambah
                    </Button>
                </form>
            </Card>

            {editing && <EditDialog key={editing.id} config={config} item={editing} onClose={() => setEditing(null)} />}

            <ConfirmDialog
                open={removing !== null}
                onClose={() => setRemoving(null)}
                loading={busy}
                title={`Hapus ${config.noun}?`}
                confirmLabel="Hapus"
                description={
                    <>
                        <strong className="text-ink">“{removing?.name}”</strong> akan dihapus. Tulisan yang memakainya
                        tidak ikut terhapus.
                    </>
                }
                onConfirm={() => {
                    if (!removing) {
                        return;
                    }
                    router.delete(`${config.basePath}/${removing.id}`, {
                        preserveScroll: true,
                        onStart: () => setBusy(true),
                        onFinish: () => {
                            setBusy(false);
                            setRemoving(null);
                        },
                    });
                }}
            />
        </div>
    );
}
