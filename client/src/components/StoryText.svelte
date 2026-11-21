<script lang="ts">
	// A story's text: either as one piece of prose, or as a "who wrote
	// what" list. Used by the story page (dark) and the reader (paper).
	import { m } from '$lib/paraglide/messages';

	interface Props {
		contributions: {
			turn: number;
			author: { username: string };
			text: string;
			editedAt?: string | null;
		}[];
		/** Show the list with each author's name instead of prose. */
		showAuthors?: boolean;
		/** Highlight the newest part (the story page does, to show what changed). */
		highlightLast?: boolean;
		variant?: 'dark' | 'paper';
		/** Extra classes for the prose paragraph, e.g. a drop cap. */
		proseClass?: string;
		/** Mark edited parts (only the story page does; the reader shows the final text). */
		showEdited?: boolean;
	}

	let {
		contributions,
		showAuthors = false,
		highlightLast = false,
		variant = 'dark',
		proseClass = '',
		showEdited = false
	}: Props = $props();

	const authorClass = $derived(variant === 'paper' ? 'text-stone-500' : 'text-blue-400');
</script>

{#if showAuthors}
	<ol class="space-y-2">
		{#each contributions as contribution (contribution.turn)}
			<li class="break-words">
				<span class={authorClass}>{contribution.author.username}:</span>
				<span class="whitespace-pre-wrap">{contribution.text}</span>
				{#if showEdited && contribution.editedAt}
					<span class="text-xs text-gray-500">({m.story_edited()})</span>
				{/if}
			</li>
		{/each}
	</ol>
{:else}
	<!-- The story as one text. Hovering a part shows its author. Only the
	     spans keep line breaks (pre-wrap): on the <p> it would also show
	     this template's indentation as spaces. An edited part says so in
	     its hover title. -->
	<p class="break-words font-serif {proseClass}">
		{#each contributions as contribution, i (contribution.turn)}
			<span
				title={showEdited && contribution.editedAt
					? m.story_part_title_edited({ username: contribution.author.username })
					: contribution.author.username}
				class="whitespace-pre-wrap {highlightLast && i === contributions.length - 1
					? 'rounded bg-blue-950'
					: ''}">{contribution.text}</span
			>{' '}
		{/each}
	</p>
{/if}
