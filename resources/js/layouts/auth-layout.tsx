import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import { motion } from 'motion/react';
import type { ReactNode } from 'react';
import { CoverArt } from '@/components/cover-art';
import { Logo } from '@/components/logo';
import { ThemeToggle } from '@/components/theme-toggle';
import { Toaster } from '@/components/ui/toaster';
import { useSite } from '@/hooks/use-auth';

export default function AuthLayout({ children }: { children: ReactNode }) {
    const site = useSite();

    return (
        <div className="grid min-h-dvh lg:grid-cols-[1.05fr_1fr]">
            <aside className="relative hidden overflow-hidden bg-ink lg:block" aria-hidden>
                <motion.div
                    initial={{ scale: 1.12, opacity: 0 }}
                    animate={{ scale: 1, opacity: 1 }}
                    transition={{ duration: 1.6, ease: [0.16, 1, 0.3, 1] }}
                    className="absolute inset-0"
                >
                    <CoverArt seed="tinta-masuk-2" className="size-full" />
                </motion.div>
                <div className="absolute inset-0 bg-linear-to-t from-ink/90 via-ink/25 to-transparent" />
                <div className="absolute inset-x-0 bottom-0 p-12">
                    <motion.p
                        initial={{ opacity: 0, y: 24 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ delay: 0.5, duration: 1, ease: [0.16, 1, 0.3, 1] }}
                        className="display max-w-md text-[2.6rem] text-balance text-[#f5f1e8]"
                    >
                        {site.tagline}
                    </motion.p>
                    <p className="mt-4 max-w-sm text-sm leading-relaxed text-[#f5f1e8]/70">{site.description}</p>
                </div>
            </aside>

            <div className="flex min-h-dvh flex-col px-6 py-6 sm:px-12">
                <div className="flex items-center justify-between">
                    <Link href="/" aria-label={`${site.name}, ke beranda`}>
                        <Logo name={site.name} src={site.logo_url} />
                    </Link>
                    <ThemeToggle />
                </div>

                <motion.div
                    initial={{ opacity: 0, y: 16 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.6, ease: [0.16, 1, 0.3, 1] }}
                    className="mx-auto flex w-full max-w-104 flex-1 flex-col justify-center py-12"
                >
                    {children}
                </motion.div>

                <Link
                    href="/"
                    className="inline-flex items-center gap-1.5 self-start text-[13px] text-muted transition-colors hover:text-ink"
                >
                    <ArrowLeft className="size-3.5" /> Kembali ke beranda
                </Link>
            </div>
            <Toaster />
        </div>
    );
}
