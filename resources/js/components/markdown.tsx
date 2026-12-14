import { memo, type ReactNode } from 'react';
import ReactMarkdown, { type Components } from 'react-markdown';
import remarkGfm from 'remark-gfm';

/** The text of React children, for heading ids. */
function textOf(node: ReactNode): string {
    if (typeof node === 'string' || typeof node === 'number') {
        return String(node);
    }
    if (Array.isArray(node)) {
        return node.map(textOf).join('');
    }
    if (node && typeof node === 'object' && 'props' in node) {
        return textOf((node as { props: { children?: ReactNode } }).props.children);
    }

    return '';
}

export function slugify(text: string): string {
    return text
        .toLowerCase()
        .normalize('NFKD')
        .replace(/[\u0300-\u036f]/g, '')
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-+|-+$/g, '');
}

export interface Heading {
    depth: number;
    text: string;
    id: string;
}

/** The h2 and h3 headings of a Markdown text, for the table of contents. */
export function extractHeadings(markdown: string): Heading[] {
    const headings: Heading[] = [];
    let fenced = false;
    for (const line of markdown.split('\n')) {
        if (/^\s*(```|~~~)/.test(line)) {
            fenced = !fenced;
            continue;
        }
        if (fenced) {
            continue;
        }
        const match = /^(#{2,3})\s+(.+?)\s*#*\s*$/.exec(line);
        if (match) {
            const text = match[2].replace(/[*_`~]|\[([^\]]*)\]\([^)]*\)/g, '$1').trim();
            headings.push({ depth: match[1].length, text, id: slugify(text) });
        }
    }

    return headings;
}

function isExternal(href: string): boolean {
    return /^https?:\/\//i.test(href) && new URL(href).origin !== window.location.origin;
}

function heading(Tag: 'h2' | 'h3' | 'h4') {
    return function Heading({ children }: { children?: ReactNode }) {
        return <Tag id={slugify(textOf(children))}>{children}</Tag>;
    };
}

/*
 * react-markdown turns Markdown into React elements, one by one. It never uses
 * innerHTML and it drops raw HTML from the text, so a post can't inject script.
 * Its default URL filter also removes javascript: links; the overrides below are
 * a second check that allows only web, mail and same-site addresses.
 */
const components: Components = {
    h2: heading('h2'),
    h3: heading('h3'),
    h4: heading('h4'),
    a({ href, children }) {
        const safe = href && /^(https?:|mailto:|\/|#)/i.test(href) ? href : undefined;
        if (!safe) {
            return <span>{children}</span>;
        }
        const external = isExternal(safe);

        return (
            <a href={safe} {...(external ? { target: '_blank', rel: 'noopener noreferrer nofollow ugc' } : {})}>
                {children}
            </a>
        );
    },
    img({ src, alt }) {
        const safe = typeof src === 'string' && /^(https:\/\/|\/(?!\/))/i.test(src) ? src : undefined;
        if (!safe) {
            return null;
        }

        return <img src={safe} alt={alt ?? ''} loading="lazy" decoding="async" referrerPolicy="no-referrer" />;
    },
};

/** Renders Markdown as the reader sees it. */
export const Markdown = memo(function Markdown({ children }: { children: string }) {
    return (
        <div className="prose-tinta">
            <ReactMarkdown remarkPlugins={[remarkGfm]} components={components}>
                {children}
            </ReactMarkdown>
        </div>
    );
});
