// The login and signup pages. Someone who is already logged in has no
// business here, so they're sent on to where they were going.

import { redirect } from '@sveltejs/kit';
import { loadSession, session } from '$lib/session.svelte';
import { safeRedirect } from '$lib/redirect';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = async ({ fetch, url }) => {
	await loadSession(fetch);
	if (session.user) {
		redirect(307, safeRedirect(url.searchParams.get('redirectTo')));
	}
};
