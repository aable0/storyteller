<script lang="ts">
	// The key for author colours: each author's number, colour swatch and
	// name, in byline order. Shown above the text by StoryText.
	import { authorColour, type ColourVariant } from '$lib/authorColours';
	import { m } from '$lib/paraglide/messages';

	interface Props {
		authors: { username: string }[];
		variant: ColourVariant;
	}

	let { authors, variant }: Props = $props();
</script>

<ul
	aria-label={m.story_authors_legend()}
	class="flex flex-wrap gap-x-4 gap-y-1 text-sm {variant === 'paper' ? 'font-serif' : ''}"
>
	{#each authors as author, i (author.username)}
		{@const colour = authorColour(i + 1, variant)}
		<li class="flex items-center gap-1.5 {colour.text}">
			<span aria-hidden="true" class="inline-block h-3 w-3 rounded-sm {colour.swatch}"></span>
			<span class="font-semibold tabular-nums">{i + 1}</span>
			<span class="break-all">{author.username}</span>
		</li>
	{/each}
</ul>
