import { router, useForm } from '@inertiajs/react';
import { ExternalLink, Save, Trash2 } from 'lucide-react';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { MarkdownEditor } from '@/components/admin/markdown-editor';
import { PageHeader } from '@/components/admin/page-header';
import { Button, ButtonLink } from '@/components/ui/button';
import { Card, CardHeader } from '@/components/ui/feedback';
import { Field, Input, Textarea } from '@/components/ui/form';
import { ConfirmDialog } from '@/components/ui/overlay';
import { useAuth } from '@/hooks/use-auth';
import { useUnsavedChanges } from '@/hooks/use-unsaved-changes';
import AdminLayout from '@/layouts/admin-layout';
import { cn } from '@/lib/utils';

interface FormPage {
    id: number;
    title: string;
    slug: string;
    content: string;
    meta_description: string;
    status: 'draft' | 'published';
}

function dataOf(page: FormPage | null) {
    return {
        title: page?.title ?? '',
        slug: page?.slug ?? '',
        content: page?.content ?? '',
        meta_description: page?.meta_description ?? '',
        status: (page?.status ?? 'draft') as 'draft' | 'published',
    };
}

function PageForm({ page }: { page: FormPage | null }) {
    const { can } = useAuth();
    const form = useForm(dataOf(page));
    const [confirmDelete, setConfirmDelete] = useState(false);
    const skip = useRef(false);

    useEffect(() => {
        if (page) {
            const next = dataOf(page);
            form.setDefaults(next);
            form.setData(next);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [page?.slug, page?.title]);

    useUnsavedChanges(form.isDirty, skip);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        skip.current = true;
        const options = { preserveScroll: true, onFinish: () => (skip.current = false) };
        if (page) {
            form.put(`/admin/pages/${page.id}`, options);
        } else {
            form.post('/admin/pages', options);
        }
    };

    return (
        <form onSubmit={submit} noValidate>
            <PageHeader
                eyebrow={page ? 'Edit halaman' : 'Halaman baru'}
                title={page ? page.title : 'Halaman baru'}
                actions={
                    page && (
                        <ButtonLink href={`/p/${page.slug}`} target="_blank" variant="secondary">
                            <ExternalLink className="size-4" /> Pratinjau
                        </ButtonLink>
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
                            className="display h-14 text-[1.6rem] font-normal"
                        />
                    </Field>
                    <Field label="Isi halaman" htmlFor="content" error={form.errors.content} required>
                        <MarkdownEditor
                            id="content"
                            value={form.data.content}
                            onChange={(v) => form.setData('content', v)}
                            invalid={!!form.errors.content}
                            canPickImage={can('media.view')}
                            canUpload={can('media.upload')}
                        />
                    </Field>
                </div>
                <aside className="space-y-5 lg:sticky lg:top-24 lg:self-start">
                    <Card>
                        <CardHeader title="Terbitkan" />
                        <div className="space-y-5 p-5">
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
                            <Button
                                type="submit"
                                variant={form.data.status === 'published' ? 'accent' : 'primary'}
                                className="w-full"
                                loading={form.processing}
                            >
                                <Save className="size-4" />{' '}
                                {form.data.status === 'published' ? 'Simpan & terbitkan' : 'Simpan draf'}
                            </Button>
                        </div>
                    </Card>
                    <Card>
                        <CardHeader title="Alamat & SEO" />
                        <div className="space-y-5 p-5">
                            <Field
                                label="Slug"
                                htmlFor="slug"
                                error={form.errors.slug}
                                hint="Kosongkan agar dibuat dari judul."
                            >
                                <Input
                                    id="slug"
                                    value={form.data.slug}
                                    onChange={(e) => form.setData('slug', e.target.value)}
                                    maxLength={120}
                                    className="font-mono"
                                    spellCheck={false}
                                />
                            </Field>
                            <Field label="Deskripsi meta" htmlFor="meta" error={form.errors.meta_description}>
                                <Textarea
                                    id="meta"
                                    rows={3}
                                    maxLength={300}
                                    value={form.data.meta_description}
                                    onChange={(e) => form.setData('meta_description', e.target.value)}
                                />
                            </Field>
                        </div>
                    </Card>
                    {page && (
                        <Button
                            variant="ghost"
                            className="w-full text-danger hover:bg-danger-soft hover:text-danger"
                            onClick={() => setConfirmDelete(true)}
                        >
                            <Trash2 className="size-4" /> Hapus halaman
                        </Button>
                    )}
                </aside>
            </div>
            {page && (
                <ConfirmDialog
                    open={confirmDelete}
                    onClose={() => setConfirmDelete(false)}
                    onConfirm={() => {
                        skip.current = true;
                        router.delete(`/admin/pages/${page.id}`);
                    }}
                    title="Hapus halaman?"
                    confirmLabel="Hapus halaman"
                    description="Halaman ini akan dihapus permanen."
                />
            )}
        </form>
    );
}

PageForm.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default PageForm;
