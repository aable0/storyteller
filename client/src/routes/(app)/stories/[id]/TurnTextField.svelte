<script lang="ts">
	// The text box for a story part, with the story's limit checked while
	// typing: used for writing a turn (WriteTurn) and for editing one
	// (EditParts). The form around it sends the text. It's in the story's
	// serif font, so what you type looks like what you're continuing.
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
	import TextArea from '../../../../components/ui/TextArea.svelte';
	import TextField from '../../../../components/ui/TextField.svelte';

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
		rows = 3
	}: Props = $props();

	const count = $derived(charCount(trimLikeServer(value)));
	const max = $derived(maxTurnLength(story));
	const liveError = $derived(liveTurnError(story, value));
	const error = $derived(errorCode || liveError ? errorMessage(errorCode || liveError) : '');
	const manySentences = $derived(story.limitType === 'sentence' && looksLikeManySentences(value));

	// In a sentence, line breaks aren't allowed, so Enter sends instead.
	// Elsewhere Ctrl+Enter (or Cmd+Enter) sends. (A one-word box is an
	// <input>, where Enter submits the form anyway.)
	function handleKeydown(event: KeyboardEvent & { currentTarget: HTMLTextAreaElement }) {
		if (event.key !== 'Enter' || event.isComposing) return;
		const sends = story.limitType === 'sentence' ? !event.shiftKey : event.ctrlKey || event.metaKey;
		if (sends) {
			event.preventDefault();
			onsend();
		}
	}
</script>

{#if story.limitType === 'word'}
	<TextField
		{id}
		{label}
		serif
		bind:value
		oninput={() => (errorCode = '')}
		placeholder={m.story_write_placeholder_word()}
		autocomplete="off"
		autocapitalize="off"
		{error}
	/>
{:else}
	<TextArea
		{id}
		{label}
		serif
		bind:value
		oninput={() => (errorCode = '')}
		onkeydown={handleKeydown}
		placeholder={m.story_write_placeholder()}
		rows={story.limitType === 'sentence' ? 2 : rows}
		{error}
		hint={manySentences ? m.story_write_many_sentences() : ''}
		hintTone="warning"
		counter={m.story_write_counter({ count, max })}
		counterOver={count > max}
	/>
{/if}
