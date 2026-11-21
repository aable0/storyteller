<script lang="ts">
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { statusLabel } from '$lib/stories';
	import { pageTitle } from '$lib/title';

	let { data } = $props();
</script>

<svelte:head><title>{pageTitle(m.nav_dashboard())}</title></svelte:head>

<!-- The dashboard. Phase 4 adds "your turn" badges and counts. -->
<div class="flex flex-wrap items-center justify-between gap-4">
	<div>
		<h1 class="text-3xl font-bold">{m.nav_dashboard()}</h1>
		<p class="mt-2 text-gray-300">
			{m.dashboard_welcome({ username: session.user?.username ?? '' })}
		</p>
	</div>
	<a href="/stories/new" class="btn btn-blue">{m.dashboard_new_story()}</a>
</div>

{#if data.errorCode}
	<p role="alert" class="mt-8 text-red-400">{errorMessage(data.errorCode)}</p>
{:else if data.stories && data.stories.length > 0}
	<section class="mt-8">
		<h2 class="text-xl font-semibold">{m.dashboard_my_stories()}</h2>
		<ul class="mt-3 divide-y divide-gray-800 rounded-lg border border-gray-800">
			{#each data.stories as story (story.id)}
				<li>
					<a
						href="/stories/{story.id}"
						class="flex items-center justify-between gap-4 px-4 py-3 hover:bg-gray-900"
					>
						<span class="min-w-0 truncate font-medium">{story.title}</span>
						<span class="badge shrink-0">{statusLabel(story.status)}</span>
					</a>
				</li>
			{/each}
		</ul>
	</section>
{:else}
	<section class="mt-8 rounded-lg border border-dashed border-gray-700 p-8 text-center">
		<p class="text-lg">{m.dashboard_empty_title()}</p>
		<p class="mt-2 text-gray-400">{m.dashboard_empty_hint()}</p>
	</section>
{/if}
