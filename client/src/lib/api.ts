import { PUBLIC_API_URL } from '$env/static/public';

/**
 * Full URL of a backend endpoint, e.g. `apiUrl('/api/login')`.
 * The base URL comes from PUBLIC_API_URL in client/.env.
 */
export function apiUrl(path: string): string {
	return PUBLIC_API_URL.replace(/\/+$/, '') + path;
}
