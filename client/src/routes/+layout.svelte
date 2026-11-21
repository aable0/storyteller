<script lang="ts">
	import '../app.css';
	import { navigating } from '$app/state';
	import { getLocale } from '$lib/paraglide/runtime';

	let { children } = $props();

	// Tell the browser (screen readers, hyphenation, spell check) which
	// language the page is in. app.html says "en" until this runs; the
	// language only changes through a page reload, so once is enough.
	document.documentElement.lang = getLocale();
</script>

<!-- A thin bar at the top while the next page loads (e.g. on a slow
     phone connection). Auto-refresh isn't a navigation, so it never
     shows this. The bar fades in after a moment, so quick page changes
     don't flicker (see .nav-progress in app.css). -->
{#if navigating.to}
	<div class="fixed inset-x-0 top-0 z-50 h-0.5 overflow-hidden" aria-hidden="true">
		<div class="nav-progress h-full w-1/3 bg-blue-500"></div>
	</div>
{/if}

{@render children()}
