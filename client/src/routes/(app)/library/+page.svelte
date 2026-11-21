<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
</script>

<svelte:head><title>{pageTitle(m.nav_library())}</title></svelte:head>

<!-- Finished stories. Phase 4 fills this page. -->
<h1 class="text-3xl font-bold">{m.nav_library()}</h1>

<section class="mt-8 rounded-lg border border-dashed border-gray-700 p-8 text-center">
	<p class="text-lg">{m.library_empty_title()}</p>
	<p class="mt-2 text-gray-400">{m.library_empty_hint()}</p>
</section>
