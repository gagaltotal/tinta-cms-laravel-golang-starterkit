import { useForm } from '@inertiajs/react';
import { ImagePlus, RotateCcw, Save } from 'lucide-react';
import { useEffect, useState, type FormEvent, type ReactNode } from 'react';
import { MediaPicker } from '@/components/admin/media-picker';
import { PageHeader } from '@/components/admin/page-header';
import { LogoMark } from '@/components/logo';
import { Button } from '@/components/ui/button';
import { Card, CardHeader } from '@/components/ui/feedback';
import { Field, Input, Switch, Textarea } from '@/components/ui/form';
import { useAuth } from '@/hooks/use-auth';
import AdminLayout from '@/layouts/admin-layout';
import { cn } from '@/lib/utils';
import type { Site } from '@/types';

/** The image an admin picked for the logo or the favicon. */
interface Picked {
    id: number;
    url: string;
}

function Edit({ settings }: { settings: Site }) {
    const { can } = useAuth();
    const form = useForm({
        name: settings.name,
        tagline: settings.tagline,
        description: settings.description,
        allow_registration: settings.allow_registration,
        posts_per_page: settings.posts_per_page,
        footer_text: settings.footer_text,
        logo_id: settings.logo_id,
        favicon_id: settings.favicon_id,
    });
    const [logo, setLogo] = useState<Picked | null>(
        settings.logo_id ? { id: settings.logo_id, url: settings.logo_url } : null,
    );
    const [favicon, setFavicon] = useState<Picked | null>(
        settings.favicon_id ? { id: settings.favicon_id, url: settings.favicon_url } : null,
    );
    const [picking, setPicking] = useState<'logo' | 'favicon' | null>(null);

    // After a save the server sends the settings again, so the previews pick up
    // the addresses the site is actually using.
    useEffect(() => {
        setLogo(settings.logo_id ? { id: settings.logo_id, url: settings.logo_url } : null);
        setFavicon(settings.favicon_id ? { id: settings.favicon_id, url: settings.favicon_url } : null);
    }, [settings.logo_id, settings.logo_url, settings.favicon_id, settings.favicon_url]);

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.put('/admin/settings', { preserveScroll: true });
    };

    const pick = (item: { id: number; url: string }) => {
        if (picking === 'logo') {
            setLogo({ id: item.id, url: item.url });
            form.setData('logo_id', item.id);
        } else {
            setFavicon({ id: item.id, url: item.url });
            form.setData('favicon_id', item.id);
        }
        setPicking(null);
    };

    return (
        <form onSubmit={submit} noValidate className="max-w-3xl">
            <PageHeader title="Pengaturan" description="Identitas situs dan aturan dasar untuk pengunjung." />

            <div className="space-y-6">
                <Card>
                    <CardHeader title="Identitas situs" description="Tampil di header, footer, dan hasil pencarian." />
                    <div className="space-y-5 p-5">
                        <Field label="Nama situs" htmlFor="name" error={form.errors.name} required>
                            <Input
                                id="name"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                invalid={!!form.errors.name}
                                maxLength={60}
                            />
                        </Field>
                        <Field
                            label="Slogan"
                            htmlFor="tagline"
                            error={form.errors.tagline}
                            hint="Judul besar di beranda. Kata terakhirnya ditulis miring berwarna aksen."
                        >
                            <Input
                                id="tagline"
                                value={form.data.tagline}
                                onChange={(e) => form.setData('tagline', e.target.value)}
                                maxLength={120}
                            />
                        </Field>
                        <Field
                            label="Deskripsi"
                            htmlFor="description"
                            error={form.errors.description}
                            hint="Satu atau dua kalimat. Juga dipakai sebagai deskripsi RSS."
                        >
                            <Textarea
                                id="description"
                                rows={3}
                                maxLength={300}
                                value={form.data.description}
                                onChange={(e) => form.setData('description', e.target.value)}
                            />
                        </Field>
                        <Field label="Teks footer" htmlFor="footer_text" error={form.errors.footer_text}>
                            <Input
                                id="footer_text"
                                value={form.data.footer_text}
                                onChange={(e) => form.setData('footer_text', e.target.value)}
                                maxLength={200}
                            />
                        </Field>
                    </div>
                </Card>

                <Card>
                    <CardHeader
                        title="Logo dan favicon"
                        description="Tampil di header situs dan di tab peramban. Tanpa gambar sendiri, situs memakai tanda bawaan."
                    />
                    <div className="grid gap-6 p-5 sm:grid-cols-2">
                        <BrandingSlot
                            label="Logo header"
                            hint="Gambar persegi, tinggi minimal 64 px. Disarankan berlatar transparan."
                            preview={logo?.url ?? null}
                            alt="Pratinjau logo"
                            square={false}
                            error={form.errors.logo_id}
                            canPick={can('media.view')}
                            onPick={() => setPicking('logo')}
                            onClear={() => {
                                setLogo(null);
                                form.setData('logo_id', null);
                            }}
                        />
                        <BrandingSlot
                            label="Favicon"
                            hint="Gambar persegi kecil. Tanpa pilihan sendiri dipakai favicon bawaan situs."
                            preview={favicon?.url ?? null}
                            alt="Pratinjau favicon"
                            square
                            error={form.errors.favicon_id}
                            canPick={can('media.view')}
                            onPick={() => setPicking('favicon')}
                            onClear={() => {
                                setFavicon(null);
                                form.setData('favicon_id', null);
                            }}
                        />
                    </div>
                </Card>

                <Card>
                    <CardHeader title="Pembaca" />
                    <div className="space-y-6 p-5">
                        <Field
                            label="Tulisan per halaman"
                            htmlFor="posts_per_page"
                            error={form.errors.posts_per_page}
                            hint="Antara 3 dan 48."
                        >
                            <Input
                                id="posts_per_page"
                                type="number"
                                min={3}
                                max={48}
                                value={form.data.posts_per_page}
                                onChange={(e) => form.setData('posts_per_page', Number(e.target.value))}
                                invalid={!!form.errors.posts_per_page}
                                className="w-28"
                            />
                        </Field>
                        <Switch
                            checked={form.data.allow_registration}
                            onChange={(on) => form.setData('allow_registration', on)}
                            label="Izinkan pendaftaran publik"
                            description="Pengunjung dapat membuat akun berperan Anggota. Anggota tidak punya akses ke area admin."
                        />
                    </div>
                </Card>

                <div className="flex justify-end">
                    <Button type="submit" variant="accent" loading={form.processing}>
                        <Save className="size-4" /> Simpan pengaturan
                    </Button>
                </div>
            </div>

            <MediaPicker
                open={picking !== null}
                onClose={() => setPicking(null)}
                canUpload={can('media.upload')}
                onSelect={pick}
            />
        </form>
    );
}

