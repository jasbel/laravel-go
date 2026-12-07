/**
 * Requests the backoffice makes on its own, outside an Inertia page visit: the
 * photo uploads and autosaves of the capture screen, which must not reload the
 * page the administrator is typing in.
 */

export class RequestError extends Error {}

/** Laravel refreshes this cookie on every response, and falls back to the meta tag of the layout. */
function csrfToken(): string {
    const cookie = document.cookie.split('; ').find((entry) => entry.startsWith('XSRF-TOKEN='));
    if (cookie) {
        return decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
    }

    return document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content ?? '';
}

async function send<T>(method: string, url: string, body?: BodyInit, json?: unknown): Promise<T> {
    const headers: Record<string, string> = { Accept: 'application/json', 'X-XSRF-TOKEN': csrfToken() };
    if (json !== undefined) {
        headers['Content-Type'] = 'application/json';
    }

    const response = await fetch(url, {
        method,
        headers,
        body: json !== undefined ? JSON.stringify(json) : body,
    });
    const payload = await read(response);

    if (!response.ok) {
        throw new RequestError(message(payload) ?? 'No se pudo guardar. Revisa tu señal e intenta de nuevo.');
    }

    return payload as T;
}

async function read(response: Response): Promise<unknown> {
    const text = await response.text();
    if (!text) {
        return undefined;
    }

    try {
        return JSON.parse(text);
    } catch {
        return undefined;
    }
}

function message(payload: unknown): string | undefined {
    if (payload && typeof payload === 'object' && 'message' in payload) {
        const text = (payload as { message: unknown }).message;
        if (typeof text === 'string' && text !== '') {
            return text;
        }
    }

    return undefined;
}

export function postJSON<T>(url: string, data: unknown = {}): Promise<T> {
    return send<T>('POST', url, undefined, data);
}

export function patchJSON<T = void>(url: string, data: unknown): Promise<T> {
    return send<T>('PATCH', url, undefined, data);
}

export function upload<T>(url: string, form: FormData): Promise<T> {
    return send<T>('POST', url, form);
}

export function destroy(url: string): Promise<void> {
    return send<void>('DELETE', url);
}
