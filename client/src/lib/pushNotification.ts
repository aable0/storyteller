// What a push notification says and where it leads, from the message
// the server sends (see "What a push carries" in docs/api.md). Used by
// the service worker (src/service-worker.ts); kept here, apart from the
// worker's events, so it can be tested.
//
// The server sends no text, only what happened, the story's ID and
// title, maybe a username, and the language of this device. The text
// comes from the normal translations, in that language: the worker
// can't read the page's language (it lives in localStorage).
import { m } from '$lib/paraglide/messages';
import { baseLocale, locales, type Locale } from '$lib/paraglide/runtime';

/** The notification to show: its title and `showNotification` options. */
export interface BuiltNotification {
	title: string;
	options: NotificationOptions & { renotify?: boolean };
}

interface Payload {
	kind?: unknown;
	storyId?: unknown;
	title?: unknown;
	name?: unknown;
	locale?: unknown;
}

const ICON = '/icons/icon-192.png';
const BADGE = '/icons/badge-96.png';

/**
 * Builds the notification for a push message's JSON. Anything it doesn't
 * understand still gives a notification (iOS stops delivering to a site
 * whose pushes show nothing), a general one that opens the dashboard.
 */
export function buildNotification(data: unknown): BuiltNotification {
	const p: Payload = data !== null && typeof data === 'object' ? data : {};
	const locale: Locale = locales.includes(p.locale as Locale) ? (p.locale as Locale) : baseLocale;
	const options = { locale };
	const storyId = typeof p.storyId === 'number' && p.storyId > 0 ? p.storyId : undefined;
	const storyTitle = typeof p.title === 'string' && p.title !== '' ? p.title : undefined;
	const name = typeof p.name === 'string' ? p.name : '';
	const appName = m.app_name({}, options);

	const notification = (
		body: string,
		url: string,
		tag: string,
		title = storyTitle ?? appName
	): BuiltNotification => ({
		title,
		options: {
			body,
			icon: ICON,
			badge: BADGE,
			lang: locale,
			// A newer notification about the same story replaces the older
			// one (the server's Topic is the same). Turn news and edit news
			// are kept apart, so an edit answer can't hide "your turn".
			tag,
			// Replacing one still alerts (sound or vibration on Android).
			renotify: true,
			data: { url }
		}
	});

	if (p.kind === 'test') {
		return notification(m.push_test({}, options), '/settings', 'test', appName);
	}
	if (storyId === undefined) {
		return notification(m.push_fallback({}, options), '/', 'news', appName);
	}
	const story = `/stories/${storyId}`;
	const turnTag = `turn-${storyId}`;
	const editTag = `edit-${storyId}`;
	switch (p.kind) {
		case 'your_turn':
			return notification(m.push_your_turn({}, options), story, turnTag);
		case 'turn_written':
			return notification(m.push_turn_written({ name }, options), story, turnTag);
		case 'turn_passed':
			return notification(m.push_turn_passed({ name }, options), story, turnTag);
		case 'story_finished':
			return notification(m.push_story_finished({}, options), `/library/${storyId}`, turnTag);
		case 'edit_requested':
			return notification(m.push_edit_requested({ name }, options), story, editTag);
		case 'edit_approved':
			return notification(m.push_edit_approved({}, options), story, editTag);
		case 'edit_rejected':
			return notification(m.push_edit_rejected({}, options), story, editTag);
		default:
			return notification(m.push_fallback({}, options), story, turnTag);
	}
}

/**
 * Whether `url` is a path inside the app, like `/stories/7`. Not
 * `//other.site/…` or `/\other.site`, which browsers read as another site.
 */
export function isAppPath(url: unknown): url is string {
	return typeof url === 'string' && /^\/(?![/\\])/.test(url);
}

/** Reads a push event's JSON, or undefined if it isn't JSON. */
export function readPushData(data: { json(): unknown } | null): unknown {
	try {
		return data?.json();
	} catch {
		return undefined;
	}
}
