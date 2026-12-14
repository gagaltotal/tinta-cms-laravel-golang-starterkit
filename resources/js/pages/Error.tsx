import { Link, usePage } from '@inertiajs/react';
import { motion } from 'motion/react';
import type { ReactNode } from 'react';
import { ButtonLink } from '@/components/ui/button';
import AdminLayout from '@/layouts/admin-layout';
import PublicLayout from '@/layouts/public-layout';
import type { SharedProps } from '@/types';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const titles: Record<number, { title: string; text: string }> = {
    401: { title: 'Silakan masuk dulu', text: 'Halaman ini hanya untuk pengguna yang sudah masuk.' },
    403: { title: 'Akses ditolak', text: 'Akun Anda tidak memiliki izin untuk membuka halaman ini.' },
    404: {
        title: 'Halaman tidak ditemukan',
        text: 'Alamatnya mungkin salah, atau halamannya sudah dipindahkan atau dihapus.',
    },
    419: { title: 'Sesi kedaluwarsa', text: 'Muat ulang halaman, lalu coba lagi.' },
    429: { title: 'Terlalu banyak permintaan', text: 'Tunggu sebentar sebelum mencoba lagi.' },
    500: { title: 'Ada yang salah di server', text: 'Ini bukan salah Anda. Coba lagi beberapa saat lagi.' },
    503: { title: 'Sedang dalam pemeliharaan', text: 'Kami segera kembali.' },
};

function ErrorPage({ error }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const copy = titles[error.status] ?? { title: 'Terjadi kesalahan', text: error.message };
    // The server's own message on a 403 is more specific than the general one.
    const text = error.status === 403 && error.message && error.message !== 'Forbidden' ? error.message : copy.text;

    return (
        <div className="mx-auto flex min-h-[60vh] max-w-295 flex-col justify-center px-5 py-20 sm:px-8">
            <motion.p
                initial={{ opacity: 0, y: 30 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.9, ease: [0.16, 1, 0.3, 1] }}
                className="display text-[clamp(6rem,22vw,14rem)] leading-[0.85] text-accent"
                aria-hidden
            >
                {error.status}
            </motion.p>
            <h1 className="display mt-6 text-[2.4rem] text-balance">{copy.title}</h1>
            <p className="mt-3 max-w-lg text-lg leading-relaxed text-muted">{text}</p>
            <div className="mt-8 flex flex-wrap gap-3">
                <ButtonLink href="/" variant="primary">
                    Ke beranda
                </ButtonLink>
                {error.status === 401 || !auth ? (
                    <ButtonLink href="/login" variant="secondary">
                        Masuk
                    </ButtonLink>
                ) : (
                    <Link
                        href="/admin"
                        className="inline-flex h-10 items-center px-3 text-sm font-medium text-ink-soft hover:text-ink"
                    >
                        Ke dasbor
                    </Link>
                )}
            </div>
        </div>
    );
}

function ErrorLayout({ children }: { children: ReactNode }) {
    const { url, props } = usePage<SharedProps>();
    const admin = props.auth && url.startsWith('/admin');

    return admin ? <AdminLayout>{children}</AdminLayout> : <PublicLayout>{children}</PublicLayout>;
}

ErrorPage.layout = (page: ReactNode) => <ErrorLayout>{page}</ErrorLayout>;

export default ErrorPage;
