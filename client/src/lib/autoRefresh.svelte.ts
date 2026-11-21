// Keeps a page's data fresh without live updates (see docs/decisions.md):
// it reruns the page's load functions (invalidateAll) when you come back
// to the tab, and every 20 seconds while the tab is visible. Hidden tabs
// never poll.
//
// Call it while a component is being set up (it uses $effect, so it
// stops by itself when the component goes away):
//
//     autoRefresh(() => sending);  // skipped while `sending` is true

import { invalidateAll } from '$app/navigation';

export const REFRESH_INTERVAL_MS = 20_000;

/**
 * @param paused Checked before each refresh; while it returns true,
 *   refreshes are skipped (e.g. while a turn is being sent).
 */
export function autoRefresh(paused: () => boolean, intervalMs = REFRESH_INTERVAL_MS): void {
	$effect(() => {
		let running = false;
		let timer: ReturnType<typeof setInterval> | undefined;

		async function refresh() {
			if (running || paused() || document.visibilityState !== 'visible') return;
			running = true;
			try {
				await invalidateAll();
			} finally {
				running = false;
			}
		}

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

		document.addEventListener('visibilitychange', onVisibilityChange);
		if (document.visibilityState === 'visible') start();
		return () => {
			stop();
			document.removeEventListener('visibilitychange', onVisibilityChange);
		};
	});
}
