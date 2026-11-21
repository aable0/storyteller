<script lang="ts">
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { getLocale } from '$lib/paraglide/runtime';
	import { pageTitle } from '$lib/title';

	let { data } = $props();

	// The finished stories you're in (the list comes from the layout),
	// most recently finished first.
	const finished = $derived(
		(data.stories ?? [])
			.filter((story) => story.status === 'finished')
			.sort((a, b) => (b.finishedAt ?? '').localeCompare(a.finishedAt ?? ''))
	);
	const dateFormat = new Intl.DateTimeFormat(getLocale(), { dateStyle: 'medium' });
</script>

<svelte:head><title>{pageTitle(m.nav_library())}</title></svelte:head>

<h1 class="text-3xl font-bold">{m.nav_library()}</h1>

{#if data.storiesErrorCode}
	<p role="alert" class="mt-8 text-red-400">{errorMessage(data.storiesErrorCode)}</p>
{:else if finished.length > 0}
	<ul class="mt-8 grid gap-4 sm:grid-cols-2">
		{#each finished as story (story.id)}
			<li>
				<!-- A book on a shelf: the amber edge is its spine. -->
				<a
					href="/library/{story.id}"
					class="block h-full rounded-md border-l-4 border-amber-200/70 bg-gray-950 px-4 py-4 ring-1 ring-gray-800 hover:bg-gray-900"
				>
					<span class="block break-words font-serif text-lg font-semibold">{story.title}</span>
					{#if story.finishedAt}
						<span class="mt-1 block text-sm text-gray-400">
							{m.reader_finished_on({ date: dateFormat.format(new Date(story.finishedAt)) })}
						</span>
					{/if}
				</a>
			</li>
		{/each}
	</ul>
{:else}
	<section class="mt-8 rounded-lg border border-dashed border-gray-700 p-8 text-center">
		<p class="text-lg">{m.library_empty_title()}</p>
		<p class="mt-2 text-gray-400">{m.library_empty_hint()}</p>
	</section>
{/if}
