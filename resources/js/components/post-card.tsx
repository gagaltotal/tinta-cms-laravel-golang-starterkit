import { Link } from '@inertiajs/react';
import { ArrowUpRight } from 'lucide-react';
import { motion } from 'motion/react';
import { cn, formatDate } from '@/lib/utils';
import type { PostCardData } from '@/types';
import { CoverArt } from './cover-art';
import { Reveal } from './reveal';

export function PostCover({ post, className }: { post: PostCardData; className?: string }) {
    return (
        <div className={cn('relative overflow-hidden rounded-xl bg-sunken', className)}>
            <div className="size-full transition-transform duration-900 ease-out-expo group-hover:scale-[1.045]">
                {post.cover ? (
                    <img
                        src={post.cover.url}
                        alt={post.cover.alt}
                        width={post.cover.width ?? undefined}
                        height={post.cover.height ?? undefined}
                        loading="lazy"
                        decoding="async"
                        className="size-full object-cover"
                    />
                ) : (
                    <CoverArt seed={post.slug} className="size-full" />
                )}
            </div>
            <span
                className="pointer-events-none absolute inset-0 rounded-xl ring-1 ring-inset ring-ink/10"
                aria-hidden
            />
        </div>
    );
}

export function PostMeta({ post, className }: { post: PostCardData; className?: string }) {
    return (
        <p className={cn('flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[13px] text-muted', className)}>
            {post.published_at && <time dateTime={post.published_at}>{formatDate(post.published_at)}</time>}
            <span aria-hidden>·</span>
            <span>{post.reading_minutes} menit baca</span>
        </p>
    );
}

interface PostCardProps {
    post: PostCardData;
    variant?: 'default' | 'large' | 'row';
    index?: number;
}

/** A post in a list. The whole card is one link. */
export function PostCard({ post, variant = 'default', index = 0 }: PostCardProps) {
    const href = `/blog/${post.slug}`;

    if (variant === 'row') {
        return (
            <Reveal delay={Math.min(index, 6) * 0.04}>
                <Link
                    href={href}
                    className="group grid grid-cols-[1fr_auto] items-start gap-5 border-t border-line py-6 sm:grid-cols-[1fr_11rem]"
                >
                    <div className="min-w-0">
                        {post.category && <span className="eyebrow text-accent">{post.category.name}</span>}
                        <h3 className="display mt-1.5 text-[1.6rem] text-balance">
                            <span className="draw-underline">{post.title}</span>
                        </h3>
                        <p className="mt-2 line-clamp-2 max-w-2xl text-[15px] leading-relaxed text-muted">
                            {post.excerpt}
                        </p>
                        <PostMeta post={post} className="mt-3" />
                    </div>
                    <PostCover post={post} className="aspect-4/3 w-28 sm:w-44" />
                </Link>
            </Reveal>
        );
    }

    const large = variant === 'large';

    return (
        <Reveal delay={Math.min(index, 6) * 0.07}>
            <Link href={href} className="group block">
                <PostCover post={post} className={large ? 'aspect-16/10' : 'aspect-4/3'} />
                <div className="mt-4">
                    <div className="flex items-center justify-between gap-3">
                        {post.category ? <span className="eyebrow text-accent">{post.category.name}</span> : <span />}
                        <motion.span
                            className="text-muted opacity-0 transition-opacity duration-300 group-hover:opacity-100"
                            aria-hidden
                        >
                            <ArrowUpRight className="size-4" />
                        </motion.span>
                    </div>
                    <h3 className={cn('display mt-1.5 text-balance', large ? 'text-[2rem]' : 'text-[1.45rem]')}>
                        <span className="draw-underline">{post.title}</span>
                    </h3>
                    <p
                        className={cn(
                            'mt-2 line-clamp-2 leading-relaxed text-muted',
                            large ? 'text-base' : 'text-[15px]',
                        )}
                    >
                        {post.excerpt}
                    </p>
                    <PostMeta post={post} className="mt-3" />
                </div>
            </Link>
        </Reveal>
    );
}
