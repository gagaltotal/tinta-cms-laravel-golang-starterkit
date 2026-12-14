import { Link, type InertiaLinkProps } from '@inertiajs/react';
import { Loader2 } from 'lucide-react';
import { forwardRef, type ButtonHTMLAttributes } from 'react';
import { cn } from '@/lib/utils';

export type ButtonVariant = 'primary' | 'accent' | 'secondary' | 'ghost' | 'danger' | 'soft';
export type ButtonSize = 'sm' | 'md' | 'lg' | 'icon';

const base =
    'relative inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-lg font-medium select-none ' +
    'transition-[background-color,color,border-color,box-shadow,transform] duration-200 ' +
    'active:scale-[0.98] disabled:pointer-events-none disabled:opacity-50';

const variants: Record<ButtonVariant, string> = {
    primary: 'bg-ink text-paper hover:bg-ink-soft',
    accent: 'bg-accent text-accent-ink hover:bg-accent-strong',
    secondary: 'border border-line-strong bg-surface text-ink hover:bg-sunken',
    ghost: 'text-ink-soft hover:bg-sunken hover:text-ink',
    danger: 'bg-danger text-paper hover:opacity-90',
    soft: 'bg-accent-soft text-accent hover:bg-accent-soft/60',
};

const sizes: Record<ButtonSize, string> = {
    sm: 'h-8 px-3 text-[13px]',
    md: 'h-10 px-4 text-sm',
    lg: 'h-12 px-6 text-[15px]',
    icon: 'size-9',
};

export function buttonClass(variant: ButtonVariant = 'primary', size: ButtonSize = 'md', className?: string): string {
    return cn(base, variants[variant], sizes[size], className);
}

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    size?: ButtonSize;
    loading?: boolean;
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
    { variant, size, loading, className, children, disabled, type = 'button', ...rest },
    ref,
) {
    return (
        <button
            ref={ref}
            type={type}
            disabled={disabled || loading}
            aria-busy={loading || undefined}
            className={buttonClass(variant, size, className)}
            {...rest}
        >
            {loading && <Loader2 className="size-4 animate-spin" aria-hidden />}
            {children}
        </button>
    );
});

interface ButtonLinkProps extends Omit<InertiaLinkProps, 'size'> {
    variant?: ButtonVariant;
    size?: ButtonSize;
}

export function ButtonLink({ variant, size, className, ...rest }: ButtonLinkProps) {
    return <Link className={buttonClass(variant, size, className)} {...rest} />;
}
