import { m } from '$lib/paraglide/messages';

/** The browser tab title for a page, e.g. "Log in · StoryTeller". */
export function pageTitle(page: string): string {
	return m.page_title({ page });
}
