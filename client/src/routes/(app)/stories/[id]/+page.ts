import { api, isTransientError } from '$lib/api';
import { session } from '$lib/session.svelte';
import type { Story } from '$lib/stories';
import type { PageLoad } from './$types';

// The last story that loaded, and for whom. The page refreshes itself
// every 20 s; if one refresh can't reach the server, it keeps showing
// this version (marked stale) instead of replacing the story, and the
// writing box with its half-written text, by an error. Safe as a module
// variable because the app renders only in the browser (ssr = false).
let last: { userId: number; story: Story } | null = null;

export const load: PageLoad = async ({ fetch, params, parent }) => {
	// Wait for the login check in (app)/+layout.ts first.
	await parent();
	const userId = session.user?.id;
	const result = await api<{ story: Story }>(`/api/stories/${encodeURIComponent(params.id)}`, {
		fetch
	});
	if (result.ok) {
		if (userId !== undefined) last = { userId, story: result.data.story };
		return { story: result.data.story, errorCode: '', stale: false };
	}
	if (
		isTransientError(result.code) &&
		last !== null &&
		last.userId === userId &&
		String(last.story.id) === params.id
	) {
		return { story: last.story, errorCode: '', stale: true };
	}
	return { story: null, errorCode: result.code, stale: false };
};
