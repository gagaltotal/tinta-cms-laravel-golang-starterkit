/**
 * The CSRF token for requests made with fetch. Inertia sends it by itself; this
 * is only for requests we make ourselves. The XSRF-TOKEN cookie always holds the
 * current token, including right after the user signs in, so it is read first.
 */
export function csrfToken(): string {
    const cookie = document.cookie.split('; ').find((part) => part.startsWith('XSRF-TOKEN='));
    if (cookie) {
        return decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
    }

    return document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
}

export class RequestError extends Error {
    constructor(
        message: string,
        public status: number,
        public errors: Record<string, string> = {},
    ) {
        super(message);
    }
}

/** Sends a request that expects JSON back, with the CSRF token attached. */
export async function sendJson<T>(url: string, init: RequestInit = {}): Promise<T> {
    const headers = new Headers(init.headers);
    headers.set('Accept', 'application/json');
    headers.set('X-Requested-With', 'XMLHttpRequest');
    headers.set('X-XSRF-TOKEN', csrfToken());

    const response = await fetch(url, { ...init, headers, credentials: 'same-origin' });
    if (!response.ok) {
        let errors: Record<string, string> = {};
        let message = 'Permintaan gagal. Coba lagi.';
        try {
            const body = (await response.json()) as { errors?: Record<string, string | string[]>; message?: string };
            if (body.errors) {
                errors = Object.fromEntries(
                    Object.entries(body.errors).map(([key, value]) => [key, Array.isArray(value) ? value[0] : value]),
                );
                message = Object.values(errors)[0] ?? message;
            } else if (body.message) {
                message = body.message;
            }
        } catch {
            // The body was not JSON; keep the generic message.
        }
        throw new RequestError(message, response.status, errors);
    }

    return (await response.json()) as T;
}
