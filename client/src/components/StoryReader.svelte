<script lang="ts">
	// A finished story as a book page: a cream "paper" card with the
	// title, who wrote it, when it was finished, the text with a drop cap,
	// and "The End". Used by the library (members) and the public link.
	// Its controls (back, "who wrote what", Download PDF, and the page's
	// own `actions`) sit in a row above the card, in view while reading
	// the top; `panel` shows under that row (the library's share link).
	import type { Snippet } from 'svelte';
	import { m } from '$lib/paraglide/messages';
	import { getLocale } from '$lib/paraglide/runtime';
	import { hasDropCap } from '$lib/stories';
	import StoryText from './StoryText.svelte';
	import Button from './ui/Button.svelte';
	import ToggleButton from './ui/ToggleButton.svelte';

	interface Props {
		story: {
			title: string;
			finishedAt: string | null;
			/** The byline (members, then removed members who wrote a turn). */
			authors: { username: string }[];
			contributions: { turn: number; author: { username: string }; text: string }[];
		};
		/**
		 * The book PDF's API URL. A plain link: the server answers with
		 * `Content-Disposition: attachment`, so the browser downloads it.
		 */
		pdfUrl: string;
		/** A link back, e.g. to the library. */
		back?: { href: string; label: string };
		actions?: Snippet;
		panel?: Snippet;
	}

	let { story, pdfUrl, back, actions, panel }: Props = $props();
	let showAuthors = $state(false);

	// "alice, bob and cem" / "alice, bob ve cem", in the interface language.
	const names = $derived(
		new Intl.ListFormat(getLocale(), { style: 'long', type: 'conjunction' }).format(
			story.authors.map((author) => author.username)
		)
	);
	const finished = $derived(
		story.finishedAt
			? new Intl.DateTimeFormat(getLocale(), { dateStyle: 'long' }).format(
					new Date(story.finishedAt)
				)
			: ''
	);
</script>

<div class="mx-auto mb-4 flex max-w-2xl flex-wrap items-center gap-2">
	{#if back}
		<a
			href={back.href}
			class="mr-auto inline-flex min-h-11 items-center gap-1 rounded-control text-control text-ink underline decoration-accent decoration-2 underline-offset-4"
			><span aria-hidden="true">←</span> {back.label}</a
		>
	{/if}
	<div class="ml-auto flex flex-wrap items-center gap-2">
		{#if story.contributions.length > 0}
			<ToggleButton label={m.story_show_authors()} bind:pressed={showAuthors}>
				<span aria-hidden="true" class="font-serif text-lg leading-none"
					>A<sup class="font-sans text-[0.6em] font-semibold">12</sup></span
				>
			</ToggleButton>
		{/if}
		<!-- A plain link: the server answers with Content-Disposition:
		     attachment. data-sveltekit-reload keeps SvelteKit's router out
		     of it if the API ever shares the app's origin. -->
		<Button href={pdfUrl} data-sveltekit-reload>
			<span aria-hidden="true">⤓</span>
			{m.reader_download_pdf()}
		</Button>
		{#if actions}
			{@render actions()}
		{/if}
	</div>
</div>
{#if panel}
	<div class="mx-auto max-w-2xl">
		{@render panel()}
	</div>
{/if}

<article
	class="mx-auto max-w-2xl rounded-lg bg-amber-50 px-5 py-10 text-stone-900 shadow-2xl shadow-black/50 sm:px-12 sm:py-14"
>
	<header class="text-center font-serif">
		<h1 class="break-words text-3xl font-semibold tracking-wide sm:text-4xl">{story.title}</h1>
		<!-- No uppercase here: usernames keep the case their owners chose. -->
		<p class="mt-3 text-sm tracking-wide text-stone-500">
			{m.reader_by({ names })}
		</p>
		{#if finished}
			<p class="mt-1 text-sm text-stone-500">{m.reader_finished_on({ date: finished })}</p>
		{/if}
		<!-- Three asterisks, as in the PDF (Newsreader has no ⁂). -->
		<p aria-hidden="true" class="mt-6 pl-[0.6em] tracking-[0.6em] text-stone-400">***</p>
	</header>

	<div class="mt-6 text-lg leading-8 sm:text-xl sm:leading-9">
		{#if story.contributions.length === 0}
			<p class="text-center font-serif italic text-stone-500">{m.reader_empty()}</p>
		{:else}
			<!-- The drop cap goes on the paragraph: ::first-letter only works
			     on block elements, not on the inline spans inside it. With
			     author colours on there's none, because the first "letter"
			     would be the first author's number, nor when the text doesn't
			     start with a letter or digit (the PDF follows the same rule). -->
			<StoryText
				contributions={story.contributions}
				authors={story.authors}
				{showAuthors}
				variant="paper"
				proseClass={showAuthors || !hasDropCap(story.contributions[0].text)
					? ''
					: 'first-letter:float-left first-letter:mr-2 first-letter:mt-1 first-letter:text-6xl first-letter:font-semibold first-letter:leading-[0.8] first-letter:text-amber-900'}
			/>
		{/if}
	</div>

	<p class="mt-12 text-center font-serif text-lg italic text-stone-600">
		<span aria-hidden="true">❦</span>
		{m.reader_the_end()}
	</p>
</article>
