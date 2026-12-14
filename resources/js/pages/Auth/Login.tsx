import { Link, useForm } from '@inertiajs/react';
import { LogIn } from 'lucide-react';
import type { FormEvent, ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import { Checkbox, Field, Input, PasswordInput } from '@/components/ui/form';
import { useSite } from '@/hooks/use-auth';
import AuthLayout from '@/layouts/auth-layout';

function Login() {
    const site = useSite();
    const form = useForm({ email: '', password: '', remember: false });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    };

    return (
        <>
            <p className="eyebrow text-accent">Masuk</p>
            <h1 className="display mt-3 text-[2.6rem]">Selamat datang kembali</h1>
            <p className="mt-3 text-[15px] leading-relaxed text-muted">
                Masuk untuk mengelola tulisan, media, dan pengaturan {site.name}.
            </p>

            <form onSubmit={submit} className="mt-9 space-y-5" noValidate>
                <Field label="Email" htmlFor="email" error={form.errors.email}>
                    <Input
                        id="email"
                        type="email"
                        autoComplete="username"
                        autoFocus
                        required
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        invalid={!!form.errors.email}
                        placeholder="nama@contoh.com"
                    />
                </Field>
                <Field label="Kata sandi" htmlFor="password" error={form.errors.password}>
                    <PasswordInput
                        id="password"
                        autoComplete="current-password"
                        required
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        invalid={!!form.errors.password}
                    />
                </Field>
                <div className="flex items-center justify-between gap-4">
                    <Checkbox
                        label="Ingat saya"
                        checked={form.data.remember}
                        onChange={(e) => form.setData('remember', e.target.checked)}
                    />
                    <Link
                        href="/forgot-password"
                        className="text-sm font-medium text-accent underline-offset-4 hover:underline"
                    >
                        Lupa kata sandi?
                    </Link>
                </div>
                <Button type="submit" variant="primary" size="lg" className="w-full" loading={form.processing}>
                    <LogIn className="size-4" /> Masuk
                </Button>
            </form>

            {site.allow_registration && (
                <p className="mt-8 text-sm text-muted">
                    Belum punya akun?{' '}
                    <Link
                        href="/register"
                        className="font-medium text-ink underline underline-offset-4 hover:text-accent"
                    >
                        Daftar
                    </Link>
                </p>
            )}
        </>
    );
}

Login.layout = (page: ReactNode) => <AuthLayout>{page}</AuthLayout>;

export default Login;
