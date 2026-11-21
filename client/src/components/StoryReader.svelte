<script lang="ts">
	// A finished story as a book page: a cream "paper" card with the
	// title, who wrote it, when it was finished, the text with a drop cap,
	// and "The End". Used by the library (members) and the public link.
	import { m } from '$lib/paraglide/messages';
	import { getLocale } from '$lib/paraglide/runtime';
	import StoryText from './StoryText.svelte';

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
	}

	let { story, pdfUrl }: Props = $props();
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

<article
	class="mx-auto max-w-2xl rounded-lg bg-amber-50 px-5 py-10 text-stone-900 shadow-2xl shadow-black/50 sm:px-12 sm:py-14"
>
	<header class="text-center font-serif">
		<h1 class="break-words text-3xl font-bold tracking-wide sm:text-4xl">{story.title}</h1>
		<!-- No uppercase here: usernames keep the case their owners chose. -->
		<p class="mt-3 text-sm tracking-wide text-stone-500">
			{m.reader_by({ names })}
		</p>
		{#if finished}
			<p class="mt-1 text-sm text-stone-500">{m.reader_finished_on({ date: finished })}</p>
		{/if}
		<p aria-hidden="true" class="mt-6 text-stone-400">⁂</p>
	</header>

	<div class="mt-6 text-lg leading-8 sm:text-xl sm:leading-9">
		{#if story.contributions.length === 0}
			<p class="text-center font-serif italic text-stone-500">{m.reader_empty()}</p>
		{:else}
			<!-- The drop cap goes on the paragraph: ::first-letter only works
			     on block elements, not on the inline spans inside it. With
			     author colours on there's none, because the first "letter"
			     would be the first author's number. -->
			<StoryText
				contributions={story.contributions}
				authors={story.authors}
				{showAuthors}
				variant="paper"
				proseClass={showAuthors
					? ''
					: 'first-letter:float-left first-letter:mr-2 first-letter:mt-1 first-letter:text-6xl first-letter:font-bold first-letter:leading-[0.8] first-letter:text-amber-900'}
			/>
		{/if}
	</div>

	<p class="mt-12 text-center font-serif text-lg italic text-stone-600">
		<span aria-hidden="true">❦</span>
		{m.reader_the_end()}
	</p>
</article>

<div class="mx-auto mt-4 flex max-w-2xl flex-wrap items-center justify-between gap-x-6 gap-y-3">
	{#if story.contributions.length > 0}
		<label class="flex items-center gap-2 text-sm text-gray-300">
			<input type="checkbox" bind:checked={showAuthors} />
			{m.story_show_authors()}
		</label>
	{/if}
	<a href={pdfUrl} class="btn btn-secondary text-sm">
		<span aria-hidden="true">⤓</span>
		{m.reader_download_pdf()}
	</a>
</div>
