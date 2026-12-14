import { ImagePlus, Search, Upload } from 'lucide-react';
import { motion } from 'motion/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { Modal } from '@/components/ui/overlay';
import { EmptyState, Spinner } from '@/components/ui/feedback';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/form';
import { sendJson } from '@/lib/csrf';
import { cn, formatBytes } from '@/lib/utils';

export interface MediaItem {
    id: number;
    url: string;
    name: string;
    mime: string;
    size: number;
    width: number | null;
    height: number | null;
    alt: string;
    uploader: string;
    created_at: string;
}

/** A dialog that lists the library and uploads new images. It talks to the server with JSON requests. */
export function MediaPicker({
    open,
    onClose,
    onSelect,
    canUpload,
}: {
    open: boolean;
    onClose: () => void;
    onSelect: (item: MediaItem) => void;
    canUpload: boolean;
}) {
    const [items, setItems] = useState<MediaItem[]>([]);
    const [q, setQ] = useState('');
    const [loading, setLoading] = useState(false);
    const [uploading, setUploading] = useState(false);
    const [error, setError] = useState('');
    const file = useRef<HTMLInputElement>(null);
    const request = useRef(0);

    const load = useCallback(async (query: string) => {
        const id = ++request.current;
        setLoading(true);
        setError('');
        try {
            const response = await sendJson<{ data: MediaItem[] }>(
                `/admin/media/picker?q=${encodeURIComponent(query)}`,
            );
            if (id === request.current) {
                setItems(response.data);
            }
        } catch (e) {
            if (id === request.current) {
                setError(e instanceof Error ? e.message : 'Gagal memuat media.');
            }
        } finally {
            if (id === request.current) {
                setLoading(false);
            }
        }
    }, []);

    useEffect(() => {
        if (!open) {
            return;
        }
        const timer = setTimeout(() => void load(q), q ? 300 : 0);

        return () => clearTimeout(timer);
    }, [open, q, load]);

    const upload = async (selected: FileList | null) => {
        if (!selected || selected.length === 0) {
            return;
        }
        setUploading(true);
        setError('');
        try {
            for (const picked of Array.from(selected)) {
                const body = new FormData();
                body.append('file', picked);
                const created = await sendJson<MediaItem>('/admin/media', { method: 'POST', body });
                setItems((current) => [created, ...current]);
            }
        } catch (e) {
            setError(e instanceof Error ? e.message : 'Unggahan gagal.');
        } finally {
            setUploading(false);
            if (file.current) {
                file.current.value = '';
            }
        }
    };

    return (
        <Modal open={open} onClose={onClose} title="Pilih gambar" description="Klik gambar untuk memakainya." size="xl">
            <div className="flex flex-wrap items-center gap-3">
                <div className="relative min-w-52 flex-1">
                    <Search
                        className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted"
                        aria-hidden
                    />
                    <Input
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        placeholder="Cari nama berkas…"
                        aria-label="Cari gambar"
                        className="pl-9"
                        maxLength={80}
                    />
                </div>
                {canUpload && (
                    <>
                        <input
                            ref={file}
                            type="file"
                            multiple
                            accept="image/jpeg,image/png,image/gif,image/webp"
                            className="sr-only"
                            onChange={(e) => void upload(e.target.files)}
                            aria-label="Pilih berkas untuk diunggah"
                            tabIndex={-1}
                        />
                        <Button variant="secondary" loading={uploading} onClick={() => file.current?.click()}>
                            <Upload className="size-4" /> Unggah gambar
                        </Button>
                    </>
                )}
            </div>

            {error && (
                <p role="alert" className="mt-3 rounded-lg bg-danger-soft px-3.5 py-2.5 text-sm text-danger">
                    {error}
                </p>
            )}

            <div className="mt-4 max-h-[52vh] min-h-48 overflow-y-auto rounded-xl border border-line bg-sunken/40 p-3">
                {loading && items.length === 0 ? (
                    <div className="grid h-40 place-items-center">
                        <Spinner />
                    </div>
                ) : items.length === 0 ? (
                    <EmptyState
                        icon={<ImagePlus />}
                        title="Belum ada gambar"
                        description={canUpload ? 'Unggah gambar pertama Anda.' : 'Pustaka media masih kosong.'}
                    />
                ) : (
                    <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5">
                        {items.map((item, i) => (
                            <motion.li
                                key={item.id}
                                initial={{ opacity: 0, scale: 0.94 }}
                                animate={{ opacity: 1, scale: 1 }}
                                transition={{ delay: Math.min(i, 12) * 0.02 }}
                            >
                                <button
                                    type="button"
                                    onClick={() => onSelect(item)}
                                    className={cn(
                                        'group block w-full overflow-hidden rounded-lg border border-line bg-surface text-left transition-[border-color,box-shadow]',
                                        'hover:border-accent hover:ring-4 hover:ring-accent/15 focus-visible:border-accent',
                                    )}
                                >
                                    <img
                                        src={item.url}
                                        alt={item.alt}
                                        loading="lazy"
                                        className="aspect-square w-full object-cover"
                                    />
                                    <span className="block truncate px-2.5 pt-2 text-xs font-medium text-ink">
                                        {item.name}
                                    </span>
                                    <span className="block px-2.5 pb-2 text-[11px] text-muted">
                                        {formatBytes(item.size)}
                                    </span>
                                </button>
                            </motion.li>
                        ))}
                    </ul>
                )}
            </div>
        </Modal>
    );
}
