import { Link, router } from '@inertiajs/react';
import { Search, X } from 'lucide-react';
import { useEffect, useRef, useState, type ReactNode } from 'react';
import { PostCard } from '@/components/post-card';
import { Pagination } from '@/components/ui/pagination';
import { EmptyState } from '@/components/ui/feedback';
import { Reveal } from '@/components/reveal';
import { useDebouncedCallback } from '@/hooks/use-debounced-callback';
import PublicLayout from '@/layouts/public-layout';
import { cn } from '@/lib/utils';
import type { CategoryCount, Paged, PostCardData, Ref, TagCount } from '@/types';

interface Props {
    posts: Paged<PostCardData>;
    filters: { q: string; category: string; tag: string };
    categories: CategoryCount[];
    tags: TagCount[];
    activeCategory: Ref | null;
    activeTag: Ref | null;
}

function Index({ posts, filters, categories, tags, activeCategory, activeTag }: Props) {
    const [q, setQ] = useState(filters.q);
    const input = useRef<HTMLInputElement>(null);

    useEffect(() => {
        if (window.location.hash === '#cari') {
            input.current?.focus();
        }
    }, []);

    const search = useDebouncedCallback((value: string) => {
        router.get(
            '/blog',
            { q: value || undefined, category: filters.category || undefined, tag: filters.tag || undefined },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    }, 320);

    const heading = filters.q
        ? `Hasil untuk “${filters.q}”`
        : activeCategory
          ? activeCategory.name
          : activeTag
            ? `#${activeTag.name}`
            : 'Semua tulisan';

    return (
        <div className="mx-auto max-w-[1180px] px-5 pt-14 sm:px-8 sm:pt-20">
            <header className="max-w-3xl">
                <p className="eyebrow text-accent">
                    {filters.q ? 'Pencarian' : activeCategory ? 'Kategori' : activeTag ? 'Tag' : 'Arsip'}
                </p>
                <h1 className="display mt-3 text-[clamp(2.4rem,6vw,4.2rem)] text-balance">{heading}</h1>
                <p className="mt-4 text-[15px] text-muted">
                    {posts.meta.total === 0 ? 'Belum ada tulisan yang cocok.' : `${posts.meta.total} tulisan`}
                </p>
            </header>

            <div className="mt-10 flex flex-col gap-6">
                <div className="relative max-w-xl">
                    <Search
                        className="pointer-events-none absolute top-1/2 left-4 size-[18px] -translate-y-1/2 text-muted"
                        aria-hidden
                    />
                    <input
                        ref={input}
                        id="cari"
                        type="search"
                        value={q}
                        onChange={(event) => {
                            setQ(event.target.value);
                            search(event.target.value);
                        }}
                        placeholder="Cari judul, ringkasan, atau isi…"
                        aria-label="Cari tulisan"
                        maxLength={80}
                        className="h-12 w-full rounded-xl border border-line-strong bg-surface pr-11 pl-12 text-[15px] transition-[border-color,box-shadow] placeholder:text-muted/70 focus:border-accent focus:ring-4 focus:ring-accent/15 focus:outline-none"
                    />
                    {q && (
                        <button
                            type="button"
                            onClick={() => {
                                setQ('');
                                search('');
                                input.current?.focus();
                            }}
                            aria-label="Hapus pencarian"
                            className="absolute top-1/2 right-2.5 grid size-8 -translate-y-1/2 place-items-center rounded-md text-muted hover:bg-sunken hover:text-ink"
                        >
                            <X className="size-4" />
                        </button>
                    )}
                </div>

                {categories.length > 0 && (
                    <nav
                        aria-label="Kategori"
                        className="-mx-5 flex gap-2 overflow-x-auto px-5 pb-1 sm:mx-0 sm:flex-wrap sm:overflow-visible sm:px-0"
                    >
                        <Chip href="/blog" active={!filters.category && !filters.tag && !filters.q}>
                            Semua
                        </Chip>
                        {categories.map((category) => (
                            <Chip
                                key={category.id}
                                href={`/blog?category=${category.slug}`}
                                active={filters.category === category.slug}
                            >
                                {category.name}
                                <span className="ml-1.5 font-mono text-[11px] opacity-60">{category.posts}</span>
                            </Chip>
                        ))}
                    </nav>
                )}
            </div>

            {posts.data.length > 0 ? (
                <>
                    <div className="mt-14 grid gap-x-8 gap-y-14 sm:grid-cols-2 lg:grid-cols-3">
                        {posts.data.map((post, i) => (
                            <PostCard key={post.id} post={post} index={i % 3} />
                        ))}
                    </div>
                    <Pagination meta={posts.meta} className="mt-16" />
                </>
            ) : (
                <EmptyState
                    className="mt-10"
                    icon={<Search />}
                    title="Tidak ada hasil"
                    description="Coba kata kunci lain, atau lihat semua tulisan."
                    action={
                        <Link href="/blog" className="text-sm font-medium text-accent underline underline-offset-4">
                            Lihat semua tulisan
                        </Link>
                    }
                />
            )}

            {tags.length > 0 && (
                <Reveal className="mt-24 border-t border-line pt-10">
                    <h2 className="eyebrow">Tag populer</h2>
                    <ul className="mt-5 flex flex-wrap gap-2">
                        {tags.map((tag) => (
                            <li key={tag.slug}>
                                <Link
                                    href={`/blog?tag=${tag.slug}`}
                                    className={cn(
                                        'inline-flex items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-sm transition-colors',
                                        filters.tag === tag.slug
                                            ? 'border-ink bg-ink text-paper'
                                            : 'border-line-strong text-ink-soft hover:border-ink hover:text-ink',
                                    )}
                                >
                                    <span className="text-accent">#</span>
                                    {tag.name}
                                </Link>
                            </li>
                        ))}
                    </ul>
                </Reveal>
            )}
        </div>
    );
}

function Chip({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
    return (
        <Link
            href={href}
            aria-current={active ? 'true' : undefined}
            className={cn(
                'inline-flex shrink-0 items-center rounded-full border px-4 py-1.5 text-sm font-medium transition-colors',
                active
                    ? 'border-ink bg-ink text-paper'
                    : 'border-line-strong text-ink-soft hover:border-ink hover:text-ink',
            )}
        >
            {children}
        </Link>
    );
}

Index.layout = (page: ReactNode) => <PublicLayout>{page}</PublicLayout>;

export default Index;
