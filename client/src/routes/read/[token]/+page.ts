// A finished story's public read-only page. It's outside the (app) and
// (auth) route groups, so it needs no login and runs no login check:
// the token in the URL is the permission.

import { api } from '$lib/api';
import type { PublicStory } from '$lib/stories';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => {
	const result = await api<{ story: PublicStory }>(
		`/api/shared/${encodeURIComponent(params.token)}`,
		{ fetch }
	);
	return result.ok
		? { story: result.data.story, errorCode: '' }
		: { story: null, errorCode: result.code };
};
