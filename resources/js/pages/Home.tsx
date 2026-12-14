import { Link } from '@inertiajs/react';
import { ArrowRight, PenLine, Rss } from 'lucide-react';
import { motion } from 'motion/react';
import type { ReactNode } from 'react';
import { PostCard, PostCover, PostMeta } from '@/components/post-card';
import { Reveal, WordReveal } from '@/components/reveal';
import { ButtonLink } from '@/components/ui/button';
import { EmptyState } from '@/components/ui/feedback';
import { useAuth, useSite } from '@/hooks/use-auth';
import PublicLayout from '@/layouts/public-layout';
import type { CategoryCount, PostCardData } from '@/types';

interface Props {
    featured: PostCardData | null;
    latest: PostCardData[];
    categories: CategoryCount[];
    total: number;
}

function Home({ featured, latest, categories, total }: Props) {
    const site = useSite();
    const { can } = useAuth();
    const [lead, second, third, ...rest] = latest;

    return (
        <>
            <section className="mx-auto max-w-295 px-5 pt-14 pb-20 sm:px-8 sm:pt-20 lg:pt-24">
                <div className="grid items-center gap-14 lg:grid-cols-12 lg:gap-10">
                    <div className="lg:col-span-7">
                        <motion.p
                            initial={{ opacity: 0, y: 8 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ duration: 0.6 }}
                            className="eyebrow flex items-center gap-2.5"
                        >
                            <span className="size-1.5 animate-pulse-dot rounded-full bg-accent" aria-hidden />
                            {site.name} · {total} tulisan
                        </motion.p>
                        <h1 className="display mt-6 text-[clamp(2.9rem,7.4vw,5.5rem)] leading-[0.98] text-balance">
                            <WordReveal text={site.tagline} accentLast delay={0.1} />
                        </h1>
                        <motion.p
                            initial={{ opacity: 0, y: 14 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ delay: 0.55, duration: 0.8, ease: [0.16, 1, 0.3, 1] }}
                            className="mt-7 max-w-md font-serif text-xl leading-relaxed text-ink-soft"
                        >
                            {site.description}
                        </motion.p>
                        <motion.div
                            initial={{ opacity: 0, y: 14 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ delay: 0.7, duration: 0.8, ease: [0.16, 1, 0.3, 1] }}
                            className="mt-9 flex flex-wrap items-center gap-3"
                        >
                            <ButtonLink href="/blog" size="lg" variant="primary" className="group">
                                Baca semua tulisan
                                <ArrowRight className="size-4 transition-transform duration-300 group-hover:translate-x-1" />
                            </ButtonLink>
                            <a
                                href="/feed.xml"
                                className="inline-flex h-12 items-center gap-2 rounded-lg px-4 text-[15px] font-medium text-ink-soft transition-colors hover:bg-sunken hover:text-ink"
                            >
                                <Rss className="size-4" /> Langganan RSS
                            </a>
                        </motion.div>
                    </div>

                    <motion.div
                        initial={{ opacity: 0, y: 30, rotate: 1.5 }}
                        animate={{ opacity: 1, y: 0, rotate: 0 }}
                        transition={{ delay: 0.3, duration: 1.1, ease: [0.16, 1, 0.3, 1] }}
                        className="lg:col-span-5"
                    >
                        {featured ? (
                            <Link href={`/blog/${featured.slug}`} className="group block">
                                <div className="relative">
                                    <PostCover post={featured} className="aspect-5/6 rounded-2xl" />
                                    <span className="absolute top-4 left-4 rounded-full bg-paper px-3 py-1 font-mono text-[10.5px] font-medium tracking-[0.12em] text-ink uppercase shadow-sm">
                                        Pilihan
                                    </span>
                                </div>
                                <div className="mt-5">
                                    {featured.category && (
                                        <span className="eyebrow text-accent">{featured.category.name}</span>
                                    )}
                                    <h2 className="display mt-1.5 text-[1.9rem] text-balance">
                                        <span className="draw-underline">{featured.title}</span>
                                    </h2>
                                    <PostMeta post={featured} className="mt-2.5" />
                                </div>
                            </Link>
                        ) : (
                            <div className="rounded-2xl border border-dashed border-line-strong p-8">
                                <EmptyState
                                    icon={<PenLine />}
                                    title="Belum ada tulisan"
                                    description="Tulisan pertama akan tampil di sini."
                                    action={
                                        can('posts.create') && (
                                            <ButtonLink href="/admin/posts/create" variant="accent">
                                                Tulis sekarang
                                            </ButtonLink>
                                        )
                                    }
                                />
                            </div>
                        )}
                    </motion.div>
                </div>
            </section>

            {categories.length > 0 && (
                <section aria-label="Topik" className="border-y border-line bg-surface/60">
                    <div className="mx-auto flex max-w-295 flex-wrap items-baseline gap-x-10 gap-y-3 px-5 py-7 sm:px-8">
                        <span className="eyebrow">Jelajahi topik</span>
                        {categories.map((category) => (
                            <Link
                                key={category.id}
                                href={`/blog?category=${category.slug}`}
                                className="group inline-flex items-baseline gap-1.5"
                            >
                                <span className="display text-[1.7rem] transition-colors group-hover:text-accent">
                                    {category.name}
                                </span>
                                <sup className="font-mono text-[11px] text-muted">{category.posts}</sup>
                            </Link>
                        ))}
                    </div>
                </section>
            )}

            {latest.length > 0 && (
                <section className="mx-auto max-w-295 px-5 pt-20 sm:px-8">
                    <Reveal className="mb-10 flex items-end justify-between gap-6">
                        <div>
                            <p className="eyebrow text-accent">Terbaru</p>
                            <h2 className="display mt-2 text-[2.4rem]">Dari meja tulis</h2>
                        </div>
                        <Link
                            href="/blog"
                            className="group hidden items-center gap-1.5 text-sm font-medium text-ink-soft hover:text-accent sm:inline-flex"
                        >
                            Lihat semua <ArrowRight className="size-4 transition-transform group-hover:translate-x-1" />
                        </Link>
                    </Reveal>

                    <div className="grid gap-x-10 gap-y-12 lg:grid-cols-12">
                        {lead && (
                            <div className="lg:col-span-7">
                                <PostCard post={lead} variant="large" />
                            </div>
                        )}
                        {(second || third) && (
                            <div className="lg:col-span-5 lg:-mt-6">
                                {second && <PostCard post={second} variant="row" index={1} />}
                                {third && <PostCard post={third} variant="row" index={2} />}
                            </div>
                        )}
                    </div>

                    {rest.length > 0 && (
                        <div className="mt-14 grid gap-x-8 gap-y-12 sm:grid-cols-2 lg:grid-cols-3">
                            {rest.map((post, i) => (
                                <PostCard key={post.id} post={post} index={i} />
                            ))}
                        </div>
                    )}
                </section>
            )}
        </>
    );
}

Home.layout = (page: ReactNode) => <PublicLayout>{page}</PublicLayout>;

export default Home;
