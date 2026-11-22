<script lang="ts">
	// "Edit my parts": the visible text as a list, where each of your own
	// parts has an Edit button. The host's edits apply at once; anyone
	// else's go to the host as a request, which they can withdraw while
	// it waits. A bar at the top (it stays in view while scrolling) says
	// how edits work and has "Done editing".
	import { onMount, tick } from 'svelte';
	import { api } from '$lib/api';
	import { authorColour, authorNumbers } from '$lib/authorColours';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import {
		checkTurn,
		editStatusText,
		liveTurnError,
		trimLikeServer,
		type EditRequest,
		type Story
	} from '$lib/stories';
	import Button from '../../../../components/ui/Button.svelte';
	import TurnTextField from './TurnTextField.svelte';

	interface Props {
		story: Story;
		/** Colour the author names, like the story does with "who wrote what" on. */
		showAuthors?: boolean;
		/** Called after an edit was sent, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** Called by "Done editing". */
		ondone: () => void;
		/** True while an edit is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { story, showAuthors = false, onchange, ondone, busy = $bindable(false) }: Props = $props();

	const isHost = $derived(story.host.id === session.user?.id);
	const numbers = $derived(authorNumbers(story.authors));
	// Your own requests, by turn. The host never has any.
	const requests = $derived(
		new Map<number, EditRequest>(
			story.editRequests
				.filter((request) => request.requester.id === session.user?.id)
				.map((request) => [request.turn, request])
		)
	);

	// The open edit box, and the half-typed text of every part you
	// started editing, by turn. They live here, not in the list rows, so
	// the page's auto-refresh (which replaces `story`) keeps them, and
	// switching the box to another part doesn't lose what you typed in
	// the first. The box closes by itself if its part leaves the list
	// (blind mode can hide it).
	let editingTurn = $state<number | null>(null);
	let drafts = $state<Record<number, string>>({});
	let errorCode = $state('');
	const editing = $derived(
		story.contributions.find(
			(part) => part.turn === editingTurn && part.author.id === session.user?.id
		)
	);
	const text = $derived(editingTurn === null ? '' : (drafts[editingTurn] ?? ''));
	function setText(value: string) {
		if (editingTurn !== null) drafts[editingTurn] = value;
	}

	let doneButton = $state<HTMLElement>();
	// Opening the list moves focus to its top bar, so keyboard and screen
	// reader users land where the new content starts.
	onMount(() => doneButton?.focus());

	function open(turn: number, current: string) {
		editingTurn = turn;
		errorCode = '';
		if (drafts[turn] !== undefined) return;
		// Start from your pending proposal if there is one, so a second
		// edit builds on it instead of on the old text.
		const pending = requests.get(turn);
		drafts[turn] =
			pending?.status === 'pending' && pending.proposedText !== null
				? pending.proposedText
				: current;
	}

	function close(turn: number) {
		delete drafts[turn];
		if (editingTurn === turn) editingTurn = null;
	}

	// After Save, Cancel or Withdraw the focused button is gone: focus
	// goes back to that part's Edit button.
	async function focusEditButton(turn: number) {
		await tick();
		const active = document.activeElement;
		if (active === null || active === document.body) {
			document.getElementById(`edit-button-${turn}`)?.focus();
		}
	}

	async function submit(event?: SubmitEvent) {
		event?.preventDefault();
		if (busy || !editing) return;
		const turn = editing.turn;
		errorCode = checkTurn(story, text);
		if (errorCode) return;

		busy = true;
		const result = await api(`/api/stories/${story.id}/contributions/${turn}/edit`, {
			method: 'POST',
			body: { text }
		});
		busy = false;

		if (result.ok) {
			close(turn);
			await onchange();
			await focusEditButton(turn);
			return;
		}
		errorCode = result.code;
		// The page is out of date (the part got hidden, the story ended, or
		// you were removed): show the current version.
		if (['contribution_not_found', 'story_finished', 'story_not_found'].includes(result.code)) {
			await onchange();
		}
	}

	let withdrawErrorCode = $state('');
	async function withdraw(request: EditRequest) {
		if (busy) return;
		busy = true;
		withdrawErrorCode = '';
		const result = await api(`/api/stories/${story.id}/edit-requests/${request.id}/withdraw`, {
			method: 'POST'
		});
		busy = false;
		if (!result.ok) withdrawErrorCode = result.code;
		await onchange();
		await focusEditButton(request.turn);
	}
</script>

<div>
	<div
		class="sticky top-0 z-10 -mx-5 flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-line bg-canvas px-5 py-3 lg:mx-0 lg:px-0"
	>
		<p class="min-w-0 flex-1 basis-56 text-sm text-muted">
			{isHost ? m.story_edit_hint_host() : m.story_edit_hint_member()}
			{#if story.visibility === 'blind'}
				{m.story_edit_hint_blind()}
			{/if}
		</p>
		<Button bind:element={doneButton} onclick={ondone}>{m.story_edit_done()}</Button>
	</div>

	{#if withdrawErrorCode}
		<p role="alert" class="mt-3 text-sm text-danger">{errorMessage(withdrawErrorCode)}</p>
	{/if}

	<ol class="divide-y divide-line">
		{#each story.contributions as part (part.turn)}
			{@const mine = part.author.id === session.user?.id}
			{@const request = requests.get(part.turn)}
			{@const n = numbers.get(part.author.username)}
			<li class="py-4">
				<p class="text-meta {showAuthors && n ? authorColour(n, 'dark').text : 'text-muted'}">
					{m.story_requests_from({ username: part.author.username, number: part.turn })}
					{#if part.editedAt}
						· {m.story_edited()}
					{/if}
				</p>
				<!-- No whitespace around the text: pre-wrap would show it. -->
				<p class="mt-1 whitespace-pre-wrap break-words font-serif text-story text-ink">
					{part.text}
				</p>

				{#if mine && request}
					<div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1">
						<p
							class="min-w-0 flex-1 text-sm {request.status === 'pending'
								? 'text-warning'
								: 'text-muted'}"
						>
							{editStatusText(request.status)}
							{#if request.proposedText !== null && request.status !== 'approved'}
								<span class="mt-1 block whitespace-pre-wrap font-serif text-base text-ink"
									>{m.story_edit_proposed()} {request.proposedText}</span
								>
							{/if}
						</p>
						{#if request.status === 'pending'}
							<Button
								variant="ghost"
								disabled={busy}
								aria-label={m.story_requests_withdraw_label({ number: part.turn })}
								onclick={() => withdraw(request)}
							>
								{m.story_requests_withdraw()}
							</Button>
						{/if}
					</div>
				{/if}

				{#if mine && editing?.turn === part.turn}
					<form onsubmit={submit} class="mt-3 space-y-3">
						<TurnTextField
							{story}
							id="edit-turn-{part.turn}"
							label={m.story_edit_label({ number: part.turn })}
							bind:value={() => text, setText}
							bind:errorCode
							onsend={() => void submit()}
						/>
						<div class="flex flex-wrap gap-2">
							<Button
								onclick={() => {
									close(part.turn);
									void focusEditButton(part.turn);
								}}>{m.story_edit_cancel()}</Button
							>
							<Button
								type="submit"
								variant="primary"
								{busy}
								disabled={trimLikeServer(text) === '' || liveTurnError(story, text) !== ''}
							>
								{isHost ? m.story_edit_save_host() : m.story_edit_save_member()}
							</Button>
						</div>
					</form>
				{:else if mine}
					<div class="mt-1">
						<Button
							id="edit-button-{part.turn}"
							variant="ghost"
							onclick={() => open(part.turn, part.text)}
						>
							<!-- A part you started editing and left keeps its text. The
							     turn is for screen readers, which hear the buttons out of
							     context. -->
							{drafts[part.turn] !== undefined ? m.story_edit_continue() : m.story_edit_button()}
							<span class="sr-only">({m.story_requests_turn({ number: part.turn })})</span>
						</Button>
					</div>
				{/if}
			</li>
		{/each}
	</ol>
</div>
