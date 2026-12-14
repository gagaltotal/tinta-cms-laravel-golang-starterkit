import { Link, router, useForm } from '@inertiajs/react';
import { CalendarClock, ExternalLink, ImagePlus, Save, Send, Trash2 } from 'lucide-react';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { MarkdownEditor } from '@/components/admin/markdown-editor';
import { MediaPicker } from '@/components/admin/media-picker';
import { PageHeader } from '@/components/admin/page-header';
import { TagInput } from '@/components/admin/tag-input';
import { Button } from '@/components/ui/button';
import { Card, CardHeader, StateBadge } from '@/components/ui/feedback';
import { Field, Input, Select, Switch, Textarea } from '@/components/ui/form';
import { ConfirmDialog } from '@/components/ui/overlay';
import { useAuth } from '@/hooks/use-auth';
import { useUnsavedChanges } from '@/hooks/use-unsaved-changes';
import AdminLayout from '@/layouts/admin-layout';
import { cn, formatDate, fromLocalInput, toLocalInput } from '@/lib/utils';
import type { Cover, Option, PostState } from '@/types';

interface FormPost {
    id: number;
    title: string;
    slug: string;
    excerpt: string;
    content: string;
    meta_description: string;
    category_id: number | null;
    cover: Cover | null;
    tags: string[];
    status: 'draft' | 'published';
    state: PostState;
    published_at: string | null;
    featured: boolean;
    updated_at: string;
}

interface Props {
    post: FormPost | null;
    categories: Option[];
    tagOptions: string[];
    canPublish: boolean;
}

function dataOf(post: FormPost | null) {
    return {
        title: post?.title ?? '',
        slug: post?.slug ?? '',
        excerpt: post?.excerpt ?? '',
        content: post?.content ?? '',
        meta_description: post?.meta_description ?? '',
        category_id: (post?.category_id ?? null) as number | null,
        cover_id: (post?.cover?.id ?? null) as number | null,
        tags: post?.tags ?? ([] as string[]),
        status: (post?.status ?? 'draft') as 'draft' | 'published',
        published_at: (post?.published_at ?? null) as string | null,
        featured: post?.featured ?? false,
    };
}

