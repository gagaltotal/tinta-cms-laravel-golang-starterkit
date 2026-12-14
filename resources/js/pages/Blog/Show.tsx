import { Link } from '@inertiajs/react';
import { ArrowLeft, Check, Eye, Link2 } from 'lucide-react';
import { motion, useScroll, useSpring } from 'motion/react';
import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { CoverArt } from '@/components/cover-art';
import { extractHeadings, Markdown } from '@/components/markdown';
import { PostCard } from '@/components/post-card';
import { Reveal } from '@/components/reveal';
import { Avatar } from '@/components/ui/feedback';
import PublicLayout from '@/layouts/public-layout';
import { cn, formatDate } from '@/lib/utils';
import type { PostCardData, PostDetailData } from '@/types';

interface Props {
    post: PostDetailData;
    related: PostCardData[];
    preview: boolean;
}

function ReadingProgress({ target }: { target: React.RefObject<HTMLElement | null> }) {
    const { scrollYProgress } = useScroll({ target, offset: ['start 80px', 'end 60%'] });
    const scaleX = useSpring(scrollYProgress, { stiffness: 140, damping: 28, mass: 0.4 });

    return (
        <motion.div
            aria-hidden
            style={{ scaleX }}
            className="fixed inset-x-0 top-0 z-[60] h-[3px] origin-left bg-accent"
        />
    );
}

function Toc({ headings }: { headings: ReturnType<typeof extractHeadings> }) {
    const [active, setActive] = useState(headings[0]?.id ?? '');

    useEffect(() => {
        const elements = headings.map((h) => document.getElementById(h.id)).filter((el): el is HTMLElement => !!el);
        const observer = new IntersectionObserver(
            (entries) => {
                const visible = entries
                    .filter((e) => e.isIntersecting)
                    .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
                if (visible[0]) {
                    setActive(visible[0].target.id);
                }
            },
            { rootMargin: '-90px 0px -65% 0px' },
        );
        elements.forEach((el) => observer.observe(el));

        return () => observer.disconnect();
    }, [headings]);

    return (
        <nav aria-label="Daftar isi" className="sticky top-28">
            <p className="eyebrow mb-4">Di tulisan ini</p>
            <ul className="space-y-1 border-l border-line">
                {headings.map((heading) => (
                    <li key={heading.id}>
                        <a
                            href={`#${heading.id}`}
                            className={cn(
                                '-ml-px block border-l-2 py-1 text-[13.5px] leading-snug transition-colors',
                                heading.depth === 3 ? 'pl-7' : 'pl-4',
                                active === heading.id
                                    ? 'border-accent font-medium text-ink'
                                    : 'border-transparent text-muted hover:text-ink',
                            )}
                        >
                            {heading.text}
                        </a>
                    </li>
                ))}
            </ul>
        </nav>
    );
}