/** One branding image: its preview, a picker button, and a way back to the built-in artwork. */
function BrandingSlot({
    label,
    hint,
    preview,
    alt,
    square,
    error,
    canPick,
    onPick,
    onClear,
}: {
    label: string;
    hint: string;
    preview: string | null;
    alt: string;
    square: boolean;
    error?: string;
    canPick: boolean;
    onPick: () => void;
    onClear: () => void;
}) {
    return (
        <div>
            <p className="text-sm font-medium">{label}</p>
            <div
                className={cn(
                    'mt-3 flex items-center justify-center overflow-hidden rounded-lg border border-line bg-sunken',
                    square ? 'size-24' : 'h-24 w-full',
                )}
            >
                {preview ? (
                    <img src={preview} alt={alt} className="max-h-full max-w-full object-contain" />
                ) : (
                    <span className="flex items-center gap-2 text-xs text-muted">
                        <LogoMark className="size-5" /> Bawaan
                    </span>
                )}
            </div>
            <div className="mt-3 flex flex-wrap gap-2">
                <Button type="button" size="sm" variant="secondary" onClick={onPick} disabled={!canPick}>
                    <ImagePlus className="size-4" /> {preview ? 'Ganti' : 'Pilih gambar'}
                </Button>
                {preview && (
                    <Button type="button" size="sm" variant="ghost" onClick={onClear}>
                        <RotateCcw className="size-4" /> Pakai bawaan
                    </Button>
                )}
            </div>
            {error && <p className="mt-2 text-[13px] text-danger">{error}</p>}
            <p className="mt-2 text-xs leading-relaxed text-muted">{hint}</p>
        </div>
    );
}

Edit.layout = (page: ReactNode) => <AdminLayout>{page}</AdminLayout>;

export default Edit;
