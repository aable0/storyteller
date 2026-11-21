<script lang="ts">
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import {
		charCount,
		checkTurn,
		looksLikeManySentences,
		maxTurnLength,
		trimLikeServer,
		type Story
	} from '$lib/stories';

	interface Props {
		story: Story;
		/** The turn being written (story.currentTurn.number). */
		turn: number;
		/** Called after the turn was saved, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while the turn is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { story, turn, onchange, busy = $bindable(false) }: Props = $props();

	// The text survives the page's auto-refresh: the page keeps this
	// component mounted for as long as it's still your turn.
	let text = $state('');
	let errorCode = $state('');

	const count = $derived(charCount(trimLikeServer(text)));
	const max = $derived(maxTurnLength(story));
	// Live check with the server's rules. An empty box isn't an error
	// until they try to send it.
	const liveError = $derived(trimLikeServer(text) === '' ? '' : checkTurn(story, text));
	const manySentences = $derived(story.limitType === 'sentence' && looksLikeManySentences(text));

	async function submit(event?: SubmitEvent) {
		event?.preventDefault();
		// The button is disabled while sending, but the Enter shortcut
		// isn't, so a quick second Enter must not send the turn again.
		if (busy) return;
		errorCode = checkTurn(story, text);
		if (errorCode) return;

		busy = true;
		const result = await api(`/api/stories/${story.id}/contributions`, {
			method: 'POST',
			body: { turn, text }
		});
		busy = false;

		if (result.ok) {
			text = '';
			await onchange();
			return;
		}
		errorCode = result.code;
		// The story moved on (or ended, or you were removed from it)
		// since the page was loaded: show the current version. The error
		// stays visible to explain why.
		if (
			['turn_taken', 'not_your_turn', 'story_finished', 'story_not_found'].includes(result.code)
		) {
			await onchange();
		}
	}

	// In a sentence, line breaks aren't allowed, so Enter sends instead.
	// Elsewhere Ctrl+Enter (or Cmd+Enter) sends.
	function handleKeydown(event: KeyboardEvent & { currentTarget: HTMLTextAreaElement }) {
		if (event.key !== 'Enter' || event.isComposing) return;
		const sends = story.limitType === 'sentence' ? !event.shiftKey : event.ctrlKey || event.metaKey;
		if (sends) {
			event.preventDefault();
			void submit();
		}
	}
</script>

<form onsubmit={submit} class="space-y-2">
	<label for="turn-text" class="block font-medium">{m.story_write_label({ number: turn })}</label>
	{#if story.limitType === 'word'}
		<input
			id="turn-text"
			bind:value={text}
			oninput={() => (errorCode = '')}
			placeholder={m.story_write_placeholder_word()}
			autocomplete="off"
			class="block w-full rounded-md border-0 px-2 py-2 text-gray-900 ring-1 ring-inset ring-gray-300"
		/>
	{:else}
		<textarea
			id="turn-text"
			bind:value={text}
			oninput={() => (errorCode = '')}
			onkeydown={handleKeydown}
			placeholder={m.story_write_placeholder()}
			rows={story.limitType === 'sentence' ? 2 : 5}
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

	<!-- Full width on phones: easier to hit with a thumb. -->
	<button class="btn btn-blue w-full sm:w-auto" disabled={busy || liveError !== ''}>
		{m.story_write_submit()}
	</button>
</form>
