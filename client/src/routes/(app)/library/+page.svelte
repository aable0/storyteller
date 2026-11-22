<script lang="ts">
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { getLocale } from '$lib/paraglide/runtime';
	import type { StorySummary } from '$lib/stories';
	import { pageTitle } from '$lib/title';
	import Button from '../../../components/ui/Button.svelte';
	import EmptyState from '../../../components/ui/EmptyState.svelte';
	import Notice from '../../../components/ui/Notice.svelte';

	let { data } = $props();

	// The finished stories you're in (the list comes from the layout),
	// most recently finished first.
	const finished = $derived(
		(data.stories ?? [])
			.filter((story) => story.status === 'finished')
			.sort((a, b) => (b.finishedAt ?? '').localeCompare(a.finishedAt ?? ''))
	);
	// The same date format as the reader ("November 21, 2026").
	const dateFormat = $derived(new Intl.DateTimeFormat(getLocale(), { dateStyle: 'long' }));

	// "alice, bob and cem", in the interface language.
	function byline(story: StorySummary): string {
		return new Intl.ListFormat(getLocale(), { style: 'long', type: 'conjunction' }).format(
			(story.authors ?? story.members).map((author) => author.username)
		);
	}
</script>

<svelte:head><title>{pageTitle(m.nav_library())}</title></svelte:head>

<h1 class="font-serif text-title font-semibold text-ink">{m.nav_library()}</h1>

{#if data.storiesErrorCode}
	<div class="mt-8">
		<Notice tone="error">{errorMessage(data.storiesErrorCode)}</Notice>
	</div>
{:else if finished.length > 0}
	<ul class="mt-8 grid gap-4 sm:grid-cols-2">
		{#each finished as story (story.id)}
			<li>
				<!-- A book on a shelf: who wrote it, how it starts, when it ended. -->
				<a
					href="/library/{story.id}"
					class="group flex h-full flex-col gap-2 rounded-sheet border border-line bg-raised p-5 transition-colors hover:border-field motion-reduce:transition-none"
				>
					<span
						class="break-words font-serif text-xl font-semibold text-ink decoration-accent decoration-2 underline-offset-4 group-hover:underline"
					>
						{story.title}
					</span>
					<span class="break-words text-sm text-muted">{m.reader_by({ names: byline(story) })}</span
					>
					{#if story.opening}
						<span class="break-words font-serif italic text-ink">“{story.opening}”</span>
					{/if}
					<span class="mt-auto pt-1 text-meta text-muted">
						{#if story.finishedAt}
							{m.reader_finished_on({ date: dateFormat.format(new Date(story.finishedAt)) })} ·
						{/if}
						{m.dashboard_parts({ count: story.partCount })}
					</span>
				</a>
			</li>
		{/each}
	</ul>
{:else}
	<EmptyState title={m.library_empty_title()} description={m.library_empty_hint()}>
		{#snippet action()}
			<Button href="/">{m.story_back()}</Button>
		{/snippet}
	</EmptyState>
{/if}
