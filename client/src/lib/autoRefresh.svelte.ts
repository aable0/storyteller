// Keeps a page's data fresh: it reruns the page's load functions
// (invalidateAll)
// - as soon as a live update says something changed (liveUpdates.svelte.ts),
// - when you come back to the tab,
// - and every 20 seconds while the tab is visible, in case a live update
//   was missed (the stream can drop, or a proxy can hold it back).
// Hidden tabs never refresh.
//
// Call it while a component is being set up (it uses $effect, so it
// stops by itself when the component goes away):
//
//     autoRefresh(() => sending);  // held back while `sending` is true

import { invalidateAll } from '$app/navigation';
import { onLiveUpdate } from '$lib/liveUpdates.svelte';

export const REFRESH_INTERVAL_MS = 20_000;

/**
 * @param paused Checked before each refresh; while it returns true,
 *   refreshes are skipped (e.g. while a turn is being sent). A live
 *   update that arrives meanwhile isn't lost: it refreshes as soon as
 *   paused() turns false.
 */
export function autoRefresh(paused: () => boolean, intervalMs = REFRESH_INTERVAL_MS): void {
	let running = $state(false);
	// A live update asked for a refresh that hasn't run yet: the page was
	// busy, or a refresh was already under way (it may have fetched just
	// before the change).
	let wanted = $state(false);

	async function refresh() {
		if (running || paused() || document.visibilityState !== 'visible') return;
		wanted = false;
		running = true;
		try {
			await invalidateAll();
		} finally {
			running = false;
		}
	}

	// Runs a wanted refresh once nothing holds it back. paused() reads the
	// page's own $state, so this reruns when the page stops being busy.
	$effect(() => {
		if (wanted && !running && !paused()) void refresh();
	});

	$effect(() => {
		let timer: ReturnType<typeof setInterval> | undefined;

		function stop() {
			clearInterval(timer);
			timer = undefined;
		}

		function start() {
			stop();
			timer = setInterval(refresh, intervalMs);
		}

		// Back on the tab: refresh at once, then count 20 s from now.
		// Leaving it: stop the timer altogether.
		function onVisibilityChange() {
			if (document.visibilityState === 'visible') {
				void refresh();
				start();
			} else {
				stop();
			}
		}

		const stopListening = onLiveUpdate(() => {
			wanted = true;
		});
		document.addEventListener('visibilitychange', onVisibilityChange);
		if (document.visibilityState === 'visible') start();
		return () => {
			stop();
			stopListening();
			document.removeEventListener('visibilitychange', onVisibilityChange);
		};
	});
}
