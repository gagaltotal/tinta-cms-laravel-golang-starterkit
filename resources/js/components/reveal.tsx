import { motion, useReducedMotion } from 'motion/react';
import type { ReactNode } from 'react';

/** Fades and lifts its children into place the first time they scroll into view. */
export function Reveal({
    children,
    delay = 0,
    y = 22,
    className,
    as = 'div',
}: {
    children: ReactNode;
    delay?: number;
    y?: number;
    className?: string;
    as?: 'div' | 'li' | 'section' | 'article';
}) {
    const reduce = useReducedMotion();
    const Component = motion[as];

    return (
        <Component
            className={className}
            initial={reduce ? false : { opacity: 0, y }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true, margin: '0px 0px -8% 0px' }}
            transition={{ duration: 0.7, delay, ease: [0.16, 1, 0.3, 1] }}
        >
            {children}
        </Component>
    );
}

/** A headline whose words rise one after another. */
export function WordReveal({
    text,
    className,
    delay = 0,
    accentLast = false,
}: {
    text: string;
    className?: string;
    delay?: number;
    accentLast?: boolean;
}) {
    const reduce = useReducedMotion();
    const words = text.split(' ');

    return (
        <span className={className}>
            {words.map((word, i) => (
                <span key={`${word}-${i}`} className="inline-block overflow-hidden pb-[0.12em] align-bottom">
                    <motion.span
                        className={
                            accentLast && i === words.length - 1 ? 'inline-block text-accent italic' : 'inline-block'
                        }
                        initial={reduce ? false : { y: '110%' }}
                        animate={{ y: 0 }}
                        transition={{ duration: 0.9, delay: delay + i * 0.07, ease: [0.16, 1, 0.3, 1] }}
                    >
                        {word}
                        {'\u00a0'}
                    </motion.span>
                </span>
            ))}
        </span>
    );
}
