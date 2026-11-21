// Every page inside (app)/ needs a login. The folder name in parentheses
// is a SvelteKit "route group": it groups pages without appearing in the
// URL, so (app)/library is still /library.
//
// This load also fetches the user's story list. Every page in the group
// gets it in `data` (layout data is merged into page data): the
// navigation shows how many stories are waiting for you, the dashboard
// lists the active ones and the library the finished ones.

import { redirect } from '@sveltejs/kit';
import { api } from '$lib/api';
import { loadSession, session } from '$lib/session.svelte';
import { loginUrl } from '$lib/redirect';
import type { StorySummary } from '$lib/stories';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = async ({ fetch, url }) => {
	// SvelteKit reruns a layout load only when something it *read* changes
	// (or on invalidateAll). Reading the path on every run makes it rerun
	// on every navigation, so the list and the "waiting" count are fresh
	// after creating or joining a story, not only after the next refresh.
	const target = url.pathname + url.search;

	await loadSession(fetch);
	if (!session.user) {
		// Remember where they wanted to go, so login can bring them back.
		redirect(307, loginUrl(target));
	}

	const result = await api<{ stories: StorySummary[] }>('/api/stories', { fetch });
	return result.ok
		? { stories: result.data.stories, storiesErrorCode: '' }
		: { stories: null, storiesErrorCode: result.code };
};
