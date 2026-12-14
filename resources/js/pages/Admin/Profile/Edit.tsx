import { useForm } from '@inertiajs/react';
import { KeyRound, Save } from 'lucide-react';
import type { FormEvent, ReactNode } from 'react';
import { PageHeader } from '@/components/admin/page-header';
import { PasswordRules } from '@/components/password-rules';
import { Button } from '@/components/ui/button';
import { Avatar, Card, CardHeader } from '@/components/ui/feedback';
import { Field, Input, PasswordInput, Textarea } from '@/components/ui/form';
import { useAuth } from '@/hooks/use-auth';
import AdminLayout from '@/layouts/admin-layout';
import { formatDate } from '@/lib/utils';

interface Props {
    profile: { name: string; email: string; bio: string; last_login_at: string | null; created_at: string };
}

function Edit({ profile }: Props) {
    const { user } = useAuth();
    const details = useForm({ name: profile.name, email: profile.email, bio: profile.bio, current_password: '' });
    const password = useForm({ current_password: '', password: '', password_confirmation: '' });
    const emailChanged = details.data.email.trim().toLowerCase() !== profile.email.toLowerCase();

    const saveDetails = (event: FormEvent) => {
        event.preventDefault();
        details.put('/admin/profile', { preserveScroll: true, onSuccess: () => details.reset('current_password') });
    };

    const savePassword = (event: FormEvent) => {
        event.preventDefault();
        password.put('/admin/profile/password', { preserveScroll: true, onSuccess: () => password.reset() });
    };

    return (
        <div className="max-w-3xl">
            <PageHeader title="Akun saya" description="Profil dan keamanan akun Anda." />

            <Card className="mb-6">
                <div className="flex flex-wrap items-center gap-5 p-5">
                    <Avatar initials={user?.initials ?? '?'} size="lg" />
                    <div className="min-w-0 flex-1">
                        <p className="display text-2xl">{profile.name}</p>
                        <p className="text-sm text-muted">{profile.email}</p>
                    </div>
                    <dl className="text-[13px] text-muted">
                        <div className="flex gap-2">
                            <dt>Peran:</dt>
                            <dd className="font-medium text-ink-soft">{user?.roles.join(', ') || '—'}</dd>
                        </div>
                        <div className="flex gap-2">
                            <dt>Bergabung:</dt>
                            <dd className="text-ink-soft">{formatDate(profile.created_at)}</dd>
                        </div>
                        <div className="flex gap-2">
                            <dt>Terakhir masuk:</dt>
                            <dd className="text-ink-soft">
                                {profile.last_login_at ? formatDate(profile.last_login_at, 'datetime') : '—'}
                            </dd>
                        </div>
                    </dl>
                </div>
            </Card>

            <div className="space-y-6">
                <form onSubmit={saveDetails} noValidate>
                    <Card>
                        <CardHeader title="Profil" />
                        <div className="grid gap-5 p-5 sm:grid-cols-2">
                            <Field label="Nama" htmlFor="name" error={details.errors.name} required>
                                <Input
                                    id="name"
                                    value={details.data.name}
                                    onChange={(e) => details.setData('name', e.target.value)}
                                    invalid={!!details.errors.name}
                                    maxLength={100}
                                />
                            </Field>
                            <Field label="Email" htmlFor="email" error={details.errors.email} required>
                                <Input
                                    id="email"
                                    type="email"
                                    value={details.data.email}
                                    onChange={(e) => details.setData('email', e.target.value)}
                                    invalid={!!details.errors.email}
                                />
                            </Field>
                            <Field
                                label="Bio singkat"
                                htmlFor="bio"
                                error={details.errors.bio}
                                hint="Tampil di kartu penulis pada tulisan Anda."
                                className="sm:col-span-2"
                            >
                                <Textarea
                                    id="bio"
                                    rows={3}
                                    maxLength={500}
                                    value={details.data.bio}
                                    onChange={(e) => details.setData('bio', e.target.value)}
                                />
                            </Field>
                            {emailChanged && (
                                <Field
                                    label="Kata sandi saat ini"
                                    htmlFor="confirm-password"
                                    error={details.errors.current_password}
                                    hint="Diperlukan untuk mengganti email."
                                    className="sm:col-span-2"
                                >
                                    <PasswordInput
                                        id="confirm-password"
                                        autoComplete="current-password"
                                        value={details.data.current_password}
                                        onChange={(e) => details.setData('current_password', e.target.value)}
                                        invalid={!!details.errors.current_password}
                                    />
                                </Field>
                            )}
                        </div>
                        <div className="flex justify-end border-t border-line px-5 py-4">
                            <Button type="submit" variant="primary" loading={details.processing}>
                                <Save className="size-4" /> Simpan profil
                            </Button>
                        </div>
                    </Card>
                </form>

                <form onSubmit={savePassword} noValidate>
                    <Card>
                        <CardHeader
                            title="Ganti kata sandi"
                            description="Setelah diganti, perangkat lain akan dikeluarkan."
                        />
                        <div className="grid gap-5 p-5">
                            <Field
                                label="Kata sandi saat ini"
                                htmlFor="current_password"
                                error={password.errors.current_password}
                            >
                                <PasswordInput
                                    id="current_password"
                                    autoComplete="current-password"
                                    value={password.data.current_password}
                                    onChange={(e) => password.setData('current_password', e.target.value)}
                                    invalid={!!password.errors.current_password}
                                />
                            </Field>
                            <div className="grid gap-5 sm:grid-cols-2">
                                <Field
                                    label="Kata sandi baru"
                                    htmlFor="new_password"
                                    error={password.errors.password}
                                    className="sm:col-span-2"
                                >
                                    <PasswordInput
                                        id="new_password"
                                        autoComplete="new-password"
                                        value={password.data.password}
                                        onChange={(e) => password.setData('password', e.target.value)}
                                        invalid={!!password.errors.password}
                                    />
                                    <PasswordRules value={password.data.password} />
                                </Field>
                                <Field
                                    label="Ulangi kata sandi baru"
                                    htmlFor="new_password_confirmation"
                                    error={password.errors.password_confirmation}
                                    className="sm:col-span-2"
                                >
                                    <PasswordInput
                                        id="new_password_confirmation"
                                        autoComplete="new-password"
                                        value={password.data.password_confirmation}
                                        onChange={(e) => password.setData('password_confirmation', e.target.value)}
                                    />
                                </Field>
                            </div>
                        </div>
                        <div className="flex justify-end border-t border-line px-5 py-4">
                            <Button type="submit" variant="primary" loading={password.processing}>
                                <KeyRound className="size-4" /> Ganti kata sandi
                            </Button>
                        </div>
                    </Card>
                </form>
            </div>
        </div>
    );
}

Edit.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Edit;
