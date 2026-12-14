import { useForm } from '@inertiajs/react';
import { Lock, Save } from 'lucide-react';
import { useEffect, useRef, type FormEvent, type ReactNode } from 'react';
import { AccessTabs } from '@/components/admin/access-tabs';
import { PageHeader } from '@/components/admin/page-header';
import { Button, ButtonLink } from '@/components/ui/button';
import { Card, CardHeader } from '@/components/ui/feedback';
import { Field, Input } from '@/components/ui/form';
import { useUnsavedChanges } from '@/hooks/use-unsaved-changes';
import AdminLayout from '@/layouts/admin-layout';

interface PermForm {
    id: number;
    name: string;
    label: string;
    group: string;
}

function dataOf(permission: PermForm | null) {
    return {
        name: permission?.name ?? '',
        label: permission?.label ?? '',
        group: permission?.group ?? '',
    };
}

function PermissionForm({
    permission,
    groups,
    locked,
}: {
    permission: PermForm | null;
    groups: string[];
    locked: boolean;
}) {
    const form = useForm(dataOf(permission));
    const skip = useRef(false);

    useEffect(() => {
        if (permission) {
            const next = dataOf(permission);
            form.setDefaults(next);
            form.setData(next);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [permission?.id]);

    useUnsavedChanges(form.isDirty, skip);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        skip.current = true;
        const options = { preserveScroll: true, onFinish: () => (skip.current = false) };
        if (permission) {
            form.put(`/admin/roles/permissions/${permission.id}`, options);
        } else {
            form.post('/admin/roles/permissions', options);
        }
    };

    return (
        <form onSubmit={submit} noValidate>
            <PageHeader
                eyebrow={permission ? 'Edit hak akses' : 'Hak akses baru'}
                title={permission ? permission.label : 'Buat hak akses'}
                description="Hak akses dipakai peran untuk menentukan apa yang boleh dilakukan pengguna."
            />

            <AccessTabs current="permissions" />

            <div className="grid gap-6 lg:grid-cols-[1fr_22rem]">
                <div className="space-y-6">
                    <Card>
                        <CardHeader title="Detail hak akses" description="Nama teknis, label, dan grupnya." />
                        <div className="space-y-5 p-5">
                            <Field
                                label="Nama hak akses"
                                htmlFor="name"
                                error={form.errors.name}
                                required
                                hint={
                                    locked
                                        ? 'Nama hak akses bawaan aplikasi tidak dapat diubah.'
                                        : 'Contoh: posts.view. Huruf kecil, angka, titik, dan strip.'
                                }
                            >
                                <Input
                                    id="name"
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    invalid={!!form.errors.name}
                                    maxLength={100}
                                    disabled={locked}
                                    className="font-mono"
                                    placeholder="posts.view"
                                />
                            </Field>
                            <Field
                                label="Label"
                                htmlFor="label"
                                error={form.errors.label}
                                required
                                hint="Nama yang dibaca pengguna, misalnya “Melihat tulisan”."
                            >
                                <Input
                                    id="label"
                                    value={form.data.label}
                                    onChange={(e) => form.setData('label', e.target.value)}
                                    invalid={!!form.errors.label}
                                    maxLength={100}
                                    placeholder="Melihat tulisan"
                                />
                            </Field>
                            <Field
                                label="Grup"
                                htmlFor="group"
                                error={form.errors.group}
                                required
                                hint="Hak akses dengan grup yang sama ditampilkan bersama."
                            >
                                <Input
                                    id="group"
                                    list="permission-groups"
                                    value={form.data.group}
                                    onChange={(e) => form.setData('group', e.target.value)}
                                    invalid={!!form.errors.group}
                                    maxLength={60}
                                    placeholder="Tulisan"
                                />
                                <datalist id="permission-groups">
                                    {groups.map((group) => (
                                        <option key={group} value={group} />
                                    ))}
                                </datalist>
                            </Field>
                        </div>
                    </Card>
                </div>

                <aside className="space-y-6 lg:sticky lg:top-24 lg:self-start">
                    <Card>
                        <CardHeader title="Panduan" />
                        <div className="space-y-3 p-5 text-[13px] leading-relaxed text-muted">
                            <p>
                                Gunakan nama bertitik agar mudah dibaca:{' '}
                                <code className="font-mono">tulisan.lihat</code>.
                            </p>
                            {locked && (
                                <p className="inline-flex items-start gap-1.5 text-ink-soft">
                                    <Lock className="mt-0.5 size-3.5 shrink-0" /> Hak akses bawaan tetap dipakai
                                    aplikasi, jadi hanya label dan grupnya yang berubah.
                                </p>
                            )}
                        </div>
                    </Card>
                    <div className="flex gap-2">
                        <Button type="submit" variant="accent" className="flex-1" loading={form.processing}>
                            <Save className="size-4" /> {permission ? 'Simpan hak akses' : 'Buat hak akses'}
                        </Button>
                        <ButtonLink href="/admin/roles/permissions" variant="secondary">
                            Batal
                        </ButtonLink>
                    </div>
                </aside>
            </div>
        </form>
    );
}

PermissionForm.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default PermissionForm;
