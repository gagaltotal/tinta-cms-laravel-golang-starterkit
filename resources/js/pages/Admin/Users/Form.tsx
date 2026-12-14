import { useForm } from '@inertiajs/react';
import { Save } from 'lucide-react';
import { useEffect, useRef, type FormEvent, type ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { PasswordRules } from '@/components/password-rules';
import { Button, ButtonLink } from '@/components/ui/button';
import { Card, CardHeader } from '@/components/ui/feedback';
import { Checkbox, Field, Input, PasswordInput, Switch, Textarea } from '@/components/ui/form';
import { useUnsavedChanges } from '@/hooks/use-unsaved-changes';
import AdminLayout from '@/layouts/admin-layout';

interface FormUser {
    id: number;
    name: string;
    email: string;
    bio: string;
    is_active: boolean;
    is_self: boolean;
    is_super: boolean;
    roles: number[];
}

interface RoleOption {
    id: number;
    name: string;
    slug: string;
    description: string | null;
    grantable: boolean;
}

function dataOf(user: FormUser | null) {
    return {
        name: user?.name ?? '',
        email: user?.email ?? '',
        bio: user?.bio ?? '',
        password: '',
        password_confirmation: '',
        is_active: user?.is_active ?? true,
        roles: user?.roles ?? ([] as number[]),
    };
}

function UserForm({ user, roles }: { user: FormUser | null; roles: RoleOption[] }) {
    const form = useForm(dataOf(user));
    const skip = useRef(false);
    const self = user?.is_self ?? false;

    useEffect(() => {
        if (user) {
            const next = dataOf(user);
            form.setDefaults(next);
            form.setData(next);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [user?.id]);

    useUnsavedChanges(form.isDirty, skip);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        skip.current = true;
        const options = {
            preserveScroll: true,
            onFinish: () => (skip.current = false),
            onSuccess: () => form.reset('password', 'password_confirmation'),
        };
        if (user) {
            form.put(`/admin/users/${user.id}`, options);
        } else {
            form.post('/admin/users', options);
        }
    };

    const toggleRole = (id: number, on: boolean) =>
        form.setData('roles', on ? [...form.data.roles, id] : form.data.roles.filter((r) => r !== id));

    return (
        <form onSubmit={submit} noValidate>
            <PageHeader
                eyebrow={user ? 'Edit pengguna' : 'Pengguna baru'}
                title={user ? user.name : 'Tambah pengguna'}
            />

            <div className="grid gap-6 lg:grid-cols-[1fr_22rem]">
                <div className="space-y-6">
                    <Card>
                        <CardHeader title="Profil" />
                        <div className="grid gap-5 p-5 sm:grid-cols-2">
                            <Field label="Nama" htmlFor="name" error={form.errors.name} required>
                                <Input
                                    id="name"
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    invalid={!!form.errors.name}
                                    maxLength={100}
                                />
                            </Field>
                            <Field label="Email" htmlFor="email" error={form.errors.email} required>
                                <Input
                                    id="email"
                                    type="email"
                                    value={form.data.email}
                                    onChange={(e) => form.setData('email', e.target.value)}
                                    invalid={!!form.errors.email}
                                />
                            </Field>
                            <Field
                                label="Bio singkat"
                                htmlFor="bio"
                                error={form.errors.bio}
                                hint="Tampil di kartu penulis pada tulisan."
                                className="sm:col-span-2"
                            >
                                <Textarea
                                    id="bio"
                                    rows={3}
                                    maxLength={500}
                                    value={form.data.bio}
                                    onChange={(e) => form.setData('bio', e.target.value)}
                                />
                            </Field>
                        </div>
                    </Card>

                    {!self && (
                        <Card>
                            <CardHeader
                                title="Kata sandi"
                                description={
                                    user
                                        ? 'Kosongkan jika tidak ingin mengubahnya. Pengguna akan keluar dari semua perangkat bila diubah.'
                                        : undefined
                                }
                            />
                            <div className="grid gap-5 p-5 sm:grid-cols-2">
                                <Field
                                    label="Kata sandi"
                                    htmlFor="password"
                                    error={form.errors.password}
                                    required={!user}
                                    className="sm:col-span-2"
                                >
                                    <PasswordInput
                                        id="password"
                                        autoComplete="new-password"
                                        value={form.data.password}
                                        onChange={(e) => form.setData('password', e.target.value)}
                                        invalid={!!form.errors.password}
                                    />
                                    {form.data.password && <PasswordRules value={form.data.password} />}
                                </Field>
                                <Field
                                    label="Ulangi kata sandi"
                                    htmlFor="password_confirmation"
                                    error={form.errors.password_confirmation}
                                    className="sm:col-span-2"
                                >
                                    <PasswordInput
                                        id="password_confirmation"
                                        autoComplete="new-password"
                                        value={form.data.password_confirmation}
                                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                                    />
                                </Field>
                            </div>
                        </Card>
                    )}
                </div>

                <aside className="space-y-6">
                    <Card>
                        <CardHeader title="Akses" />
                        <div className="space-y-5 p-5">
                            <Switch
                                checked={form.data.is_active}
                                onChange={(on) => form.setData('is_active', on)}
                                disabled={self}
                                label="Akun aktif"
                                description={
                                    self
                                        ? 'Anda tidak dapat menonaktifkan akun sendiri.'
                                        : 'Akun nonaktif tidak bisa masuk dan langsung dikeluarkan.'
                                }
                            />
                            {form.errors.is_active && (
                                <p role="alert" className="text-[13px] text-danger">
                                    {form.errors.is_active}
                                </p>
                            )}

                            <fieldset className="space-y-3" disabled={self}>
                                <legend className="mb-2 text-sm font-medium text-ink">Peran</legend>
                                {roles.map((role) => (
                                    <Checkbox
                                        key={role.id}
                                        label={role.name}
                                        description={
                                            role.grantable ? role.description : 'Anda tidak dapat memberikan peran ini.'
                                        }
                                        checked={form.data.roles.includes(role.id)}
                                        disabled={self || !role.grantable}
                                        onChange={(e) => toggleRole(role.id, e.target.checked)}
                                    />
                                ))}
                                {self && (
                                    <p className="text-[13px] text-muted">Anda tidak dapat mengubah peran sendiri.</p>
                                )}
                            </fieldset>
                            {form.errors.roles && (
                                <p role="alert" className="text-[13px] text-danger">
                                    {form.errors.roles}
                                </p>
                            )}
                        </div>
                    </Card>

                    <div className="flex gap-2">
                        <Button type="submit" variant="accent" className="flex-1" loading={form.processing}>
                            <Save className="size-4" /> {user ? 'Simpan perubahan' : 'Tambah pengguna'}
                        </Button>
                        <ButtonLink href="/admin/users" variant="secondary">
                            Batal
                        </ButtonLink>
                    </div>
                </aside>
            </div>
        </form>
    );
}

UserForm.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default UserForm;
