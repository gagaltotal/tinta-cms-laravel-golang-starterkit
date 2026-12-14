import { X } from 'lucide-react';
import { useId, useState, type KeyboardEvent } from 'react';
import { cn } from '@/lib/utils';

/** Tags as chips. Enter or a comma adds one; Backspace on an empty box removes the last. */
export function TagInput({
    value,
    onChange,
    suggestions = [],
    max = 10,
    id,
    invalid,
}: {
    value: string[];
    onChange: (tags: string[]) => void;
    suggestions?: string[];
    max?: number;
    id?: string;
    invalid?: boolean;
}) {
    const [draft, setDraft] = useState('');
    const list = useId();

    const add = (raw: string) => {
        const names = raw
            .split(',')
            .map((name) => name.trim().slice(0, 40))
            .filter(Boolean);
        if (names.length === 0) {
            return;
        }
        const next = [...value];
        for (const name of names) {
            if (next.length < max && !next.some((tag) => tag.toLowerCase() === name.toLowerCase())) {
                next.push(name);
            }
        }
        onChange(next);
        setDraft('');
    };

    const onKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
        if (event.key === 'Enter' || event.key === ',') {
            event.preventDefault();
            add(draft);
        } else if (event.key === 'Backspace' && draft === '' && value.length > 0) {
            onChange(value.slice(0, -1));
        }
    };

    return (
        <div
            className={cn(
                'flex min-h-10 flex-wrap items-center gap-1.5 rounded-lg border bg-surface px-2 py-1.5 transition-[border-color,box-shadow] focus-within:border-accent focus-within:ring-4 focus-within:ring-accent/15',
                invalid ? 'border-danger' : 'border-line-strong',
            )}
        >
            {value.map((tag) => (
                <span
                    key={tag}
                    className="inline-flex items-center gap-1 rounded-md bg-sunken py-0.5 pr-1 pl-2 text-[13px] font-medium text-ink-soft"
                >
                    <span className="text-accent">#</span>
                    {tag}
                    <button
                        type="button"
                        onClick={() => onChange(value.filter((t) => t !== tag))}
                        aria-label={`Hapus tag ${tag}`}
                        className="grid size-5 place-items-center rounded text-muted hover:bg-line hover:text-ink"
                    >
                        <X className="size-3" />
                    </button>
                </span>
            ))}
            <input
                id={id}
                list={list}
                value={draft}
                onChange={(event) => setDraft(event.target.value)}
                onKeyDown={onKeyDown}
                onBlur={() => add(draft)}
                disabled={value.length >= max}
                maxLength={40}
                placeholder={
                    value.length === 0 ? 'Ketik lalu tekan Enter' : value.length >= max ? `Maksimal ${max} tag` : ''
                }
                className="min-w-24 flex-1 bg-transparent px-1 py-0.5 text-sm outline-none placeholder:text-muted/70 disabled:cursor-not-allowed"
            />
            <datalist id={list}>
                {suggestions
                    .filter((s) => !value.some((v) => v.toLowerCase() === s.toLowerCase()))
                    .map((s) => (
                        <option key={s} value={s} />
                    ))}
            </datalist>
        </div>
    );
}
