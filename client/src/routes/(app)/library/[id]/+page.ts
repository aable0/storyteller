import { redirect } from '@sveltejs/kit';
import { api } from '$lib/api';
import type { Story } from '$lib/stories';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, parent }) => {
	// Wait for the login check in (app)/+layout.ts first.
	await parent();
	const result = await api<{ story: Story }>(`/api/stories/${encodeURIComponent(params.id)}`, {
		fetch
	});
	if (!result.ok) return { story: null, errorCode: result.code };
	// A story that's still being written belongs on its story page.
	if (result.data.story.status === 'active') redirect(307, `/stories/${result.data.story.id}`);
	return { story: result.data.story, errorCode: '' };
};
