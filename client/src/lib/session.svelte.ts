// Who is logged in, shared by every page.
//
// The login cookie is httpOnly, so JavaScript can't look inside it.
// Instead we ask the backend (`GET /api/me`) once, and keep the answer
// here. Login, signup and logout update it directly.
//
// `session` is a `$state` object: components that read `session.user`
// re-render when it changes. Its properties are changed, but the object
// itself is never replaced, because an exported `$state` can't be
// reassigned.

import { goto } from '$app/navigation';
import { navigating } from '$app/state';
import { api, onUnauthenticated, type User } from './api';
import { loginUrl } from './redirect';

export const session = $state<{
	user: User | null;
	loaded: boolean;
	/** Why the last `/api/me` failed ('' if it didn't), e.g. `network_error`. */
	errorCode: string;
}>({
	user: null,
	loaded: false,
	errorCode: ''
});

let pending: Promise<void> | null = null;

/**
 * Fills `session` from `/api/me` the first time it's called; later calls
 * return immediately. Call it from a `load` function, passing its `fetch`.
 */
export function loadSession(fetchFn: typeof fetch): Promise<void> {
	if (session.loaded) return Promise.resolve();
	// Share one request if several loads ask at the same time.
	pending ??= fetchMe(fetchFn).finally(() => (pending = null));
	return pending;
}

async function fetchMe(fetchFn: typeof fetch): Promise<void> {
	const result = await api<{ user: User }>('/api/me', { fetch: fetchFn });
	if (result.ok) {
		setUser(result.data.user);
	} else {
		session.user = null;
		// Only trust a clear "not logged in". After a network or server
		// error, ask again on the next navigation.
		session.loaded = result.code === 'unauthenticated';
		session.errorCode = result.code === 'unauthenticated' ? '' : result.code;
	}
}

/** Records the user after a successful login or signup. */
export function setUser(user: User): void {
	session.user = user;
	session.loaded = true;
	session.errorCode = '';
}

/** Logs out on the server (deletes the cookie) and forgets the user here. */
export async function logout(): Promise<void> {
	await api('/api/logout', { method: 'POST' });
	// Forget the user even if the request failed: the page should not
	// keep showing someone as logged in after they clicked "Log out".
	session.user = null;
	session.loaded = true;
}

// When any API call says the login is gone (it expired, or the cookie
// was deleted), forget the user and send them to the login page, which
// brings them back here afterwards.
onUnauthenticated(() => {
	session.user = null;
	session.loaded = true;
	// If this happened while loading the next page (a link was clicked),
	// come back to that page, not the one still in the address bar.
	const url = navigating.to?.url ?? new URL(location.href);
	if (url.pathname !== '/login') void goto(loginUrl(url.pathname + url.search));
});
