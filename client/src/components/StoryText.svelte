<script lang="ts">
	// A story's text as one piece of prose. With "Show who wrote what" on,
	// each part is in its author's colour and starts with the author's
	// number, explained by a legend above the text (colour alone must not
	// be the only cue). Used by the story page (dark) and the reader (paper).
	import { authorColour, authorNumbers } from '$lib/authorColours';
	import { m } from '$lib/paraglide/messages';
	import AuthorLegend from './AuthorLegend.svelte';

	interface Props {
		contributions: {
			turn: number;
			author: { username: string };
			text: string;
			editedAt?: string | null;
		}[];
		/** The byline: it sets each author's number and colour. */
		authors: { username: string }[];
		/** Colour each part by its author, with numbers and a legend. */
		showAuthors?: boolean;
		/** Underline the newest part (the story page does, to show what changed). */
		highlightLast?: boolean;
		variant?: 'dark' | 'paper';
		/** Extra classes for the prose paragraph, e.g. a drop cap. */
		proseClass?: string;
		/** Mark edited parts (only the story page does; the reader shows the final text). */
		showEdited?: boolean;
	}

	let {
		contributions,
		authors,
		showAuthors = false,
		highlightLast = false,
		variant = 'dark',
		proseClass = '',
		showEdited = false
	}: Props = $props();

	const numbers = $derived(authorNumbers(authors));
</script>

{#if showAuthors}
	<div class="mb-4">
		<AuthorLegend {authors} {variant} />
	</div>
{/if}

<!-- The newest part is underlined in sage: a shape, not only a colour,
     and it stays readable across line breaks (a background didn't).
     Hovering a part shows its author. Only the spans keep line breaks
     (pre-wrap): on the <p> it would also show this template's
     indentation as spaces. An edited part says so in its hover title.
     A screen reader hears "alice:" instead of the visual number. -->
<p class="break-words font-serif {proseClass}">
	{#each contributions as contribution, i (contribution.turn)}
		{@const n = showAuthors ? numbers.get(contribution.author.username) : undefined}
		<span
			title={showEdited && contribution.editedAt
				? m.story_part_title_edited({ username: contribution.author.username })
				: contribution.author.username}
			class="whitespace-pre-wrap {n ? authorColour(n, variant).text : ''} {highlightLast &&
			i === contributions.length - 1
				? 'underline decoration-accent decoration-[1.5px] underline-offset-[5px]'
				: ''}"
			>{#if n}<sup aria-hidden="true" class="mr-0.5 font-sans text-[0.65em] font-semibold">{n}</sup
				><span class="sr-only">{`${contribution.author.username}: `}</span
				>{/if}{contribution.text}</span
		>{#if n && showEdited && contribution.editedAt}{' '}<span
				class="font-sans text-meta {variant === 'paper' ? 'text-stone-600' : 'text-muted'}"
				>({m.story_edited()})</span
			>
		{/if}{' '}
	{/each}
</p>
