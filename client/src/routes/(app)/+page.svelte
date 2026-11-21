<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
</script>

<svelte:head><title>{m.app_name()}</title></svelte:head>

<!-- Placeholder home page. Phase 2 builds the real app shell, Phase 4 the dashboard. -->
<main class="flex flex-col items-center gap-4 p-8 text-white">
	<h1 class="text-4xl">{m.dashboard_welcome({ username: session.user?.username ?? '' })}</h1>
	<p class="text-gray-300">{m.dashboard_coming_soon()}</p>
	<a href="/tellStory" class="text-gray-300 underline">{m.dashboard_preview_link()}</a>
</main>
