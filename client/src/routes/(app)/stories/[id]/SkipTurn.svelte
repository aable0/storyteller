<script lang="ts">
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';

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
	const confirming = $derived(confirmingTurn === turn);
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

<section>
	{#if confirming}
		<p class="text-sm text-gray-300">
			{own ? m.story_skip_confirm_own() : m.story_skip_confirm({ username })}
		</p>
		<div class="mt-2 flex flex-wrap gap-2">
			<button
				class="btn bg-amber-700 text-sm text-white hover:bg-amber-800"
				onclick={skip}
				disabled={busy}
			>
				{m.story_skip_yes()}
			</button>
			<button class="btn btn-secondary text-sm" onclick={() => (confirmingTurn = null)}>
				{m.story_skip_cancel()}
			</button>
		</div>
	{:else}
		<button
			class="btn btn-secondary text-sm"
			onclick={() => {
				errorCode = '';
				confirmingTurn = turn;
			}}
		>
			{m.story_skip_button()}
		</button>
	{/if}
	{#if errorCode}
		<p role="alert" class="mt-2 text-sm text-red-400">{errorMessage(errorCode)}</p>
	{/if}
</section>
