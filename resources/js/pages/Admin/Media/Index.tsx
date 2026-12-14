import { router, useForm, usePage } from '@inertiajs/react';
import { Check, Copy, ImagePlus, Trash2, Upload } from 'lucide-react';
import { motion } from 'motion/react';
import { useRef, useState, type DragEvent, type FormEvent, type ReactNode } from 'react';
import { SearchBox } from '@/components/admin/data';
import type { MediaItem } from '@/components/admin/media-picker';
import { PageHeader } from '@/components/admin/page-header';
import { Button } from '@/components/ui/button';
import { EmptyState } from '@/components/ui/feedback';
import { Field, Input } from '@/components/ui/form';
import { ConfirmDialog, Modal } from '@/components/ui/overlay';
import { Pagination, ResultCount } from '@/components/ui/pagination';
import { useAuth } from '@/hooks/use-auth';
import { useListFilters } from '@/hooks/use-list-filters';
import AdminLayout from '@/layouts/admin-layout';
import { cn, formatBytes, formatDate } from '@/lib/utils';
import type { Paged, SharedProps } from '@/types';

function CopyField({ label, value }: { label: string; value: string }) {
    const [copied, setCopied] = useState(false);

    return (
        <div>
            <p className="mb-1.5 text-[13px] font-medium text-ink">{label}</p>
            <div className="flex gap-2">
                <input
                    readOnly
                    value={value}
                    onFocus={(e) => e.currentTarget.select()}
                    className="h-9 min-w-0 flex-1 rounded-lg border border-line-strong bg-sunken/60 px-3 font-mono text-xs text-ink-soft outline-none focus:border-accent"
                    aria-label={label}
                />
                <Button
                    size="sm"
                    variant="secondary"
                    onClick={async () => {
                        try {
                            await navigator.clipboard.writeText(value);
                            setCopied(true);
                            setTimeout(() => setCopied(false), 1800);
                        } catch {
                            // Clipboard access can be blocked; the field above stays selectable.
                        }
                    }}
                >
                    {copied ? <Check className="size-3.5 text-success" /> : <Copy className="size-3.5" />}
                    {copied ? 'Disalin' : 'Salin'}
                </Button>
            </div>
        </div>
    );
}

function Detail({ item, onClose, canDelete }: { item: MediaItem | null; onClose: () => void; canDelete: boolean }) {
    const form = useForm({ alt: item?.alt ?? '' });
    const [confirm, setConfirm] = useState(false);
    const [busy, setBusy] = useState(false);

    const save = (event: FormEvent) => {
        event.preventDefault();
        if (item) {
            form.put(`/admin/media/${item.id}`, { preserveScroll: true });
        }
    };

    return (
        <>
            <Modal open={item !== null} onClose={onClose} title="Detail gambar" size="lg">
                {item && (
                    <div className="grid gap-6 md:grid-cols-[1fr_1fr]">
                        <div className="overflow-hidden rounded-xl bg-sunken ring-1 ring-ink/10 ring-inset">
                            <img src={item.url} alt={item.alt} className="max-h-88 w-full object-contain" />
                        </div>
                        <div className="min-w-0 space-y-4">
                            <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1.5 text-[13px]">
                                <dt className="text-muted">Nama</dt>
                                <dd className="truncate font-medium text-ink" title={item.name}>
                                    {item.name}
                                </dd>
                                <dt className="text-muted">Ukuran</dt>
                                <dd className="text-ink-soft">
                                    {formatBytes(item.size)}
                                    {item.width && item.height ? ` · ${item.width}×${item.height}` : ''}
                                </dd>
                                <dt className="text-muted">Diunggah</dt>
                                <dd className="text-ink-soft">
                                    {formatDate(item.created_at, 'datetime')}
                                    {item.uploader ? ` oleh ${item.uploader}` : ''}
                                </dd>
                            </dl>
                            <CopyField label="Alamat gambar" value={item.url} />
                            <CopyField label="Markdown" value={`![${item.alt || item.name}](${item.url})`} />
                            <form onSubmit={save} className="flex items-end gap-2" noValidate>
                                <Field
                                    label="Teks alternatif"
                                    htmlFor="alt"
                                    error={form.errors.alt}
                                    className="flex-1"
                                    hint="Deskripsi singkat untuk pembaca layar."
                                >
                                    <Input
                                        id="alt"
                                        value={form.data.alt}
                                        onChange={(e) => form.setData('alt', e.target.value)}
                                        maxLength={200}
                                    />
                                </Field>
                                <Button
                                    type="submit"
                                    variant="primary"
                                    loading={form.processing}
                                    className="mb-[1.6rem]"
                                >
                                    Simpan
                                </Button>
                            </form>
                            {canDelete && (
                                <Button
                                    variant="ghost"
                                    className="text-danger hover:bg-danger-soft hover:text-danger"
                                    onClick={() => setConfirm(true)}
                                >
                                    <Trash2 className="size-4" /> Hapus gambar
                                </Button>
                            )}
                        </div>
                    </div>
                )}
            </Modal>
            <ConfirmDialog
                open={confirm}
                onClose={() => setConfirm(false)}
                loading={busy}
                title="Hapus gambar?"
                confirmLabel="Hapus gambar"
                description="Gambar dan berkasnya dihapus permanen. Tulisan yang memakainya sebagai sampul akan kehilangan sampul; gambar di dalam isi tulisan akan rusak sampai diedit."
                onConfirm={() => {
                    if (!item) {
                        return;
                    }
                    router.delete(`/admin/media/${item.id}`, {
                        preserveScroll: true,
                        onStart: () => setBusy(true),
                        onFinish: () => {
                            setBusy(false);
                            setConfirm(false);
                            onClose();
                        },
                    });
                }}
            />
        </>
    );
}

