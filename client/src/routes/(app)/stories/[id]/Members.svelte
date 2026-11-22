<script lang="ts">
	import { tick } from 'svelte';
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import type { Story } from '$lib/stories';
	import Badge from '../../../../components/ui/Badge.svelte';
	import InlineConfirm from '../../../../components/ui/InlineConfirm.svelte';
	import RadioGroup from '../../../../components/ui/RadioGroup.svelte';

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
	let heading = $state<HTMLElement>();

	// The removed member's row (with the button that had focus) is gone,
	// so focus goes to the list's heading instead of the page's top.
	async function focusList() {
		await tick();
		if (document.activeElement === document.body || document.activeElement === null) {
			heading?.focus();
		}
	}

	// One member's question is open at a time: opening another closes it.
	function setRemoving(id: number, open: boolean) {
		if (open) removingId = id;
		else if (removingId === id) removingId = null;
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
		await focusList();
	}
</script>

<section aria-labelledby="members-title">
	<h3
		bind:this={heading}
		id="members-title"
		tabindex="-1"
		class="text-control font-semibold text-ink focus:outline-none"
	>
		{m.story_members_title()}
	</h3>
	<ol class="mt-1 divide-y divide-line">
		{#each story.members as member, index (member.id)}
			{@const writing = turnUserId === member.id}
			{@const removable = canRemove && member.id !== story.host.id}
			{@const open = removingId === member.id}
			<li class="flex min-h-11 flex-wrap items-center gap-x-2 gap-y-1 py-1.5">
				<!-- Numbered by place in the list, not by position: positions
				     keep gaps after someone is removed (1, 3, 4). -->
				<span class="w-5 shrink-0 text-right text-sm tabular-nums text-muted">{index + 1}</span>
				<span class="min-w-0 break-all text-ink">{member.username}</span>
				{#if member.id === story.host.id}
					<Badge>{m.story_member_host()}</Badge>
				{/if}
				{#if member.id === session.user?.id}
					<Badge>{m.story_member_you()}</Badge>
				{/if}
				{#if writing}
					<span class="text-sm font-semibold text-accent">{m.story_member_writing()}</span>
				{/if}
				{#if removable}
					<!-- The question takes the row's full width when it opens. -->
					<div class={open ? 'basis-full pt-1' : 'ml-auto'}>
						<InlineConfirm
							trigger={m.story_remove_button()}
							triggerLabel={m.story_remove_label({ username: member.username })}
							triggerVariant="ghost"
							question={m.story_remove_confirm({ username: member.username })}
							confirm={m.story_remove_yes()}
							cancel={m.story_remove_cancel()}
							bind:open={() => open, (value) => setRemoving(member.id, value)}
							{busy}
							onopen={() => {
								// The milder choice every time.
								block = false;
								errorCode = '';
							}}
							onconfirm={remove}
						>
							<RadioGroup
								name="remove-{member.id}"
								legend={m.story_remove_choice_legend()}
								options={[
									{ value: false, label: m.story_remove_allow_rejoin() },
									{ value: true, label: m.story_remove_block() }
								]}
								bind:value={block}
							/>
						</InlineConfirm>
					</div>
				{/if}
			</li>
		{/each}
	</ol>
	<!-- Here rather than in the question: after a failed removal the
	     member may be gone from the list. -->
	{#if errorCode}
		<p role="alert" class="mt-2 text-sm text-danger">{errorMessage(errorCode)}</p>
	{/if}
</section>