function Show({ post, related, preview }: Props) {
    const article = useRef<HTMLElement>(null);
    const [copied, setCopied] = useState(false);
    const headings = useMemo(() => extractHeadings(post.content), [post.content]);

    const copy = async () => {
        try {
            await navigator.clipboard.writeText(window.location.origin + window.location.pathname);
            setCopied(true);
            setTimeout(() => setCopied(false), 2200);
        } catch {
            // The clipboard can be blocked; the address bar still has the link.
        }
    };

    return (
        <>
            <ReadingProgress target={article} />

            {preview && (
                <div className="border-b border-warning/30 bg-warning-soft">
                    <p className="mx-auto flex max-w-[1180px] items-center gap-2 px-5 py-2.5 text-[13px] font-medium text-warning sm:px-8">
                        <Eye className="size-4" /> Pratinjau: tulisan ini belum terbit dan tidak terlihat oleh
                        pengunjung.
                    </p>
                </div>
            )}

            <article ref={article}>
                <header className="mx-auto max-w-[820px] px-5 pt-12 sm:px-8 sm:pt-16">
                    <nav aria-label="Jejak" className="flex items-center gap-2 text-[13px] text-muted">
                        <Link href="/blog" className="inline-flex items-center gap-1 transition-colors hover:text-ink">
                            <ArrowLeft className="size-3.5" /> Blog
                        </Link>
                        {post.category && (
                            <>
                                <span aria-hidden>/</span>
                                <Link
                                    href={`/blog?category=${post.category.slug}`}
                                    className="eyebrow text-accent hover:underline"
                                >
                                    {post.category.name}
                                </Link>
                            </>
                        )}
                    </nav>

                    <motion.h1
                        initial={{ opacity: 0, y: 22 }}
                        animate={{ opacity: 1, y: 0 }}
                        transition={{ duration: 0.9, ease: [0.16, 1, 0.3, 1] }}
                        className="display mt-6 text-[clamp(2.5rem,6.2vw,4.4rem)] text-balance"
                    >
                        {post.title}
                    </motion.h1>

                    {post.excerpt && (
                        <p className="mt-6 max-w-2xl font-serif text-[1.45rem] leading-snug text-muted italic">
                            {post.excerpt}
                        </p>
                    )}

                    <div className="mt-8 flex flex-wrap items-center justify-between gap-4 border-y border-line py-4">
                        <div className="flex items-center gap-3">
                            {post.author && <Avatar initials={post.author.initials} />}
                            <div className="leading-tight">
                                <p className="text-sm font-medium text-ink">{post.author?.name ?? 'Tanpa nama'}</p>
                                <p className="mt-0.5 text-[13px] text-muted">
                                    {post.published_at && (
                                        <time dateTime={post.published_at}>{formatDate(post.published_at)}</time>
                                    )}
                                    <span aria-hidden> · </span>
                                    {post.reading_minutes} menit baca
                                </p>
                            </div>
                        </div>
                        <button
                            type="button"
                            onClick={copy}
                            className="inline-flex h-9 items-center gap-2 rounded-lg border border-line-strong px-3.5 text-[13px] font-medium text-ink-soft transition-colors hover:bg-sunken"
                        >
                            {copied ? <Check className="size-3.5 text-success" /> : <Link2 className="size-3.5" />}
                            {copied ? 'Tautan disalin' : 'Salin tautan'}
                        </button>
                    </div>
                </header>

                <motion.div
                    initial={{ opacity: 0, scale: 0.985 }}
                    animate={{ opacity: 1, scale: 1 }}
                    transition={{ delay: 0.2, duration: 1, ease: [0.16, 1, 0.3, 1] }}
                    className="mx-auto mt-10 max-w-[1040px] px-5 sm:px-8"
                >
                    <div className="aspect-[16/8] overflow-hidden rounded-2xl bg-sunken ring-1 ring-ink/10 ring-inset">
                        {post.cover ? (
                            <img
                                src={post.cover.url}
                                alt={post.cover.alt}
                                width={post.cover.width ?? undefined}
                                height={post.cover.height ?? undefined}
                                className="size-full object-cover"
                            />
                        ) : (
                            <CoverArt seed={post.slug} className="size-full" />
                        )}
                    </div>
                </motion.div>

                <div className="mx-auto mt-14 grid max-w-[1180px] gap-12 px-5 sm:px-8 lg:grid-cols-[1fr_minmax(0,43rem)_1fr]">
                    <div className="hidden lg:block" />
                    <div className="drop-cap min-w-0">
                        <Markdown>{post.content}</Markdown>

                        {post.tags.length > 0 && (
                            <ul className="mt-14 flex flex-wrap gap-2 border-t border-line pt-8" aria-label="Tag">
                                {post.tags.map((tag) => (
                                    <li key={tag.id}>
                                        <Link
                                            href={`/blog?tag=${tag.slug}`}
                                            className="inline-flex items-center gap-1 rounded-full border border-line-strong px-3.5 py-1.5 text-sm text-ink-soft transition-colors hover:border-ink hover:text-ink"
                                        >
                                            <span className="text-accent">#</span>
                                            {tag.name}
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        )}

                        {post.author && (
                            <div className="mt-10 flex items-start gap-4 rounded-2xl border border-line bg-surface p-5">
                                <Avatar initials={post.author.initials} size="lg" />
                                <div>
                                    <p className="eyebrow">Ditulis oleh</p>
                                    <p className="display mt-1 text-xl">{post.author.name}</p>
                                    {post.author.bio && (
                                        <p className="mt-1.5 text-sm leading-relaxed text-muted">{post.author.bio}</p>
                                    )}
                                </div>
                            </div>
                        )}
                    </div>
                    <div className="hidden lg:block">{headings.length >= 2 && <Toc headings={headings} />}</div>
                </div>
            </article>

            {related.length > 0 && (
                <section aria-labelledby="terkait" className="mx-auto mt-28 max-w-[1180px] px-5 sm:px-8">
                    <Reveal>
                        <p className="eyebrow text-accent">Lanjut membaca</p>
                        <h2 id="terkait" className="display mt-2 mb-10 text-[2.2rem]">
                            Tulisan terkait
                        </h2>
                    </Reveal>
                    <div className="grid gap-x-8 gap-y-12 sm:grid-cols-2 lg:grid-cols-3">
                        {related.map((item, i) => (
                            <PostCard key={item.id} post={item} index={i} />
                        ))}
                    </div>
                </section>
            )}
        </>
    );
}

Show.layout = (page: ReactNode) => <PublicLayout>{page}</PublicLayout>;

export default Show;