function Index({ media, filters }: { media: Paged<MediaItem>; filters: { q: string } }) {
    const { can } = useAuth();
    const { errors } = usePage<SharedProps>().props;
    const { values, set } = useListFilters({ q: filters.q });
    const [selected, setSelected] = useState<MediaItem | null>(null);
    const [progress, setProgress] = useState<{ done: number; total: number } | null>(null);
    const [dragging, setDragging] = useState(false);
    const input = useRef<HTMLInputElement>(null);

    const upload = async (files: File[]) => {
        const images = files.filter((file) => file.type.startsWith('image/'));
        if (images.length === 0) {
            return;
        }
        setProgress({ done: 0, total: images.length });
        for (const [index, file] of images.entries()) {
            await new Promise<void>((resolve) => {
                router.post(
                    '/admin/media',
                    { file },
                    { forceFormData: true, preserveScroll: true, preserveState: true, onFinish: () => resolve() },
                );
            });
            setProgress({ done: index + 1, total: images.length });
        }
        setProgress(null);
        if (input.current) {
            input.current.value = '';
        }
    };

    const onDrop = (event: DragEvent) => {
        event.preventDefault();
        setDragging(false);
        if (can('media.upload')) {
            void upload(Array.from(event.dataTransfer.files));
        }
    };

    return (
        <div
            onDragOver={(e) => {
                e.preventDefault();
                if (can('media.upload')) {
                    setDragging(true);
                }
            }}
            onDragLeave={(e) => e.currentTarget === e.target && setDragging(false)}
            onDrop={onDrop}
            className="relative"
        >
            <PageHeader
                title="Media"
                description="Gambar untuk sampul dan isi tulisan. JPEG, PNG, GIF, atau WebP, maksimal 5 MB. SVG ditolak demi keamanan."
                actions={
                    can('media.upload') && (
                        <>
                            <input
                                ref={input}
                                type="file"
                                multiple
                                accept="image/jpeg,image/png,image/gif,image/webp"
                                className="sr-only"
                                tabIndex={-1}
                                aria-label="Pilih gambar"
                                onChange={(e) => void upload(Array.from(e.target.files ?? []))}
                            />
                            <Button variant="accent" loading={progress !== null} onClick={() => input.current?.click()}>
                                <Upload className="size-4" />
                                {progress ? `Mengunggah ${progress.done}/${progress.total}` : 'Unggah gambar'}
                            </Button>
                        </>
                    )
                }
            />

            {errors.file && (
                <p role="alert" className="mb-5 rounded-lg bg-danger-soft px-4 py-3 text-sm text-danger">
                    {errors.file}
                </p>
            )}

            <div className="mb-5">
                <SearchBox
                    value={values.q}
                    onChange={(v) => set('q', v)}
                    placeholder="Cari nama berkas…"
                    label="Cari gambar"
                />
            </div>

            {media.data.length === 0 ? (
                <div className="rounded-xl border border-dashed border-line-strong">
                    <EmptyState
                        icon={<ImagePlus />}
                        title={filters.q ? 'Tidak ada yang cocok' : 'Pustaka masih kosong'}
                        description={
                            filters.q ? 'Coba kata kunci lain.' : 'Unggah gambar, atau seret berkasnya ke halaman ini.'
                        }
                    />
                </div>
            ) : (
                <ul className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5">
                    {media.data.map((item, i) => (
                        <motion.li
                            key={item.id}
                            initial={{ opacity: 0, y: 14 }}
                            animate={{ opacity: 1, y: 0 }}
                            transition={{ delay: Math.min(i, 15) * 0.03, duration: 0.5, ease: [0.16, 1, 0.3, 1] }}
                        >
                            <button
                                type="button"
                                onClick={() => setSelected(item)}
                                className="group block w-full overflow-hidden rounded-xl border border-line bg-surface text-left transition-[border-color,box-shadow,transform] duration-300 hover:-translate-y-0.5 hover:border-line-strong hover:shadow-card"
                            >
                                <span className="block aspect-square overflow-hidden bg-sunken">
                                    <img
                                        src={item.url}
                                        alt={item.alt}
                                        loading="lazy"
                                        className="size-full object-cover transition-transform duration-700 ease-out-expo group-hover:scale-105"
                                    />
                                </span>
                                <span className="block px-3 pt-2.5 pb-1 truncate text-[13px] font-medium text-ink">
                                    {item.name}
                                </span>
                                <span className="block px-3 pb-3 text-xs text-muted">{formatBytes(item.size)}</span>
                            </button>
                        </motion.li>
                    ))}
                </ul>
            )}

            <div className="mt-6 flex flex-col items-center justify-between gap-4 sm:flex-row">
                <ResultCount meta={media.meta} noun="gambar" />
                <Pagination meta={media.meta} />
            </div>

            <Detail
                key={selected?.id ?? 'none'}
                item={selected}
                onClose={() => setSelected(null)}
                canDelete={can('media.delete')}
            />

            {dragging && (
                <div
                    className={cn(
                        'pointer-events-none fixed inset-0 z-50 grid place-items-center bg-accent/10 backdrop-blur-[2px]',
                    )}
                    aria-hidden
                >
                    <div className="rounded-2xl border-2 border-dashed border-accent bg-surface px-10 py-8 text-center shadow-card">
                        <Upload className="mx-auto size-7 text-accent" />
                        <p className="display mt-3 text-2xl">Lepas untuk mengunggah</p>
                    </div>
                </div>
            )}
        </div>
    );
}

Index.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Index;
