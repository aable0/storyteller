import { api } from '$lib/api';
import type { StorySummary } from '$lib/stories';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, parent }) => {
	// Wait for the login check in (app)/+layout.ts, so a logged-out
	// visitor is redirected instead of also firing this request.
	await parent();
	const result = await api<{ stories: StorySummary[] }>('/api/stories', { fetch });
	return result.ok
		? { stories: result.data.stories, errorCode: '' }
		: { stories: null, errorCode: result.code };
};
