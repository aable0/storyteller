// Live updates: one Server-Sent Events stream per tab (GET /api/events,
// see docs/api.md). The server sends an event whenever a story you're in
// changes; it only says which story and what kind of change, never any
// text, so pages simply refetch (autoRefresh listens with onLiveUpdate).
//
// The (app) layout calls liveUpdates() while it's being set up. The
// stream is only open while the tab is visible: a hidden tab holds no
// connection (browsers allow only about 6 per server over HTTP/1.1, and
// a stream keeps one busy), and pages refetch when you come back anyway.

import { apiUrl } from '$lib/api';

/** How long to wait before trying again after the browser gave up. */
export const RETRY_AFTER_FAILURE_MS = 30_000;

const listeners = new Set<() => void>();

/**
 * Calls `listener` whenever something may have changed: an event
 * arrived, or the stream (re)connected, so events may have been missed.
 * Returns a function that stops listening.
 */
export function onLiveUpdate(listener: () => void): () => void {
	listeners.add(listener);
	return () => listeners.delete(listener);
}

function notify() {
	for (const listener of listeners) listener();
}

export function liveUpdates(): void {
	$effect(() => {
		let source: EventSource | null = null;
		let retryTimer: ReturnType<typeof setTimeout> | undefined;

		function close() {
			clearTimeout(retryTimer);
			retryTimer = undefined;
			source?.close();
			source = null;
		}

		function open() {
			close();
			const stream = new EventSource(apiUrl('/api/events'), { withCredentials: true });
			// On every (re)connection, not only the first: events sent while
			// the stream was down, or before it was ready, are lost.
			stream.onopen = notify;
			stream.onmessage = notify;
			stream.onerror = () => {
				// While CONNECTING the browser retries by itself (every 5 s, as
				// the server asks). CLOSED means it gave up, e.g. after a 401 or
				// an answer that isn't a stream: try again later ourselves.
				if (stream.readyState !== EventSource.CLOSED || source !== stream) return;
				source = null;
				retryTimer = setTimeout(() => {
					if (document.visibilityState === 'visible') open();
				}, RETRY_AFTER_FAILURE_MS);
			};
			source = stream;
		}

		function onVisibilityChange() {
			if (document.visibilityState === 'visible') open();
			else close();
		}

		document.addEventListener('visibilitychange', onVisibilityChange);
		if (document.visibilityState === 'visible') open();
		return () => {
			close();
			document.removeEventListener('visibilitychange', onVisibilityChange);
		};
	});
}
