import { AlertCircle, ChevronDown, Eye, EyeOff } from 'lucide-react';
import { motion } from 'motion/react';
import {
    forwardRef,
    useId,
    useState,
    type InputHTMLAttributes,
    type ReactNode,
    type SelectHTMLAttributes,
    type TextareaHTMLAttributes,
} from 'react';
import { cn } from '@/lib/utils';

const control =
    'w-full rounded-lg border border-line-strong bg-surface px-3 text-sm text-ink placeholder:text-muted/70 ' +
    'transition-[border-color,box-shadow] duration-200 focus:border-accent focus:outline-none focus:ring-4 focus:ring-accent/15 ' +
    'disabled:cursor-not-allowed disabled:opacity-60 aria-[invalid=true]:border-danger aria-[invalid=true]:focus:ring-danger/15';

interface InvalidProps {
    invalid?: boolean;
}

export const Input = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement> & InvalidProps>(function Input(
    { className, invalid, ...rest },
    ref,
) {
    return <input ref={ref} aria-invalid={invalid || undefined} className={cn(control, 'h-10', className)} {...rest} />;
});

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaHTMLAttributes<HTMLTextAreaElement> & InvalidProps>(
    function Textarea({ className, invalid, ...rest }, ref) {
        return (
            <textarea
                ref={ref}
                aria-invalid={invalid || undefined}
                className={cn(control, 'min-h-24 py-2.5 leading-relaxed', className)}
                {...rest}
            />
        );
    },
);

export const Select = forwardRef<HTMLSelectElement, SelectHTMLAttributes<HTMLSelectElement> & InvalidProps>(
    function Select({ className, invalid, children, ...rest }, ref) {
        return (
            <div className="relative">
                <select
                    ref={ref}
                    aria-invalid={invalid || undefined}
                    className={cn(control, 'h-10 appearance-none pr-9', className)}
                    {...rest}
                >
                    {children}
                </select>
                <ChevronDown
                    className="pointer-events-none absolute top-1/2 right-3 size-4 -translate-y-1/2 text-muted"
                    aria-hidden
                />
            </div>
        );
    },
);

export function PasswordInput({ className, invalid, ...rest }: InputHTMLAttributes<HTMLInputElement> & InvalidProps) {
    const [visible, setVisible] = useState(false);

    return (
        <div className="relative">
            <Input
                type={visible ? 'text' : 'password'}
                invalid={invalid}
                className={cn('pr-11', className)}
                {...rest}
            />
            <button
                type="button"
                onClick={() => setVisible((v) => !v)}
                aria-label={visible ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'}
                aria-pressed={visible}
                className="absolute top-1/2 right-1.5 grid size-8 -translate-y-1/2 place-items-center rounded-md text-muted transition-colors hover:bg-sunken hover:text-ink"
            >
                {visible ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
            </button>
        </div>
    );
}

interface FieldProps {
    label: string;
    htmlFor?: string;
    error?: string;
    hint?: ReactNode;
    required?: boolean;
    className?: string;
    children: ReactNode;
}

/** A label, a control, a hint, and the server's error for it. */
export function Field({ label, htmlFor, error, hint, required, className, children }: FieldProps) {
    return (
        <div className={cn('space-y-1.5', className)}>
            <label htmlFor={htmlFor} className="flex items-center gap-1 text-sm font-medium text-ink">
                {label}
                {required && (
                    <span className="text-accent" aria-hidden>
                        *
                    </span>
                )}
            </label>
            {children}
            {hint && !error && <p className="text-[13px] leading-snug text-muted">{hint}</p>}
            <FieldError message={error} />
        </div>
    );
}

export function FieldError({ message, id }: { message?: string; id?: string }) {
    if (!message) {
        return null;
    }

    return (
        <motion.p
            id={id}
            role="alert"
            initial={{ opacity: 0, y: -4 }}
            animate={{ opacity: 1, y: 0 }}
            className="flex items-start gap-1.5 text-[13px] leading-snug text-danger"
        >
            <AlertCircle className="mt-px size-3.5 shrink-0" aria-hidden />
            {message}
        </motion.p>
    );
}

interface CheckboxProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
    label: ReactNode;
    description?: ReactNode;
}

export function Checkbox({ label, description, className, id, ...rest }: CheckboxProps) {
    const auto = useId();
    const inputId = id ?? auto;

    return (
        <label htmlFor={inputId} className={cn('flex cursor-pointer items-start gap-3', className)}>
            <input
                id={inputId}
                type="checkbox"
                className="checkbox-tinta mt-0.5 size-4 shrink-0 cursor-pointer appearance-none rounded border border-line-strong bg-surface transition-colors checked:border-accent checked:bg-accent disabled:cursor-not-allowed disabled:opacity-50"
                {...rest}
            />
            <span className="text-sm leading-snug">
                <span className="font-medium text-ink">{label}</span>
                {description && <span className="mt-0.5 block text-[13px] text-muted">{description}</span>}
            </span>
        </label>
    );
}

interface SwitchProps {
    checked: boolean;
    onChange: (checked: boolean) => void;
    label: ReactNode;
    description?: ReactNode;
    disabled?: boolean;
}

export function Switch({ checked, onChange, label, description, disabled }: SwitchProps) {
    return (
        <div className="flex items-start justify-between gap-6">
            <div className="text-sm leading-snug">
                <div className="font-medium text-ink">{label}</div>
                {description && <div className="mt-0.5 text-[13px] text-muted">{description}</div>}
            </div>
            <button
                type="button"
                role="switch"
                aria-checked={checked}
                aria-label={typeof label === 'string' ? label : undefined}
                disabled={disabled}
                onClick={() => onChange(!checked)}
                className={cn(
                    'relative mt-0.5 h-6 w-11 shrink-0 rounded-full border transition-colors duration-300 disabled:opacity-50',
                    checked ? 'border-accent bg-accent' : 'border-line-strong bg-sunken',
                )}
            >
                <motion.span
                    layout
                    transition={{ type: 'spring', stiffness: 500, damping: 32 }}
                    className={cn(
                        'absolute top-0.5 size-4.5 rounded-full bg-white shadow-sm',
                        checked ? 'right-0.5' : 'left-0.5',
                    )}
                />
            </button>
        </div>
    );
}
