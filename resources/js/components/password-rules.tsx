import { Check, Circle } from 'lucide-react';
import { cn } from '@/lib/utils';

const rules: { label: string; test: (value: string) => boolean }[] = [
    { label: 'Minimal 12 karakter', test: (v) => v.length >= 12 },
    { label: 'Huruf besar dan kecil', test: (v) => /\p{Ll}/u.test(v) && /\p{Lu}/u.test(v) },
    { label: 'Angka', test: (v) => /\d/.test(v) },
    { label: 'Simbol', test: (v) => /[^\p{L}\p{N}\s]/u.test(v) },
];

/** A live checklist of what the password policy asks for. The server enforces it too. */
export function PasswordRules({ value }: { value: string }) {
    return (
        <ul className="grid grid-cols-2 gap-x-4 gap-y-1.5 pt-1" aria-label="Syarat kata sandi">
            {rules.map(({ label, test }) => {
                const ok = test(value);

                return (
                    <li
                        key={label}
                        className={cn(
                            'flex items-center gap-1.5 text-[12.5px] transition-colors',
                            ok ? 'text-success' : 'text-muted',
                        )}
                    >
                        {ok ? (
                            <Check className="size-3.5" aria-hidden />
                        ) : (
                            <Circle className="size-3 opacity-60" aria-hidden />
                        )}
                        {label}
                        <span className="sr-only">{ok ? ' (terpenuhi)' : ' (belum terpenuhi)'}</span>
                    </li>
                );
            })}
        </ul>
    );
}
