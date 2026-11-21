// Every page inside (app)/ needs a login. The folder name in parentheses
// is a SvelteKit "route group": it groups pages without appearing in the
// URL, so (app)/library is still /library.

import { redirect } from '@sveltejs/kit';
import { loadSession, session } from '$lib/session.svelte';
import { loginUrl } from '$lib/redirect';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = async ({ fetch, url }) => {
	await loadSession(fetch);
	if (!session.user) {
		// Remember where they wanted to go, so login can bring them back.
		redirect(307, loginUrl(url.pathname + url.search));
	}
};
