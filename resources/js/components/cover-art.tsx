import { hashString } from '@/lib/utils';

const palettes = [
    ['#c93a19', '#f2c14e', '#1a1712', '#f5f1e8'],
    ['#1f4e5f', '#e8b64c', '#f5f1e8', '#c93a19'],
    ['#2c3e2f', '#d9a441', '#f5f1e8', '#8c2f1b'],
    ['#2b2a6f', '#f26b4e', '#f5f1e8', '#f2c14e'],
    ['#e7dfcb', '#c93a19', '#1a1712', '#7a8f6a'],
    ['#8c2f1b', '#f5f1e8', '#1a1712', '#e8b64c'],
];

/** A small seeded random generator, so a post always gets the same picture. */
function random(seed: number) {
    let a = seed;

    return () => {
        a |= 0;
        a = (a + 0x6d2b79f5) | 0;
        let t = Math.imul(a ^ (a >>> 15), 1 | a);
        t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;

        return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
}

/** Rises from a sun at the horizon: a circle, bands of colour, and a line. */
function Horizon({ p, rnd }: { p: string[]; rnd: () => number }) {
    const cx = 120 + rnd() * 160;
    const r = 60 + rnd() * 36;

    return (
        <>
            <rect width="400" height="300" fill={p[0]} />
            <circle cx={cx} cy={150} r={r} fill={p[1]} />
            {[0, 1, 2, 3].map((i) => (
                <rect
                    key={i}
                    y={168 + i * 34}
                    width="400"
                    height={i % 2 === 0 ? 24 : 10}
                    fill={i % 2 === 0 ? p[2] : p[3]}
                    opacity={i % 2 === 0 ? 1 : 0.9}
                />
            ))}
            <circle
                cx={cx}
                cy={150}
                r={r}
                fill="none"
                stroke={p[3]}
                strokeWidth="2"
                opacity=".6"
                transform="scale(1)"
            />
        </>
    );
}

/** A grid of quarter circles in the Bauhaus manner. */
function Tiles({ p, rnd }: { p: string[]; rnd: () => number }) {
    const size = 100;
    const tiles = [];
    for (let row = 0; row < 3; row++) {
        for (let col = 0; col < 4; col++) {
            const bg = p[Math.floor(rnd() * 4)];
            let fg = p[Math.floor(rnd() * 4)];
            if (fg === bg) {
                fg = p[(p.indexOf(bg) + 1) % 4];
            }
            const x = col * size;
            const y = row * size;
            const flip = Math.floor(rnd() * 4);
            const sx = flip % 2 === 0 ? x : x + size;
            const sy = flip < 2 ? y : y + size;
            tiles.push(
                <g key={`${row}-${col}`}>
                    <rect x={x} y={y} width={size} height={size} fill={bg} />
                    <path
                        d={`M${sx} ${sy} L${sx + (sx === x ? size : -size)} ${sy} A${size} ${size} 0 0 ${flip === 0 || flip === 3 ? 1 : 0} ${sx} ${sy + (sy === y ? size : -size)} Z`}
                        fill={fg}
                    />
                </g>,
            );
        }
    }

    return <>{tiles}</>;
}

/** Concentric arches, like a doorway seen from the street. */
function Arches({ p, rnd }: { p: string[]; rnd: () => number }) {
    const cx = 140 + rnd() * 120;
    const rings = [130, 104, 78, 52, 26];

    return (
        <>
            <rect width="400" height="300" fill={p[2]} />
            {rings.map((r, i) => (
                <path
                    key={r}
                    d={`M${cx - r} 300 V${300 - r} A${r} ${r} 0 0 1 ${cx + r} ${300 - r} V300 Z`}
                    fill={p[i % 4 === 2 ? 3 : i % 4]}
                />
            ))}
            <circle cx={cx} cy={300 - 26} r="9" fill={p[2]} />
        </>
    );
}

/** Diagonal bands with a scatter of dots. */
function Bands({ p, rnd }: { p: string[]; rnd: () => number }) {
    const dots = Array.from({ length: 16 }, (_, i) => ({
        x: rnd() * 400,
        y: rnd() * 300,
        r: 4 + rnd() * 9,
        c: p[1 + (i % 3)],
    }));

    return (
        <>
            <rect width="400" height="300" fill={p[0]} />
            <g transform="rotate(-18 200 150)">
                <rect x="-80" y="30" width="560" height="56" fill={p[1]} />
                <rect x="-80" y="118" width="560" height="20" fill={p[3]} />
                <rect x="-80" y="176" width="560" height="64" fill={p[2]} />
            </g>
            {dots.map((d, i) => (
                <circle key={i} cx={d.x} cy={d.y} r={d.r} fill={d.c} opacity=".85" />
            ))}
        </>
    );
}

const compositions = [Horizon, Tiles, Arches, Bands];

/** A picture made from the post's slug, for posts that have no cover image. */
export function CoverArt({ seed, className }: { seed: string; className?: string }) {
    const hash = hashString(seed);
    const palette = palettes[hash % palettes.length];
    const Composition = compositions[(hash >>> 4) % compositions.length];

    return (
        <svg
            viewBox="0 0 400 300"
            preserveAspectRatio="xMidYMid slice"
            className={className}
            role="presentation"
            aria-hidden
        >
            <Composition p={palette} rnd={random(hash)} />
        </svg>
    );
}