function PostForm({ post, categories, tagOptions, canPublish }: Props) {
    const { can } = useAuth();
    const form = useForm(dataOf(post));
    const [cover, setCover] = useState<Cover | null>(post?.cover ?? null);
    const [picker, setPicker] = useState(false);
    const [confirmDelete, setConfirmDelete] = useState(false);
    const [scheduling, setScheduling] = useState(() => post?.state === 'scheduled');
    const skip = useRef(false);

    // After a save, the server's version (slug, excerpt, dates) becomes the new baseline.
    useEffect(() => {
        if (post) {
            const next = dataOf(post);
            form.setDefaults(next);
            form.setData(next);
            setCover(post.cover);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [post?.updated_at]);

    useUnsavedChanges(form.isDirty, skip);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        skip.current = true;
        const options = { preserveScroll: true, onFinish: () => (skip.current = false) };
        if (post) {
            form.put(`/admin/posts/${post.id}`, options);
        } else {
            form.post('/admin/posts', options);
        }
    };

    const published = form.data.status === 'published';
    const label = !post
        ? published
            ? scheduling
                ? 'Jadwalkan'
                : 'Terbitkan'
            : 'Simpan draf'
        : published
          ? scheduling
              ? 'Simpan jadwal'
              : 'Perbarui'
          : 'Simpan draf';

    return (
        <form onSubmit={submit} noValidate>
            <PageHeader
                eyebrow={post ? 'Edit tulisan' : 'Tulisan baru'}
                title={post ? post.title : 'Tulis sesuatu yang layak dibaca'}
                actions={
                    post && (
                        <Link
                            href={`/blog/${post.slug}`}
                            target="_blank"
                            className="inline-flex h-10 items-center gap-2 rounded-lg border border-line-strong bg-surface px-4 text-sm font-medium hover:bg-sunken"
                        >
                            <ExternalLink className="size-4" /> Pratinjau
                        </Link>
                    )
                }
            />

            <div className="grid gap-6 lg:grid-cols-[1fr_20rem]">
                <div className="min-w-0 space-y-5">
                    <Field label="Judul" htmlFor="title" error={form.errors.title} required>
                        <Input
                            id="title"
                            value={form.data.title}
                            onChange={(e) => form.setData('title', e.target.value)}
                            invalid={!!form.errors.title}
                            maxLength={180}
                            placeholder="Judul yang jelas dan menarik"
                            className="display h-14 text-[1.6rem] font-normal"
                        />
                    </Field>

                    <Field label="Isi tulisan" htmlFor="content" error={form.errors.content} required>
                        <MarkdownEditor
                            id="content"
                            value={form.data.content}
                            onChange={(value) => form.setData('content', value)}
                            invalid={!!form.errors.content}
                            canPickImage={can('media.view')}
                            canUpload={can('media.upload')}
                        />
                    </Field>

                    <Card>
                        <CardHeader
                            title="Ringkasan & SEO"
                            description="Tampil di daftar tulisan dan hasil pencarian."
                        />
                        <div className="space-y-5 p-5">
                            <Field
                                label="Ringkasan"
                                htmlFor="excerpt"
                                error={form.errors.excerpt}
                                hint="Kosongkan agar dibuat otomatis dari isi tulisan."
                            >
                                <Textarea
                                    id="excerpt"
                                    rows={3}
                                    maxLength={500}
                                    value={form.data.excerpt}
                                    onChange={(e) => form.setData('excerpt', e.target.value)}
                                    invalid={!!form.errors.excerpt}
                                />
                            </Field>
                            <Field
                                label="Deskripsi meta"
                                htmlFor="meta_description"
                                error={form.errors.meta_description}
                                hint={`${form.data.meta_description.length}/300 karakter. Dipakai mesin pencari dan pratinjau tautan.`}
                            >
                                <Textarea
                                    id="meta_description"
                                    rows={2}
                                    maxLength={300}
                                    value={form.data.meta_description}
                                    onChange={(e) => form.setData('meta_description', e.target.value)}
                                    invalid={!!form.errors.meta_description}
                                />
                            </Field>
                            <Field
                                label="Slug"
                                htmlFor="slug"
                                error={form.errors.slug}
                                hint="Kosongkan agar dibuat otomatis dari judul."
                            >
                                <div className="flex items-center rounded-lg border border-line-strong bg-surface focus-within:border-accent focus-within:ring-4 focus-within:ring-accent/15">
                                    <span className="pl-3 font-mono text-sm text-muted select-none">/blog/</span>
                                    <input
                                        id="slug"
                                        value={form.data.slug}
                                        onChange={(e) => form.setData('slug', e.target.value)}
                                        maxLength={120}
                                        spellCheck={false}
                                        className="h-10 min-w-0 flex-1 bg-transparent px-1 font-mono text-sm outline-none"
                                    />
                                </div>
                            </Field>
                        </div>
                    </Card>
                </div>

                <aside className="space-y-5 lg:sticky lg:top-24 lg:self-start">
                    <Card>
                        <CardHeader title="Terbitkan" action={post && <StateBadge state={post.state} />} />
                        <div className="space-y-5 p-5">
                            {canPublish ? (
                                <>
                                    <div
                                        role="radiogroup"
                                        aria-label="Status"
                                        className="grid grid-cols-2 gap-1 rounded-lg bg-sunken p-1"
                                    >
                                        {(['draft', 'published'] as const).map((value) => (
                                            <button
                                                key={value}
                                                type="button"
                                                role="radio"
                                                aria-checked={form.data.status === value}
                                                onClick={() => form.setData('status', value)}
                                                className={cn(
                                                    'rounded-md py-1.5 text-sm font-medium transition-colors',
                                                    form.data.status === value
                                                        ? 'bg-surface text-ink shadow-sm ring-1 ring-line'
                                                        : 'text-muted hover:text-ink',
                                                )}
                                            >
                                                {value === 'draft' ? 'Draf' : 'Terbit'}
                                            </button>
                                        ))}
                                    </div>
                                    {published && (
                                        <div className="space-y-3">
                                            <Switch
                                                checked={scheduling}
                                                onChange={(on) => {
                                                    setScheduling(on);
                                                    if (!on) {
                                                        form.setData('published_at', null);
                                                    }
                                                }}
                                                label="Jadwalkan"
                                                description="Tentukan tanggal dan jam tayang."
                                            />
                                            {scheduling && (
                                                <Field
                                                    label="Tayang pada"
                                                    htmlFor="published_at"
                                                    error={form.errors.published_at}
                                                >
                                                    <Input
                                                        id="published_at"
                                                        type="datetime-local"
                                                        value={toLocalInput(form.data.published_at)}
                                                        onChange={(e) =>
                                                            form.setData('published_at', fromLocalInput(e.target.value))
                                                        }
                                                        invalid={!!form.errors.published_at}
                                                    />
                                                </Field>
                                            )}
                                            {!scheduling && post?.published_at && (
                                                <p className="text-[13px] text-muted">
                                                    Terbit sejak {formatDate(post.published_at, 'datetime')}.
                                                </p>
                                            )}
                                        </div>
                                    )}
                                    <Switch
                                        checked={form.data.featured}
                                        onChange={(on) => form.setData('featured', on)}
                                        label="Tulisan pilihan"
                                        description="Ditampilkan menonjol di beranda."
                                    />
                                </>
                            ) : (
                                <p className="rounded-lg bg-sunken px-3.5 py-3 text-[13px] leading-relaxed text-muted">
                                    Akun Anda tidak dapat menerbitkan. Tulisan disimpan sebagai draf, lalu editor dapat
                                    menerbitkannya.
                                </p>
                            )}

                            <Button
                                type="submit"
                                variant={published ? 'accent' : 'primary'}
                                className="w-full"
                                loading={form.processing}
                            >
                                {published ? (
                                    scheduling ? (
                                        <CalendarClock className="size-4" />
                                    ) : (
                                        <Send className="size-4" />
                                    )
                                ) : (
                                    <Save className="size-4" />
                                )}
                                {label}
                            </Button>
                            {form.isDirty && !form.processing && (
                                <p className="-mt-2 text-center text-xs text-warning">
                                    Ada perubahan yang belum disimpan.
                                </p>
                            )}
                        </div>
                    </Card>

                    <Card>
                        <CardHeader title="Kategori & tag" />
                        <div className="space-y-5 p-5">
                            <Field label="Kategori" htmlFor="category_id" error={form.errors.category_id}>
                                <Select
                                    id="category_id"
                                    value={form.data.category_id ?? ''}
                                    onChange={(e) =>
                                        form.setData('category_id', e.target.value ? Number(e.target.value) : null)
                                    }
                                    invalid={!!form.errors.category_id}
                                >
                                    <option value="">Tanpa kategori</option>
                                    {categories.map((c) => (
                                        <option key={c.id} value={c.id}>
                                            {c.name}
                                        </option>
                                    ))}
                                </Select>
                            </Field>
                            <Field
                                label="Tag"
                                htmlFor="tags"
                                error={form.errors.tags}
                                hint="Enter atau koma untuk menambah. Maksimal 10."
                            >
                                <TagInput
                                    id="tags"
                                    value={form.data.tags}
                                    onChange={(tags) => form.setData('tags', tags)}
                                    suggestions={tagOptions}
                                    invalid={!!form.errors.tags}
                                />
                            </Field>
                        </div>
                    </Card>

                    <Card>
                        <CardHeader title="Gambar sampul" />
                        <div className="p-5">
                            {cover ? (
                                <div>
                                    <img
                                        src={cover.url}
                                        alt={cover.alt}
                                        className="aspect-16/10 w-full rounded-lg object-cover ring-1 ring-ink/10"
                                    />
                                    <div className="mt-3 flex gap-2">
                                        <Button
                                            size="sm"
                                            variant="secondary"
                                            onClick={() => setPicker(true)}
                                            disabled={!can('media.view')}
                                        >
                                            Ganti
                                        </Button>
                                        <Button
                                            size="sm"
                                            variant="ghost"
                                            onClick={() => {
                                                setCover(null);
                                                form.setData('cover_id', null);
                                            }}
                                        >
                                            Hapus
                                        </Button>
                                    </div>
                                </div>
                            ) : (
                                <button
                                    type="button"
                                    onClick={() => setPicker(true)}
                                    disabled={!can('media.view')}
                                    className="flex aspect-16/10 w-full flex-col items-center justify-center gap-2 rounded-lg border border-dashed border-line-strong text-sm text-muted transition-colors hover:border-accent hover:bg-accent-soft/40 hover:text-accent disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    <ImagePlus className="size-5" />
                                    Pilih gambar sampul
                                </button>
                            )}
                            {form.errors.cover_id && (
                                <p className="mt-2 text-[13px] text-danger">{form.errors.cover_id}</p>
                            )}
                            <p className="mt-3 text-xs leading-relaxed text-muted">
                                Tanpa gambar, tulisan memakai ilustrasi otomatis.
                            </p>
                        </div>
                    </Card>

                    {post && (can('posts.delete') || can('posts.delete_any')) && (
                        <Button
                            variant="ghost"
                            className="w-full text-danger hover:bg-danger-soft hover:text-danger"
                            onClick={() => setConfirmDelete(true)}
                        >
                            <Trash2 className="size-4" /> Hapus tulisan
                        </Button>
                    )}
                </aside>
            </div>

            <MediaPicker
                open={picker}
                onClose={() => setPicker(false)}
                canUpload={can('media.upload')}
                onSelect={(item) => {
                    setCover({ id: item.id, url: item.url, alt: item.alt, width: item.width, height: item.height });
                    form.setData('cover_id', item.id);
                    setPicker(false);
                }}
            />

            {post && (
                <ConfirmDialog
                    open={confirmDelete}
                    onClose={() => setConfirmDelete(false)}
                    onConfirm={() => {
                        skip.current = true;
                        router.delete(`/admin/posts/${post.id}`);
                    }}
                    title="Hapus tulisan?"
                    confirmLabel="Hapus tulisan"
                    description="Tulisan ini akan dihapus permanen dan tidak dapat dikembalikan."
                />
            )}
        </form>
    );
}

PostForm.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default PostForm;
