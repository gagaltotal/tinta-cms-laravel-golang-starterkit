export interface Site {
    name: string;
    tagline: string;
    description: string;
    allow_registration: boolean;
    posts_per_page: number;
    footer_text: string;
    logo_id: number | null;
    logo_url: string;
    favicon_id: number | null;
    favicon_url: string;
    favicon_mime: string;
}

export interface AuthUser {
    id: number;
    name: string;
    email: string;
    initials: string;
    roles: string[];
}

export interface Auth {
    user: AuthUser;
    permissions: string[];
}

export interface NavPage {
    title: string;
    slug: string;
}

export interface Toast {
    type: 'success' | 'error';
    message: string;
}

/** Props every page receives from the server. */
export interface SharedProps {
    site: Site;
    auth: Auth | null;
    footerPages?: NavPage[];
    errors: Record<string, string>;
    [key: string]: unknown;
}

export interface Meta {
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number;
    to: number;
}

export interface Paged<T> {
    data: T[];
    meta: Meta;
}

export interface Ref {
    id: number;
    name: string;
    slug: string;
}

export interface Cover {
    id: number;
    url: string;
    alt: string;
    width: number | null;
    height: number | null;
}

export interface Author {
    name: string;
    initials: string;
    bio: string | null;
}

export interface PostCardData {
    id: number;
    title: string;
    slug: string;
    excerpt: string;
    reading_minutes: number;
    published_at: string | null;
    featured: boolean;
    author: Author | null;
    category: Ref | null;
    cover: Cover | null;
}

export interface PostDetailData extends PostCardData {
    content: string;
    meta_description: string | null;
    tags: Ref[];
    updated_at: string;
}

export interface CategoryCount {
    id: number;
    name: string;
    slug: string;
    posts: number;
}

export interface TagCount {
    name: string;
    slug: string;
    posts: number;
}

export type PostState = 'draft' | 'scheduled' | 'published';

export interface Option {
    id: number;
    name: string;
}
