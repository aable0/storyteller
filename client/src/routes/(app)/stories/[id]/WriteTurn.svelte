<script lang="ts" module>
	/**
	 * A half-written turn. The page keeps it (bound to WriteTurn), so it
	 * survives the writing box closing, e.g. when the host skips your
	 * turn, and is back when your turn comes round again.
	 */
	export interface TurnDraft {
		storyId: number;
		/** The turn the text was started for. */
		turn: number;
		text: string;
	}
</script>

<script lang="ts">
	import { api } from '$lib/api';
	import { m } from '$lib/paraglide/messages';
	import { checkTurn, liveTurnError, type Story } from '$lib/stories';
	import TurnTextField from './TurnTextField.svelte';

	interface Props {
		story: Story;
		/** The turn being written (story.currentTurn.number). */
		turn: number;
		/** The text being written (bindable; see TurnDraft). */
		draft: TurnDraft;
		/** Called after the turn was saved, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while the turn is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { story, turn, draft = $bindable(), onchange, busy = $bindable(false) }: Props = $props();

	// SvelteKit reuses the page between stories, so a draft for another
	// story counts as empty here.
	const text = $derived(draft.storyId === story.id ? draft.text : '');
	function setText(value: string) {
		// Starting to type remembers which turn the text is for.
		draft = { storyId: story.id, turn: text === '' ? turn : draft.turn, text: value };
	}

	// The turn moved on under the text: the host skipped it, and it came
	// back to you before you sent (between two refreshes, or while the
	// box was closed). The text was written before the newer parts.
	const stale = $derived(text !== '' && draft.turn !== turn);

	let errorCode = $state('');

	async function submit(event?: SubmitEvent) {
		event?.preventDefault();
		// The button is disabled while sending, but the Enter shortcut
		// isn't, so a quick second Enter must not send the turn again.
		if (busy) return;
		if (stale) {
			// Don't send it as the new turn unseen. Say why, and count it
			// as seen: sending again goes to the current turn.
			draft = { ...draft, turn };
			errorCode = 'turn_moved';
			return;
		}
		errorCode = checkTurn(story, text);
		if (errorCode) return;

		busy = true;
		const result = await api(`/api/stories/${story.id}/contributions`, {
			method: 'POST',
			body: { turn, text }
		});
		busy = false;

		if (result.ok) {
			draft = { storyId: story.id, turn, text: '' };
			await onchange();
			return;
		}
		errorCode = result.code;
		// The story moved on (or ended, or you were removed from it)
		// since the page was loaded: show the current version. The error
		// stays visible to explain why, and the text is kept.
		if (
			['turn_taken', 'not_your_turn', 'story_finished', 'story_not_found'].includes(result.code)
		) {
			await onchange();
			// The error said the page now shows the latest version, so the
			// text counts as seen against the new turn (if it's still yours).
			if (draft.storyId === story.id) draft = { ...draft, turn };
		}
	}
</script>

<form onsubmit={submit} class="space-y-2">
	<TurnTextField
		{story}
		id="turn-text"
		label={m.story_write_label({ number: turn })}
		bind:value={() => text, setText}
		bind:errorCode
		onsend={() => void submit()}
	/>
	<!-- Full width on phones: easier to hit with a thumb. -->
	<button
		class="btn btn-blue w-full sm:w-auto"
		disabled={busy || liveTurnError(story, text) !== ''}
	>
		{m.story_write_submit()}
	</button>
</form>
