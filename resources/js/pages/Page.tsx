import { Eye } from 'lucide-react';
import { motion } from 'motion/react';
import type { ReactNode } from 'react';
import { Markdown } from '@/components/markdown';
import PublicLayout from '@/layouts/public-layout';
import { formatDate } from '@/lib/utils';

interface Props {
    page: { id: number; title: string; slug: string; content: string; updated_at: string };
    preview: boolean;
}

function Page({ page, preview }: Props) {
    return (
        <>
            {preview && (
                <div className="border-b border-warning/30 bg-warning-soft">
                    <p className="mx-auto flex max-w-295 items-center gap-2 px-5 py-2.5 text-[13px] font-medium text-warning sm:px-8">
                        <Eye className="size-4" /> Pratinjau: halaman ini masih berupa draf.
                    </p>
                </div>
            )}
            <article className="mx-auto max-w-180 px-5 pt-14 sm:px-8 sm:pt-20">
                <p className="eyebrow text-accent">Halaman</p>
                <motion.h1
                    initial={{ opacity: 0, y: 18 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ duration: 0.8, ease: [0.16, 1, 0.3, 1] }}
                    className="display mt-3 text-[clamp(2.4rem,6vw,4rem)] text-balance"
                >
                    {page.title}
                </motion.h1>
                <p className="mt-4 text-[13px] text-muted">Diperbarui {formatDate(page.updated_at)}</p>
                <div className="mt-10">
                    <Markdown>{page.content}</Markdown>
                </div>
            </article>
        </>
    );
}

Page.layout = (page: ReactNode) => <PublicLayout>{page}</PublicLayout>;

export default Page;
