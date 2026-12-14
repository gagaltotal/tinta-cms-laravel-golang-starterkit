import { useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { PasswordRules } from '@/components/password-rules';
import { Button } from '@/components/ui/button';
import { Field, Input, PasswordInput } from '@/components/ui/form';
import AuthLayout from '@/layouts/auth-layout';

function ResetPassword({ token, email }: { token: string; email: string }) {
    const form = useForm({ token, email, password: '', password_confirmation: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/reset-password', { onFinish: () => form.reset('password', 'password_confirmation') });
    };

    return (
        <>
            <p className="eyebrow text-accent">Pemulihan</p>
            <h1 className="display mt-3 text-[2.6rem]">Kata sandi baru</h1>
            <p className="mt-3 text-[15px] leading-relaxed text-muted">
                Pilih kata sandi yang kuat dan belum pernah Anda pakai di tempat lain.
            </p>

            <form onSubmit={submit} className="mt-9 space-y-5" noValidate>
                {form.errors.token && (
                    <p role="alert" className="rounded-lg bg-danger-soft px-3.5 py-2.5 text-sm text-danger">
                        {form.errors.token}
                    </p>
                )}
                <Field label="Email" htmlFor="email" error={form.errors.email}>
                    <Input
                        id="email"
                        type="email"
                        autoComplete="username"
                        required
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        invalid={!!form.errors.email}
                    />
                </Field>
                <Field label="Kata sandi baru" htmlFor="password" error={form.errors.password}>
                    <PasswordInput
                        id="password"
                        autoComplete="new-password"
                        autoFocus
                        required
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        invalid={!!form.errors.password}
                    />
                    <PasswordRules value={form.data.password} />
                </Field>
                <Field
                    label="Ulangi kata sandi"
                    htmlFor="password_confirmation"
                    error={form.errors.password_confirmation}
                >
                    <PasswordInput
                        id="password_confirmation"
                        autoComplete="new-password"
                        required
                        value={form.data.password_confirmation}
                        onChange={(e) => form.setData('password_confirmation', e.target.value)}
                    />
                </Field>
                <Button type="submit" variant="primary" size="lg" className="w-full" loading={form.processing}>
                    Simpan kata sandi
                </Button>
            </form>
        </>
    );
}

ResetPassword.layout = (page: ReactNode) => <AuthLayout>{page}</AuthLayout>;

export default ResetPassword;
