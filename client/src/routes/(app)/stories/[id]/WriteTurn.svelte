<script lang="ts">
	import { api } from '$lib/api';
	import { m } from '$lib/paraglide/messages';
	import { checkTurn, liveTurnError, type Story } from '$lib/stories';
	import TurnTextField from './TurnTextField.svelte';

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
</script>

<form onsubmit={submit} class="space-y-2">
	<TurnTextField
		{story}
		id="turn-text"
		label={m.story_write_label({ number: turn })}
		bind:value={text}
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
