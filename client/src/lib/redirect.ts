/**
 * Returns `target` if it is a path on this site (like `/tellStory?x=1`),
 * otherwise `/`.
 *
 * Used for the `?redirectTo=` parameter after login. Without this check, a
 * link like `/login?redirectTo=https://evil.example` would send people to
 * another site right after they log in (an "open redirect").
 */
export function safeRedirect(target: string | null | undefined): string {
	if (!target || !target.startsWith('/')) return '/';
	// Let the URL parser decide where the path really points. It catches
	// tricks a string check would miss, like `//evil.example`, `/\evil.example`
	// or a tab hidden inside `//`.
	const base = 'http://this-site.invalid';
	try {
		const url = new URL(target, base);
		if (url.origin !== base) return '/';
		return url.pathname + url.search + url.hash;
	} catch {
		return '/';
	}
}

/** The login page URL that comes back to `path` after logging in. */
export function loginUrl(path: string): string {
	return '/login?redirectTo=' + encodeURIComponent(path);
}
