<script lang="ts">
	// The text box for a story part, with the story's limit checked while
	// typing: used for writing a turn (WriteTurn) and for editing one
	// (EditParts). The form around it sends the text.
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import {
		charCount,
		liveTurnError,
		looksLikeManySentences,
		maxTurnLength,
		trimLikeServer,
		type Story
	} from '$lib/stories';

	interface Props {
		story: Pick<Story, 'limitType' | 'limitChars'>;
		id: string;
		label: string;
		/** The text (bindable). */
		value: string;
		/** An error from sending (bindable); typing clears it. */
		errorCode: string;
		/** Called by the keyboard shortcut that sends the text. */
		onsend: () => void;
		/** Rows for a multi-line box (a sentence always gets 2). */
		rows?: number;
	}

	let {
		story,
		id,
		label,
		value = $bindable(),
		errorCode = $bindable(),
		onsend,
		rows = 5
	}: Props = $props();

	const count = $derived(charCount(trimLikeServer(value)));
	const max = $derived(maxTurnLength(story));
	const liveError = $derived(liveTurnError(story, value));
	const manySentences = $derived(story.limitType === 'sentence' && looksLikeManySentences(value));

	// In a sentence, line breaks aren't allowed, so Enter sends instead.
	// Elsewhere Ctrl+Enter (or Cmd+Enter) sends.
	function handleKeydown(event: KeyboardEvent & { currentTarget: HTMLTextAreaElement }) {
		if (event.key !== 'Enter' || event.isComposing) return;
		const sends = story.limitType === 'sentence' ? !event.shiftKey : event.ctrlKey || event.metaKey;
		if (sends) {
			event.preventDefault();
			onsend();
		}
	}
</script>

<label for={id} class="block font-medium">{label}</label>
{#if story.limitType === 'word'}
	<input
		{id}
		bind:value
		oninput={() => (errorCode = '')}
		placeholder={m.story_write_placeholder_word()}
		autocomplete="off"
		class="block w-full rounded-md border-0 px-2 py-2 text-gray-900 ring-1 ring-inset ring-gray-300"
	/>
{:else}
	<textarea
		{id}
		bind:value
		oninput={() => (errorCode = '')}
		onkeydown={handleKeydown}
		placeholder={m.story_write_placeholder()}
		rows={story.limitType === 'sentence' ? 2 : rows}
		class="block w-full rounded-md border-0 px-2 py-2 text-gray-900 ring-1 ring-inset ring-gray-300"
	></textarea>
{/if}

<div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1 text-sm">
	<div class="min-w-0 flex-1 space-y-1">
		{#if errorCode || liveError}
			<p role="alert" class="text-red-400">{errorMessage(errorCode || liveError)}</p>
		{:else if manySentences}
			<p class="text-yellow-300">{m.story_write_many_sentences()}</p>
		{/if}
	</div>
	{#if story.limitType !== 'word'}
		<span class="shrink-0 tabular-nums {count > max ? 'text-red-400' : 'text-gray-400'}">
			{m.story_write_counter({ count, max })}
		</span>
	{/if}
</div>
