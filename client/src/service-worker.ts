/// <reference types="@sveltejs/kit" />
/// <reference no-default-lib="true"/>
/// <reference lib="esnext" />
/// <reference lib="webworker" />

// The service worker: it makes the app installable ("Add to Home
// Screen") and shows push notifications. SvelteKit builds this file to
// /service-worker.js and registers it on every page. The wording of the
// notifications is in $lib/pushNotification.ts.
//
// It deliberately has no `fetch` handler and caches nothing: the app is
// always loaded from the server, so a deploy can never leave an old
// version stuck on a phone (see docs/decisions.md).

import { buildNotification, readPushData } from '$lib/pushNotification';

const sw = self as unknown as ServiceWorkerGlobalScope;

// A new version takes over at once instead of waiting for every
// StoryTeller tab to close. Safe, because it holds no cached files.
sw.addEventListener('install', () => {
	void sw.skipWaiting();
});
sw.addEventListener('activate', (event) => {
	event.waitUntil(sw.clients.claim());
});

// A push notification arrives (see "What a push carries" in docs/api.md).
// It is always shown: browsers expect every push to show something, and
// iOS stops delivering to a site whose pushes don't.
sw.addEventListener('push', (event) => {
	const { title, options } = buildNotification(readPushData(event.data));
	event.waitUntil(sw.registration.showNotification(title, options));
});

// Clicking a notification opens the page it is about.
sw.addEventListener('notificationclick', (event) => {
	event.notification.close();
	const url = notificationUrl(event.notification.data);
	event.waitUntil(openPage(url));
});

/** The app path stored with a notification, or the dashboard. */
function notificationUrl(data: unknown): string {
	const url = (data as { url?: unknown } | null)?.url;
	return typeof url === 'string' && url.startsWith('/') ? url : '/';
}

/**
 * Shows `url` in a StoryTeller window:
 * - a window already there is just focused;
 * - otherwise an open window is focused and told to go there. The page
 *   navigates itself (SvelteKit's `goto`), so a half-typed turn in it
 *   survives, which a full page load (`client.navigate`) would lose;
 * - with no window open, a new one opens.
 */
async function openPage(url: string): Promise<void> {
	const windows = await sw.clients.matchAll({ type: 'window', includeUncontrolled: true });
	const target = new URL(url, sw.location.origin).href;
	const same = windows.find((client) => client.url === target);
	if (same) {
		await same.focus();
		return;
	}
	const open = windows[0];
	if (open) {
		await open.focus();
		open.postMessage({ type: 'navigate', url });
		return;
	}
	await sw.clients.openWindow(url);
}
