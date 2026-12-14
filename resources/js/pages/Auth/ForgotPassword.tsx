import { Link, useForm } from '@inertiajs/react';
import { Mail } from 'lucide-react';
import type { FormEvent, ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import { Field, Input } from '@/components/ui/form';
import AuthLayout from '@/layouts/auth-layout';

function ForgotPassword() {
    const form = useForm({ email: '' });

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/forgot-password', { onSuccess: () => form.reset('email') });
    };

    return (
        <>
            <p className="eyebrow text-accent">Pemulihan</p>
            <h1 className="display mt-3 text-[2.6rem]">Lupa kata sandi?</h1>
            <p className="mt-3 text-[15px] leading-relaxed text-muted">
                Masukkan email akun Anda. Kami kirim tautan untuk membuat kata sandi baru.
            </p>

            <form onSubmit={submit} className="mt-9 space-y-5" noValidate>
                <Field label="Email" htmlFor="email" error={form.errors.email}>
                    <Input
                        id="email"
                        type="email"
                        autoComplete="email"
                        autoFocus
                        required
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        invalid={!!form.errors.email}
                    />
                </Field>
                <Button type="submit" variant="primary" size="lg" className="w-full" loading={form.processing}>
                    <Mail className="size-4" /> Kirim tautan
                </Button>
            </form>

            <p className="mt-8 text-sm text-muted">
                Ingat kata sandinya?{' '}
                <Link href="/login" className="font-medium text-ink underline underline-offset-4 hover:text-accent">
                    Kembali masuk
                </Link>
            </p>
        </>
    );
}

ForgotPassword.layout = (page: ReactNode) => <AuthLayout>{page}</AuthLayout>;

export default ForgotPassword;
