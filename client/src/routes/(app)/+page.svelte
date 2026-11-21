<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';
</script>

<svelte:head><title>{pageTitle(m.nav_dashboard())}</title></svelte:head>

<!-- The dashboard. Phase 3 adds creating stories; Phase 4 lists them here. -->
<h1 class="text-3xl font-bold">{m.nav_dashboard()}</h1>
<p class="mt-2 text-gray-300">{m.dashboard_welcome({ username: session.user?.username ?? '' })}</p>

<section class="mt-8 rounded-lg border border-dashed border-gray-700 p-8 text-center">
	<p class="text-lg">{m.dashboard_empty_title()}</p>
	<p class="mt-2 text-gray-400">{m.dashboard_empty_hint()}</p>
	<a href="/tellStory" class="mt-4 inline-block text-gray-300 underline">
		{m.dashboard_preview_link()}
	</a>
</section>
