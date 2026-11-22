<script lang="ts">
	// Edit requests, in Story info. The host sees the pending ones, with
	// what each would change marked word by word, and answers them.
	// Anyone else sees how theirs were answered, and can withdraw one
	// that's still waiting. The server only sends each user the requests
	// they may see.
	import { tick } from 'svelte';
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { editStatusText, type EditRequest, type Story } from '$lib/stories';
	import { wordDiff } from '$lib/wordDiff';
	import Button from '../../../../components/ui/Button.svelte';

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

	async function send(request: EditRequest, verb: 'approve' | 'reject' | 'withdraw') {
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
		// The answered request's row (with the focused button) is gone:
		// focus goes to what's left of the list, or else the turn order.
		await tick();
		if (document.activeElement === document.body || document.activeElement === null) {
			(
				document.getElementById('edit-requests-title') ?? document.getElementById('members-title')
			)?.focus();
		}
	}
</script>

{#if story.editRequests.length > 0}
	<!-- tabindex: the "N edit requests are waiting" notice moves focus here
	     on a wide screen, where this is always in view. -->
	<section id="edit-requests" tabindex="-1" aria-labelledby="edit-requests-title">
		{#if isHost}
			<h3
				id="edit-requests-title"
				tabindex="-1"
				class="text-control font-semibold text-ink focus:outline-none"
			>
				{m.story_requests_title({ count: story.editRequests.length })}
			</h3>
			<ul class="mt-1 divide-y divide-line">
				{#each story.editRequests as request (request.id)}
					<li class="space-y-2 py-3">
						<p class="text-sm text-muted">
							{m.story_requests_from({
								username: request.requester.username,
								number: request.turn
							})}
						</p>
						<!-- One text with the changes marked: removed words struck
						     through, added ones underlined in sage. Screen readers
						     hear "removed:" and "added:" before them. Written without
						     gaps between the tags: the parts carry their own spaces. -->
						<p class="break-words font-serif text-story text-ink">
							{#each wordDiff(currentText(request.turn), request.proposedText ?? '') as part, i (i)}{#if part.kind === 'removed'}<del
										class="whitespace-pre-wrap text-muted"
										><span class="sr-only">{m.story_requests_removed() + ' '}</span>{part.text}</del
									>{:else if part.kind === 'added'}<ins
										class="whitespace-pre-wrap text-accent underline decoration-accent decoration-2 underline-offset-4"
										><span class="sr-only">{m.story_requests_added() + ' '}</span>{part.text}</ins
									>{:else}<span class="whitespace-pre-wrap">{part.text}</span>{/if}{/each}
						</p>
						<div class="flex flex-wrap gap-2">
							<Button variant="primary" {busy} onclick={() => send(request, 'approve')}>
								{m.story_requests_approve()}
							</Button>
							<Button disabled={busy} onclick={() => send(request, 'reject')}>
								{m.story_requests_reject()}
							</Button>
						</div>
					</li>
				{/each}
			</ul>
		{:else}
			<h3
				id="edit-requests-title"
				tabindex="-1"
				class="text-control font-semibold text-ink focus:outline-none"
			>
				{m.story_requests_mine_title()}
			</h3>
			<ul class="mt-1 divide-y divide-line">
				{#each story.editRequests as request (request.id)}
					<li class="flex min-h-11 flex-wrap items-center gap-x-3 gap-y-1 py-1.5 text-sm">
						<span class="min-w-0 flex-1">
							<span class="text-muted">{m.story_requests_turn({ number: request.turn })}:</span>
							<span class={request.status === 'pending' ? 'text-warning' : 'text-ink'}>
								{editStatusText(request.status)}
							</span>
						</span>
						{#if request.status === 'pending'}
							<Button
								variant="ghost"
								disabled={busy}
								aria-label={m.story_requests_withdraw_label({ number: request.turn })}
								onclick={() => send(request, 'withdraw')}
							>
								{m.story_requests_withdraw()}
							</Button>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}
<!-- Outside the section: after a failed answer the request may be gone,
     and the list with it (no "Edit requests (0)" heading). -->
{#if errorCode}
	<p role="alert" class="text-sm text-danger">{errorMessage(errorCode)}</p>
{/if}
