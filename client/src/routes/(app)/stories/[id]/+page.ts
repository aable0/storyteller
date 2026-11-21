import { api } from '$lib/api';
import type { Story } from '$lib/stories';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, parent }) => {
	// Wait for the login check in (app)/+layout.ts first.
	await parent();
	const result = await api<{ story: Story }>(`/api/stories/${encodeURIComponent(params.id)}`, {
		fetch
	});
	return result.ok
		? { story: result.data.story, errorCode: '' }
		: { story: null, errorCode: result.code };
};
