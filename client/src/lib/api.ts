import { PUBLIC_API_URL } from '$env/static/public';

/**
 * Full URL of a backend endpoint, e.g. `apiUrl('/api/login')`.
 * The base URL comes from PUBLIC_API_URL in client/.env.
 */
export function apiUrl(path: string): string {
	return PUBLIC_API_URL.replace(/\/+$/, '') + path;
}

/** A user as the API returns it (never includes the password hash). */
export interface User {
	id: number;
	username: string;
	email: string;
}

/**
 * The outcome of an API call: either the parsed JSON body, or the
 * error `code` from the backend (see docs/api.md). `network_error`
 * means the backend couldn't be reached at all.
 */
export type ApiResult<T> = { ok: true; data: T } | { ok: false; code: string; status: number };

interface ApiOptions {
	method?: 'GET' | 'POST';
	/** Sent as JSON. */
	body?: unknown;
	/** Pass the `fetch` given to a `load` function when calling from one. */
	fetch?: typeof fetch;
}

let unauthenticatedHandler: (() => void) | null = null;

/**
 * Registers what to do when the backend says the login is gone (an
 * `unauthenticated` error), e.g. because it expired while the page was
 * open. `session.svelte.ts` registers the handler; it lives there rather
 * than here so this file doesn't need to import the session (which
 * imports this file).
 */
export function onUnauthenticated(handler: () => void): void {
	unauthenticatedHandler = handler;
}

/**
 * Calls the backend. Always sends the login cookie, and never throws:
 * failures come back as `{ ok: false, code }` so the page can show a
 * message for the code.
 */
export async function api<T>(path: string, options: ApiOptions = {}): Promise<ApiResult<T>> {
	const doFetch = options.fetch ?? fetch;
	const hasBody = options.body !== undefined;

	let response: Response;
	try {
		response = await doFetch(apiUrl(path), {
			method: options.method ?? 'GET',
			headers: hasBody ? { 'Content-Type': 'application/json' } : undefined,
			body: hasBody ? JSON.stringify(options.body) : undefined,
			// Send and accept the httpOnly `jwt` cookie, even though the
			// API is on another origin (port) during development.
			credentials: 'include'
		});
	} catch {
		return { ok: false, code: 'network_error', status: 0 };
	}

	let json: unknown = null;
	try {
		json = await response.json();
	} catch {
		// Not JSON (e.g. a proxy error page). Handled below.
	}

	if (response.ok && json !== null) {
		return { ok: true, data: json as T };
	}
	const code = errorCode(json);
	// `/api/me` answering "unauthenticated" is how loadSession finds out
	// nobody is logged in, so it's not a lost login.
	if (code === 'unauthenticated' && path !== '/api/me') {
		unauthenticatedHandler?.();
	}
	return { ok: false, code, status: response.status };
}

/**
 * True for failures that say nothing about the data itself: the server
 * couldn't be reached, or failed unexpectedly. A page that already shows
 * data keeps showing it after such a failure, instead of an error.
 */
export function isTransientError(code: string): boolean {
	return code === 'network_error' || code === 'internal_error';
}

function errorCode(json: unknown): string {
	if (
		typeof json === 'object' &&
		json !== null &&
		'code' in json &&
		typeof json.code === 'string'
	) {
		return json.code;
	}
	return 'internal_error';
}
