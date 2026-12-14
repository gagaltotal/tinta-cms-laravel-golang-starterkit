import { animate, motion, useReducedMotion } from 'motion/react';
import { useEffect, useRef } from 'react';
import { formatNumber } from '@/lib/utils';

/** A number that counts up to its value the first time it appears. */
export function CountUp({ value }: { value: number }) {
    const ref = useRef<HTMLSpanElement>(null);
    const reduce = useReducedMotion();

    useEffect(() => {
        if (reduce || !ref.current) {
            return;
        }
        const node = ref.current;
        const controls = animate(0, value, {
            duration: 1.1,
            ease: [0.16, 1, 0.3, 1],
            onUpdate: (latest) => {
                node.textContent = formatNumber(Math.round(latest));
            },
        });

        return () => controls.stop();
    }, [value, reduce]);

    return <span ref={ref}>{formatNumber(value)}</span>;
}

/** Bars for a handful of labelled counts. A table underneath carries the same numbers for screen readers. */
export function BarChart({ data, caption }: { data: { label: string; count: number }[]; caption: string }) {
    const max = Math.max(1, ...data.map((d) => d.count));
    const width = 420;
    const height = 180;
    const pad = { top: 22, bottom: 28 };
    const step = width / data.length;
    const barWidth = Math.min(44, step * 0.56);
    const area = height - pad.top - pad.bottom;

    return (
        <figure>
            <svg viewBox={`0 0 ${width} ${height}`} className="w-full" role="img" aria-label={caption}>
                {[0, 0.5, 1].map((t) => (
                    <line
                        key={t}
                        x1="0"
                        x2={width}
                        y1={pad.top + area * (1 - t)}
                        y2={pad.top + area * (1 - t)}
                        stroke="var(--line)"
                        strokeDasharray={t === 0 ? undefined : '3 5'}
                    />
                ))}
                {data.map((d, i) => {
                    const h = Math.max(d.count === 0 ? 2 : 6, (d.count / max) * area);
                    const x = i * step + (step - barWidth) / 2;
                    const y = pad.top + area - h;
                    const last = i === data.length - 1;

                    return (
                        <g key={d.label}>
                            <motion.rect
                                x={x}
                                y={y}
                                width={barWidth}
                                height={h}
                                rx="5"
                                fill={last ? 'var(--accent)' : 'var(--line-strong)'}
                                initial={{ scaleY: 0 }}
                                animate={{ scaleY: 1 }}
                                transition={{ delay: 0.15 + i * 0.07, duration: 0.8, ease: [0.16, 1, 0.3, 1] }}
                                style={{ transformBox: 'fill-box', transformOrigin: 'bottom' }}
                            />
                            <text
                                x={x + barWidth / 2}
                                y={y - 7}
                                textAnchor="middle"
                                fontSize="11"
                                fontWeight="600"
                                fill="var(--ink)"
                            >
                                {d.count}
                            </text>
                            <text
                                x={x + barWidth / 2}
                                y={height - 8}
                                textAnchor="middle"
                                fontSize="11"
                                fill="var(--muted)"
                            >
                                {d.label}
                            </text>
                        </g>
                    );
                })}
            </svg>
            <figcaption className="sr-only">{caption}</figcaption>
            <div className="sr-only">
                <table>
                    <caption>{caption}</caption>
                    <tbody>
                        {data.map((d) => (
                            <tr key={d.label}>
                                <th scope="row">{d.label}</th>
                                <td>{d.count}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </figure>
    );
}
