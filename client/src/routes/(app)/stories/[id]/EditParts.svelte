<script lang="ts">
	// "Edit my parts": the visible text as a list, where each of your own
	// parts has an Edit button. The host's edits apply at once; anyone
	// else's go to the host as a request.
	import { api } from '$lib/api';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import {
		checkTurn,
		editStatusText,
		liveTurnError,
		type EditRequest,
		type Story
	} from '$lib/stories';
	import TurnTextField from './TurnTextField.svelte';

	interface Props {
		story: Story;
		/** Called after an edit was sent, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while an edit is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { story, onchange, busy = $bindable(false) }: Props = $props();

	const isHost = $derived(story.host.id === session.user?.id);
	// Your own requests, by turn. The host never has any.
	const requests = $derived(
		new Map<number, EditRequest>(
			story.editRequests
				.filter((request) => request.requester.id === session.user?.id)
				.map((request) => [request.turn, request])
		)
	);

	// The open edit box and its text live here, not in the list rows, so
	// the page's auto-refresh (which replaces `story`) keeps a half-typed
	// edit. The box closes by itself if its part leaves the list (blind
	// mode can hide it).
	let editingTurn = $state<number | null>(null);
	let text = $state('');
	let errorCode = $state('');
	const editing = $derived(
		story.contributions.find(
			(part) => part.turn === editingTurn && part.author.id === session.user?.id
		)
	);

	function open(turn: number, current: string) {
		editingTurn = turn;
		// Start from your pending proposal if there is one, so a second
		// edit builds on it instead of on the old text.
		const pending = requests.get(turn);
		text =
			pending?.status === 'pending' && pending.proposedText !== null
				? pending.proposedText
				: current;
		errorCode = '';
	}

	async function submit(event?: SubmitEvent) {
		event?.preventDefault();
		if (busy || !editing) return;
		errorCode = checkTurn(story, text);
		if (errorCode) return;

		busy = true;
		const result = await api(`/api/stories/${story.id}/contributions/${editing.turn}/edit`, {
			method: 'POST',
			body: { text }
		});
		busy = false;

		if (result.ok) {
			editingTurn = null;
			await onchange();
			return;
		}
		errorCode = result.code;
		// The page is out of date (the part got hidden, the story ended, or
		// you were removed): show the current version.
		if (['contribution_not_found', 'story_finished', 'story_not_found'].includes(result.code)) {
			await onchange();
		}
	}
</script>

<div class="space-y-3">
	<p class="text-sm text-gray-400">
		{isHost ? m.story_edit_hint_host() : m.story_edit_hint_member()}
		{#if story.visibility === 'blind'}
			{m.story_edit_hint_blind()}
		{/if}
	</p>

	<ol class="space-y-2">
		{#each story.contributions as part (part.turn)}
			{@const mine = part.author.id === session.user?.id}
			{@const request = requests.get(part.turn)}
			<li class="break-words rounded-md px-3 py-2 {mine ? 'bg-gray-900' : ''}">
				<p>
					<span class="text-blue-400">{part.author.username}:</span>
					<span class="whitespace-pre-wrap font-serif">{part.text}</span>
					{#if part.editedAt}
						<span class="text-xs text-gray-500">({m.story_edited()})</span>
					{/if}
				</p>

				{#if mine && request}
					<p
						class="mt-1 text-sm {request.status === 'pending' ? 'text-amber-300' : 'text-gray-400'}"
					>
						{editStatusText(request.status)}
						{#if request.proposedText !== null && request.status !== 'approved'}
							<span class="block whitespace-pre-wrap font-serif text-gray-300"
								>{m.story_edit_proposed()} {request.proposedText}</span
							>
						{/if}
					</p>
				{/if}

				{#if mine && editing?.turn === part.turn}
					<form onsubmit={submit} class="mt-2 space-y-2">
						<TurnTextField
							{story}
							id="edit-turn-{part.turn}"
							label={m.story_edit_label({ number: part.turn })}
							bind:value={text}
							bind:errorCode
							onsend={() => void submit()}
							rows={3}
						/>
						<div class="flex flex-wrap gap-2">
							<button
								class="btn btn-blue text-sm"
								disabled={busy || liveTurnError(story, text) !== ''}
							>
								{isHost ? m.story_edit_save_host() : m.story_edit_save_member()}
							</button>
							<button
								type="button"
								class="btn btn-secondary text-sm"
								onclick={() => (editingTurn = null)}
							>
								{m.story_edit_cancel()}
							</button>
						</div>
					</form>
				{:else if mine}
					<button
						class="mt-1 rounded px-2 py-0.5 text-sm text-gray-400 hover:bg-gray-800 hover:text-blue-300"
						aria-label={m.story_edit_button_label({ number: part.turn })}
						onclick={() => open(part.turn, part.text)}
					>
						{m.story_edit_button()}
					</button>
				{/if}
			</li>
		{/each}
	</ol>
</div>
