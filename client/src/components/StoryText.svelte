<script lang="ts">
	// A story's text: either as one piece of prose, or as a "who wrote
	// what" list. Used by the story page (dark) and the reader (paper).

	interface Props {
		contributions: { turn: number; author: { username: string }; text: string }[];
		/** Show the list with each author's name instead of prose. */
		showAuthors?: boolean;
		/** Highlight the newest part (the story page does, to show what changed). */
		highlightLast?: boolean;
		variant?: 'dark' | 'paper';
		/** Extra classes for the prose paragraph, e.g. a drop cap. */
		proseClass?: string;
	}

	let {
		contributions,
		showAuthors = false,
		highlightLast = false,
		variant = 'dark',
		proseClass = ''
	}: Props = $props();

	const authorClass = $derived(variant === 'paper' ? 'text-stone-500' : 'text-blue-400');
</script>

{#if showAuthors}
	<ol class="space-y-2">
		{#each contributions as contribution (contribution.turn)}
			<li class="break-words">
				<span class={authorClass}>{contribution.author.username}:</span>
				<span class="whitespace-pre-wrap">{contribution.text}</span>
			</li>
		{/each}
	</ol>
{:else}
	<!-- The story as one text. Hovering a part shows its author. Only the
	     spans keep line breaks (pre-wrap): on the <p> it would also show
	     this template's indentation as spaces. -->
	<p class="break-words font-serif {proseClass}">
		{#each contributions as contribution, i (contribution.turn)}
			<span
				title={contribution.author.username}
				class="whitespace-pre-wrap {highlightLast && i === contributions.length - 1
					? 'rounded bg-blue-950'
					: ''}">{contribution.text}</span
			>{' '}
		{/each}
	</p>
{/if}
