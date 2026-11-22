<script lang="ts">
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import InlineConfirm from '../../../../components/ui/InlineConfirm.svelte';

	interface Props {
		storyId: number;
		/** The current turn's number (story.currentTurn.number). */
		turn: number;
		/** Whose turn it is. */
		username: string;
		/** True if it's the host's own turn. */
		own: boolean;
		/** Called after the skip, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while the skip is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { storyId, turn, username, own, onchange, busy = $bindable(false) }: Props = $props();

	// The turn the host clicked "Skip" for. The confirmation only shows
	// while that's still the current turn: if the page refreshes and the
	// turn has moved on meanwhile, "Yes" must not skip the next person.
	let confirmingTurn = $state<number | null>(null);
	let errorCode = $state('');

	async function skip() {
		if (busy || confirmingTurn === null) return;
		busy = true;
		errorCode = '';
		const result = await api(`/api/stories/${storyId}/skip`, {
			method: 'POST',
			body: { turn: confirmingTurn }
		});
		busy = false;
		confirmingTurn = null;
		if (!result.ok) {
			errorCode = result.code;
			// The story changed since the page loaded (the turn was written,
			// or the story ended): show its current state.
			if (['turn_taken', 'story_finished', 'not_host', 'story_not_found'].includes(result.code)) {
				await onchange();
			}
			return;
		}
		await onchange();
	}
</script>

<!-- Open only while `confirmingTurn` is still the current turn (see
     above): a refresh that moves the turn on closes the question. -->
<InlineConfirm
	trigger={own ? m.story_skip_button_own() : m.story_skip_button_named({ username })}
	question={own ? m.story_skip_confirm_own() : m.story_skip_confirm({ username })}
	confirm={m.story_skip_yes()}
	cancel={m.story_skip_cancel()}
	tone="primary"
	bind:open={() => confirmingTurn === turn, (open) => (confirmingTurn = open ? turn : null)}
	{busy}
	error={errorCode ? errorMessage(errorCode) : ''}
	onopen={() => (errorCode = '')}
	onconfirm={skip}
/>
