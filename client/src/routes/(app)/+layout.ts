// Every page inside (app)/ needs a login. The folder name in parentheses
// is a SvelteKit "route group": it groups pages without appearing in the
// URL, so (app)/library is still /library.
//
// This load also fetches the user's story list. Every page in the group
// gets it in `data` (layout data is merged into page data): the
// navigation shows how many stories are waiting for you, the dashboard
// lists the active ones and the library the finished ones.

import { error, redirect } from '@sveltejs/kit';
import { api, isTransientError } from '$lib/api';
import { loadSession, session } from '$lib/session.svelte';
import { loginUrl } from '$lib/redirect';
import type { StorySummary } from '$lib/stories';
import type { LayoutLoad } from './$types';

// The last list that loaded, and whose it is. If a later refresh fails
// only because the server couldn't be reached, the pages keep showing
// this one (marked stale) instead of an error. Safe as a module variable
// because the app renders only in the browser (ssr = false): there's one
// copy per browser tab, not one shared by every visitor.
let last: { userId: number; stories: StorySummary[] } | null = null;

export const load: LayoutLoad = async ({ fetch, url }) => {
	// SvelteKit reruns a layout load only when something it *read* changes
	// (or on invalidateAll). Reading the path on every run makes it rerun
	// on every navigation, so the list and the "waiting" count are fresh
	// after creating or joining a story, not only after the next refresh.
	const target = url.pathname + url.search;

	await loadSession(fetch);
	if (!session.user) {
		// The server couldn't be reached (or failed), so we don't know
		// whether anyone is logged in. Show the error page with "Try again"
		// rather than a login form that can't work either.
		if (isTransientError(session.errorCode)) error(503, { message: session.errorCode });
		// Remember where they wanted to go, so login can bring them back.
		redirect(307, loginUrl(target));
	}
	const userId = session.user.id;

	const result = await api<{ stories: StorySummary[] }>('/api/stories', { fetch });
	if (result.ok) {
		last = { userId, stories: result.data.stories };
		return { stories: result.data.stories, storiesErrorCode: '', storiesStale: false };
	}
	if (isTransientError(result.code) && last !== null && last.userId === userId) {
		return { stories: last.stories, storiesErrorCode: '', storiesStale: true };
	}
	return { stories: null, storiesErrorCode: result.code, storiesStale: false };
};
