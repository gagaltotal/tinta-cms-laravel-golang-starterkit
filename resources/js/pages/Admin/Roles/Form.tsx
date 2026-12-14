import { useForm } from '@inertiajs/react';
import { Lock, Save } from 'lucide-react';
import { useEffect, useRef, type FormEvent, type ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { Button, ButtonLink } from '@/components/ui/button';
import { Card, CardHeader } from '@/components/ui/feedback';
import { Checkbox, Field, Input, Textarea } from '@/components/ui/form';
import { useUnsavedChanges } from '@/hooks/use-unsaved-changes';
import AdminLayout from '@/layouts/admin-layout';

interface FormRole {
    id: number;
    name: string;
    slug: string;
    description: string;
    is_system: boolean;
    is_super: boolean;
    permissions: number[];
}

interface Group {
    group: string;
    items: { id: number; name: string; label: string; held: boolean }[];
}

function dataOf(role: FormRole | null) {
    return {
        name: role?.name ?? '',
        description: role?.description ?? '',
        permissions: role?.permissions ?? ([] as number[]),
    };
}

function RoleForm({ role, groups }: { role: FormRole | null; groups: Group[] }) {
    const form = useForm(dataOf(role));
    const skip = useRef(false);

    useEffect(() => {
        if (role) {
            const next = dataOf(role);
            form.setDefaults(next);
            form.setData(next);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [role?.id]);

    useUnsavedChanges(form.isDirty, skip);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        skip.current = true;
        const options = { preserveScroll: true, onFinish: () => (skip.current = false) };
        if (role) {
            form.put(`/admin/roles/${role.id}`, options);
        } else {
            form.post('/admin/roles', options);
        }
    };

    const toggle = (id: number, on: boolean) =>
        form.setData(
            'permissions',
            on ? [...form.data.permissions, id] : form.data.permissions.filter((p) => p !== id),
        );

    // Permissions the signed-in user lacks can't be switched; they keep the state they have.
    const toggleGroup = (group: Group, on: boolean) => {
        const others = form.data.permissions.filter((id) => !group.items.some((item) => item.id === id));
        const locked = group.items
            .filter((item) => !item.held && form.data.permissions.includes(item.id))
            .map((item) => item.id);
        const held = group.items.filter((item) => item.held).map((item) => item.id);
        form.setData('permissions', on ? [...others, ...locked, ...held] : [...others, ...locked]);
    };

    return (
        <form onSubmit={submit} noValidate>
            <PageHeader
                eyebrow={role ? 'Edit peran' : 'Peran baru'}
                title={role ? role.name : 'Buat peran'}
                description="Centang hak akses yang boleh dimiliki peran ini."
            />

            <div className="grid gap-6 lg:grid-cols-[1fr_22rem]">
                <div className="space-y-6">
                    {groups.map((group) => {
                        const selected = group.items.filter((item) => form.data.permissions.includes(item.id)).length;
                        const switchable = group.items.filter((item) => item.held);
                        const all =
                            switchable.length > 0 &&
                            switchable.every((item) => form.data.permissions.includes(item.id));

                        return (
                            <Card key={group.group}>
                                <CardHeader
                                    title={group.group}
                                    description={`${selected} dari ${group.items.length} dipilih`}
                                    action={
                                        switchable.length > 0 && (
                                            <button
                                                type="button"
                                                onClick={() => toggleGroup(group, !all)}
                                                className="text-[13px] font-medium text-accent hover:underline"
                                            >
                                                {all ? 'Kosongkan' : 'Pilih semua'}
                                            </button>
                                        )
                                    }
                                />
                                <div className="grid gap-4 p-5 sm:grid-cols-2">
                                    {group.items.map((item) => (
                                        <Checkbox
                                            key={item.id}
                                            label={item.label}
                                            description={
                                                item.held ? (
                                                    <span className="font-mono text-[11.5px]">{item.name}</span>
                                                ) : (
                                                    <span className="inline-flex items-center gap-1">
                                                        <Lock className="size-3" /> Anda tidak memiliki hak akses ini
                                                    </span>
                                                )
                                            }
                                            checked={form.data.permissions.includes(item.id)}
                                            disabled={!item.held}
                                            onChange={(e) => toggle(item.id, e.target.checked)}
                                        />
                                    ))}
                                </div>
                            </Card>
                        );
                    })}
                    {form.errors.permissions && (
                        <p role="alert" className="rounded-lg bg-danger-soft px-4 py-3 text-sm text-danger">
                            {form.errors.permissions}
                        </p>
                    )}
                </div>

                <aside className="space-y-6 lg:sticky lg:top-24 lg:self-start">
                    <Card>
                        <CardHeader title="Detail peran" />
                        <div className="space-y-5 p-5">
                            <Field
                                label="Nama peran"
                                htmlFor="name"
                                error={form.errors.name}
                                required
                                hint={role?.is_system ? 'Nama peran bawaan tidak dapat diubah.' : undefined}
                            >
                                <Input
                                    id="name"
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    invalid={!!form.errors.name}
                                    maxLength={60}
                                    disabled={role?.is_system}
                                />
                            </Field>
                            <Field label="Deskripsi" htmlFor="description" error={form.errors.description}>
                                <Textarea
                                    id="description"
                                    rows={3}
                                    maxLength={200}
                                    value={form.data.description}
                                    onChange={(e) => form.setData('description', e.target.value)}
                                />
                            </Field>
                        </div>
                    </Card>
                    <div className="flex gap-2">
                        <Button type="submit" variant="accent" className="flex-1" loading={form.processing}>
                            <Save className="size-4" /> {role ? 'Simpan peran' : 'Buat peran'}
                        </Button>
                        <ButtonLink href="/admin/roles" variant="secondary">
                            Batal
                        </ButtonLink>
                    </div>
                </aside>
            </div>
        </form>
    );
}

RoleForm.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default RoleForm;
