import { Link, useForm } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { PasswordRules } from '@/components/password-rules';
import { Button } from '@/components/ui/button';
import { Field, Input, PasswordInput } from '@/components/ui/form';
import AuthLayout from '@/layouts/auth-layout';

function Register() {
    const form = useForm({ name: '', email: '', password: '', password_confirmation: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/register', { onFinish: () => form.reset('password', 'password_confirmation') });
    };

    return (
        <>
            <p className="eyebrow text-accent">Daftar</p>
            <h1 className="display mt-3 text-[2.6rem]">Buat akun</h1>
            <p className="mt-3 text-[15px] leading-relaxed text-muted">
                Akun baru berstatus anggota. Pengelola situs dapat memberi peran tambahan.
            </p>

            <form onSubmit={submit} className="mt-9 space-y-5" noValidate>
                <Field label="Nama" htmlFor="name" error={form.errors.name}>
                    <Input
                        id="name"
                        autoComplete="name"
                        autoFocus
                        required
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        invalid={!!form.errors.name}
                    />
                </Field>
                <Field label="Email" htmlFor="email" error={form.errors.email}>
                    <Input
                        id="email"
                        type="email"
                        autoComplete="email"
                        required
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        invalid={!!form.errors.email}
                    />
                </Field>
                <Field label="Kata sandi" htmlFor="password" error={form.errors.password}>
                    <PasswordInput
                        id="password"
                        autoComplete="new-password"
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
                    Buat akun
                </Button>
            </form>

            <p className="mt-8 text-sm text-muted">
                Sudah punya akun?{' '}
                <Link href="/login" className="font-medium text-ink underline underline-offset-4 hover:text-accent">
                    Masuk
                </Link>
            </p>
        </>
    );
}

Register.layout = (page: ReactNode) => <AuthLayout>{page}</AuthLayout>;

export default Register;
