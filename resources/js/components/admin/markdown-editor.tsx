import {
    Bold,
    Code,
    Code2,
    Columns2,
    Eye,
    Heading2,
    Heading3,
    ImagePlus,
    Italic,
    Link2,
    List,
    ListOrdered,
    Minus,
    PenLine,
    Quote,
    Strikethrough,
    type LucideIcon,
} from 'lucide-react';
import { useDeferredValue, useRef, useState } from 'react';
import { Markdown } from '@/components/markdown';
import { cn } from '@/lib/utils';
import { MediaPicker } from './media-picker';

type Edit = { text: string; start: number; end: number };
type Mode = 'write' | 'split' | 'preview';

const modes: { value: Mode; label: string; icon: LucideIcon; wide?: boolean }[] = [
    { value: 'write', label: 'Tulis', icon: PenLine },
    { value: 'split', label: 'Berdampingan', icon: Columns2, wide: true },
    { value: 'preview', label: 'Pratinjau', icon: Eye },
];

/**
 * A Markdown editor: a plain textarea with a toolbar and a live preview. The
 * toolbar only edits text. The preview is drawn by the same component that
 * draws the public page, so what you see here is what a reader gets.
 */
export function MarkdownEditor({
    value,
    onChange,
    invalid,
    canPickImage,
    canUpload,
    id,
}: {
    value: string;
    onChange: (value: string) => void;
    invalid?: boolean;
    canPickImage: boolean;
    canUpload: boolean;
    id?: string;
}) {
    const area = useRef<HTMLTextAreaElement>(null);
    const [mode, setMode] = useState<Mode>('write');
    const [picker, setPicker] = useState(false);
    const preview = useDeferredValue(value);

    const edit = (change: (text: string, start: number, end: number) => Edit) => {
        const el = area.current;
        if (!el) {
            return;
        }
        const next = change(el.value, el.selectionStart, el.selectionEnd);
        onChange(next.text);
        requestAnimationFrame(() => {
            el.focus();
            el.setSelectionRange(next.start, next.end);
        });
    };

    const wrap = (before: string, after = before, placeholder = 'teks') =>
        edit((text, start, end) => {
            const selected = text.slice(start, end) || placeholder;

            return {
                text: text.slice(0, start) + before + selected + after + text.slice(end),
                start: start + before.length,
                end: start + before.length + selected.length,
            };
        });

    const prefixLines = (prefix: (index: number) => string) =>
        edit((text, start, end) => {
            const from = text.lastIndexOf('\n', start - 1) + 1;
            const to = text.indexOf('\n', end) === -1 ? text.length : text.indexOf('\n', end);
            const lines = text
                .slice(from, to)
                .split('\n')
                .map((line, i) => prefix(i) + line);
            const block = lines.join('\n');

            return { text: text.slice(0, from) + block + text.slice(to), start: from, end: from + block.length };
        });

    const link = () =>
        edit((text, start, end) => {
            const label = text.slice(start, end) || 'teks tautan';
            const insert = `[${label}](https://)`;
            const urlStart = start + label.length + 3;

            return { text: text.slice(0, start) + insert + text.slice(end), start: urlStart, end: urlStart + 8 };
        });

    const codeBlock = () =>
        edit((text, start, end) => {
            const selected = text.slice(start, end) || 'kode';
            const insert = `\n\`\`\`\n${selected}\n\`\`\`\n`;

            return {
                text: text.slice(0, start) + insert + text.slice(end),
                start: start + 5,
                end: start + 5 + selected.length,
            };
        });

    const rule = () =>
        edit((text, start, end) => ({
            text: `${text.slice(0, start)}\n\n---\n\n${text.slice(end)}`,
            start: start + 7,
            end: start + 7,
        }));

    const insertImage = (url: string, alt: string) =>
        edit((text, start, end) => {
            const insert = `![${alt}](${url})`;

            return {
                text: text.slice(0, start) + insert + text.slice(end),
                start: start + insert.length,
                end: start + insert.length,
            };
        });

    const onKeyDown = (event: React.KeyboardEvent<HTMLTextAreaElement>) => {
        if (!(event.ctrlKey || event.metaKey) || event.altKey) {
            return;
        }
        const actions: Record<string, () => void> = { b: () => wrap('**'), i: () => wrap('*'), k: link };
        const action = actions[event.key.toLowerCase()];
        if (action) {
            event.preventDefault();
            action();
        }
    };

    const tools: { label: string; icon: LucideIcon; run: () => void; shortcut?: string }[] = [
        { label: 'Judul 2', icon: Heading2, run: () => prefixLines(() => '## ') },
        { label: 'Judul 3', icon: Heading3, run: () => prefixLines(() => '### ') },
        { label: 'Tebal', icon: Bold, run: () => wrap('**'), shortcut: 'Ctrl+B' },
        { label: 'Miring', icon: Italic, run: () => wrap('*'), shortcut: 'Ctrl+I' },
        { label: 'Coret', icon: Strikethrough, run: () => wrap('~~') },
        { label: 'Tautan', icon: Link2, run: link, shortcut: 'Ctrl+K' },
        { label: 'Kutipan', icon: Quote, run: () => prefixLines(() => '> ') },
        { label: 'Daftar poin', icon: List, run: () => prefixLines(() => '- ') },
        { label: 'Daftar angka', icon: ListOrdered, run: () => prefixLines((i) => `${i + 1}. `) },
        { label: 'Kode', icon: Code, run: () => wrap('`', '`', 'kode') },
        { label: 'Blok kode', icon: Code2, run: codeBlock },
        { label: 'Garis pemisah', icon: Minus, run: rule },
    ];

    const words = value.trim() ? value.trim().split(/\s+/).length : 0;
    const showWrite = mode !== 'preview';
    const showPreview = mode !== 'write';

    return (
        <div
            className={cn(
                'overflow-hidden rounded-xl border bg-surface transition-[border-color,box-shadow] focus-within:border-accent focus-within:ring-4 focus-within:ring-accent/15',
                invalid ? 'border-danger' : 'border-line-strong',
            )}
        >
            <div className="flex flex-wrap items-center justify-between gap-2 border-b border-line bg-sunken/50 px-2 py-1.5">
                <div className="flex flex-wrap items-center gap-0.5" role="toolbar" aria-label="Format teks">
                    {tools.map(({ label, icon: Icon, run, shortcut }) => (
                        <button
                            key={label}
                            type="button"
                            onClick={run}
                            disabled={mode === 'preview'}
                            title={shortcut ? `${label} (${shortcut})` : label}
                            aria-label={label}
                            className="grid size-8 place-items-center rounded-md text-ink-soft transition-colors hover:bg-surface hover:text-ink disabled:pointer-events-none disabled:opacity-40"
                        >
                            <Icon className="size-4" />
                        </button>
                    ))}
                    {canPickImage && (
                        <button
                            type="button"
                            onClick={() => setPicker(true)}
                            disabled={mode === 'preview'}
                            title="Sisipkan gambar"
                            aria-label="Sisipkan gambar"
                            className="grid size-8 place-items-center rounded-md text-ink-soft transition-colors hover:bg-surface hover:text-ink disabled:pointer-events-none disabled:opacity-40"
                        >
                            <ImagePlus className="size-4" />
                        </button>
                    )}
                </div>
                <div role="tablist" aria-label="Tampilan editor" className="flex rounded-lg bg-sunken p-0.5">
                    {modes.map(({ value: m, label, icon: Icon, wide }) => (
                        <button
                            key={m}
                            type="button"
                            role="tab"
                            aria-selected={mode === m}
                            onClick={() => setMode(m)}
                            className={cn(
                                'items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium transition-colors',
                                wide ? 'hidden lg:inline-flex' : 'inline-flex',
                                mode === m
                                    ? 'bg-surface text-ink shadow-sm ring-1 ring-line'
                                    : 'text-muted hover:text-ink',
                            )}
                        >
                            <Icon className="size-3.5" />
                            {label}
                        </button>
                    ))}
                </div>
            </div>

            <div className={cn('grid', mode === 'split' && 'lg:grid-cols-2 lg:divide-x lg:divide-line')}>
                {showWrite && (
                    <textarea
                        id={id}
                        ref={area}
                        value={value}
                        onChange={(event) => onChange(event.target.value)}
                        onKeyDown={onKeyDown}
                        spellCheck
                        aria-invalid={invalid || undefined}
                        placeholder="Mulai menulis… Markdown didukung: # judul, **tebal**, *miring*, [tautan](https://), > kutipan."
                        className="block h-136 w-full resize-y bg-transparent p-5 font-mono text-[14px] leading-[1.75] text-ink outline-none placeholder:text-muted/60"
                    />
                )}
                {showPreview && (
                    <div className="h-136 overflow-y-auto p-6 sm:p-8" aria-label="Pratinjau">
                        {value.trim() ? (
                            <Markdown>{preview}</Markdown>
                        ) : (
                            <p className="text-sm text-muted">Pratinjau muncul di sini setelah Anda mulai menulis.</p>
                        )}
                    </div>
                )}
            </div>

            <div className="flex items-center justify-between border-t border-line bg-sunken/50 px-4 py-2 text-xs text-muted">
                <span>
                    {words} kata · {value.length} karakter
                </span>
                <span>≈ {Math.max(1, Math.ceil(words / 200))} menit baca</span>
            </div>

            <MediaPicker
                open={picker}
                onClose={() => setPicker(false)}
                canUpload={canUpload}
                onSelect={(item) => {
                    setPicker(false);
                    insertImage(item.url, item.alt || item.name.replace(/\.[^.]+$/, ''));
                }}
            />
        </div>
    );
}
