<script lang="ts">
	// Edit requests, beside the story. The host sees the pending ones and
	// answers them; anyone else sees how theirs were answered. The server
	// only sends each user the requests they may see.
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { editStatusText, type EditRequest, type Story } from '$lib/stories';

	interface Props {
		story: Story;
		/** Called after an answer, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while an answer is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { story, onchange, busy = $bindable(false) }: Props = $props();

	const isHost = $derived(story.host.id === session.user?.id);
	let errorCode = $state('');

	function currentText(turn: number): string {
		return story.contributions.find((part) => part.turn === turn)?.text ?? '';
	}

	async function decide(request: EditRequest, verb: 'approve' | 'reject') {
		if (busy) return;
		busy = true;
		errorCode = '';
		const result = await api(`/api/stories/${story.id}/edit-requests/${request.id}/${verb}`, {
			method: 'POST'
		});
		busy = false;
		if (!result.ok) {
			errorCode = result.code;
			// Answered elsewhere, replaced by a newer request, dropped, or
			// the story ended: show its current state.
			if (
				['edit_request_not_found', 'story_finished', 'not_host', 'story_not_found'].includes(
					result.code
				)
			) {
				await onchange();
			}
			return;
		}
		await onchange();
	}
</script>

{#if story.editRequests.length > 0 || errorCode}
	<section id="edit-requests">
		{#if isHost}
			<h2 class="text-lg font-semibold">
				{m.story_requests_title({ count: story.editRequests.length })}
			</h2>
			<ul class="mt-2 space-y-3">
				{#each story.editRequests as request (request.id)}
					<li class="space-y-2 rounded-md bg-gray-900 px-3 py-2 text-sm">
						<p class="text-gray-400">
							{m.story_requests_from({
								username: request.requester.username,
								number: request.turn
							})}
						</p>
						<p class="break-words">
							<span class="text-gray-500">{m.story_requests_current()}</span>
							<span class="whitespace-pre-wrap font-serif text-gray-400 line-through"
								>{currentText(request.turn)}</span
							>
						</p>
						<p class="break-words">
							<span class="text-gray-500">{m.story_edit_proposed()}</span>
							<span class="whitespace-pre-wrap font-serif">{request.proposedText}</span>
						</p>
						<div class="flex flex-wrap gap-2">
							<button
								class="btn btn-blue text-sm"
								onclick={() => decide(request, 'approve')}
								disabled={busy}
							>
								{m.story_requests_approve()}
							</button>
							<button
								class="btn btn-secondary text-sm"
								onclick={() => decide(request, 'reject')}
								disabled={busy}
							>
								{m.story_requests_reject()}
							</button>
						</div>
					</li>
				{/each}
			</ul>
		{:else}
			<h2 class="text-lg font-semibold">{m.story_requests_mine_title()}</h2>
			<ul class="mt-2 space-y-1 text-sm">
				{#each story.editRequests as request (request.id)}
					<li class="rounded-md bg-gray-900 px-3 py-2">
						<span class="text-gray-400">{m.story_requests_turn({ number: request.turn })}:</span>
						<span class={request.status === 'pending' ? 'text-amber-300' : ''}>
							{editStatusText(request.status)}
						</span>
					</li>
				{/each}
			</ul>
		{/if}
		{#if errorCode}
			<p role="alert" class="mt-2 text-sm text-red-400">{errorMessage(errorCode)}</p>
		{/if}
	</section>
{/if}
