<script lang="ts">
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import type { Story } from '$lib/stories';

	interface Props {
		story: Story;
		/** True if the viewer is the host of an active story, who may remove members. */
		canRemove: boolean;
		/** Called after a removal, or when the page is out of date. */
		onchange: () => Promise<void>;
		/** True while a removal is being sent (bindable), so the page can hold its auto-refresh. */
		busy?: boolean;
	}

	let { story, canRemove, onchange, busy = $bindable(false) }: Props = $props();

	const turnUserId = $derived(story.currentTurn?.userId);

	// The member whose "Remove" panel is open. It closes by itself if they
	// leave the list (e.g. removed from another tab), since no row
	// matches any more.
	let removingId = $state<number | null>(null);
	// The host's choice. It starts at the milder option every time.
	let block = $state(false);
	let errorCode = $state('');

	function openRemove(id: number) {
		removingId = id;
		block = false;
		errorCode = '';
	}

	async function remove() {
		if (busy || removingId === null) return;
		busy = true;
		errorCode = '';
		const result = await api(`/api/stories/${story.id}/members/${removingId}/remove`, {
			method: 'POST',
			body: { block }
		});
		busy = false;
		removingId = null;
		if (!result.ok) {
			errorCode = result.code;
			// The story changed since the page loaded (they were already
			// removed, or the story ended): show its current state.
			if (
				['member_not_found', 'story_finished', 'not_host', 'story_not_found'].includes(result.code)
			) {
				await onchange();
			}
			return;
		}
		await onchange();
	}
</script>

<section>
	<h2 class="text-lg font-semibold">{m.story_members_title()}</h2>
	<ol class="mt-2 space-y-1">
		{#each story.members as member, index (member.id)}
			{@const writing = turnUserId === member.id}
			{@const removable = canRemove && member.id !== story.host.id && removingId !== member.id}
			<li
				class="flex flex-wrap items-center gap-x-2 gap-y-1 rounded-md px-3 py-2 {writing
					? 'bg-blue-950 ring-1 ring-blue-700'
					: 'bg-gray-900'}"
			>
				<!-- Numbered by place in the list, not by position: positions
				     keep gaps after someone is removed (1, 3, 4). -->
				<span class="w-5 shrink-0 text-right text-sm text-gray-500">{index + 1}.</span>
				<span class="break-all">{member.username}</span>
				{#if member.id === story.host.id}
					<span class="badge">{m.story_member_host()}</span>
				{/if}
				{#if member.id === session.user?.id}
					<span class="badge">{m.story_member_you()}</span>
				{/if}
				{#if writing || removable}
					<span class="ml-auto flex shrink-0 items-center gap-2">
						{#if writing}
							<span class="text-xs text-blue-300">{m.story_member_writing()}</span>
						{/if}
						{#if removable}
							<button
								class="rounded px-2 py-0.5 text-xs text-gray-400 hover:bg-gray-800 hover:text-red-300"
								aria-label={m.story_remove_label({ username: member.username })}
								onclick={() => openRemove(member.id)}
							>
								{m.story_remove_button()}
							</button>
						{/if}
					</span>
				{/if}

				{#if removingId === member.id}
					<div class="basis-full space-y-2 pt-2">
						<p class="text-sm text-gray-300">
							{m.story_remove_confirm({ username: member.username })}
						</p>
						<fieldset class="space-y-1 text-sm">
							<label class="flex items-start gap-2">
								<input type="radio" class="mt-1" bind:group={block} value={false} />
								{m.story_remove_allow_rejoin()}
							</label>
							<label class="flex items-start gap-2">
								<input type="radio" class="mt-1" bind:group={block} value={true} />
								{m.story_remove_block()}
							</label>
						</fieldset>
						<div class="flex flex-wrap gap-2">
							<button
								class="btn bg-red-700 text-sm text-white hover:bg-red-800"
								onclick={remove}
								disabled={busy}
							>
								{m.story_remove_yes()}
							</button>
							<button class="btn btn-secondary text-sm" onclick={() => (removingId = null)}>
								{m.story_remove_cancel()}
							</button>
						</div>
					</div>
				{/if}
			</li>
		{/each}
	</ol>
	{#if errorCode}
		<p role="alert" class="mt-2 text-sm text-red-400">{errorMessage(errorCode)}</p>
	{/if}
</section>
