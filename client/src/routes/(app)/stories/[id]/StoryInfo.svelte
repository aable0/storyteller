<script lang="ts">
	// What's in "Story info" (a sheet on phones, a side panel on wide
	// screens; see ui/Sheet): the story's rules, the edit requests, the
	// turn order, "Edit my parts", the invite link and the host's tools.
	// The busy flags are passed up, so the page can hold its auto-refresh
	// while any of these is being sent.
	import { page } from '$app/state';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { limitLabel, type Story } from '$lib/stories';
	import CopyLink from '../../../../components/CopyLink.svelte';
	import Button from '../../../../components/ui/Button.svelte';
	import EditRequests from './EditRequests.svelte';
	import EndStory from './EndStory.svelte';
	import Members from './Members.svelte';
	import SkipTurn from './SkipTurn.svelte';

	interface Props {
		story: Story;
		/** Whether "Edit my parts" is on. */
		editMode: boolean;
		/** Whether you have a part you can edit. */
		canEdit: boolean;
		ontoggleedit: () => void;
		onchange: () => Promise<void>;
		removing?: boolean;
		deciding?: boolean;
		skipping?: boolean;
		ending?: boolean;
	}

	let {
		story,
		editMode,
		canEdit,
		ontoggleedit,
		onchange,
		removing = $bindable(false),
		deciding = $bindable(false),
		skipping = $bindable(false),
		ending = $bindable(false)
	}: Props = $props();

	const isHost = $derived(story.host.id === session.user?.id);
	const isActiveHost = $derived(story.status === 'active' && isHost);
	const turn = $derived(story.currentTurn);
	const turnHolder = $derived(
		turn ? story.members.find((member) => member.id === turn.userId) : undefined
	);
	// Only the host gets the token, and joining is only possible while
	// the story is active.
	const inviteUrl = $derived(
		story.inviteToken && story.status === 'active'
			? `${page.url.origin}/join/${story.inviteToken}`
			: ''
	);
	const blindActive = $derived(story.visibility === 'blind' && story.status === 'active');
</script>

<div class="space-y-8">
	<p class="text-meta text-muted">
		{m.story_hosted_by({ username: story.host.username })} · {m.story_limit({
			limit: limitLabel(story)
		})}
		<!-- Only while active: a finished blind story shows all its text. -->
		{#if blindActive && story.blindWindow}
			· {m.story_visibility_blind({ count: story.blindWindow })}
		{/if}
	</p>

	<EditRequests {story} {onchange} bind:busy={deciding} />

	<Members {story} canRemove={isActiveHost} {onchange} bind:busy={removing} />

	{#if canEdit}
		<section class="space-y-2">
			<Button wide onclick={ontoggleedit}>
				{editMode ? m.story_edit_done() : m.story_edit_toggle()}
			</Button>
			<p class="text-sm text-muted">
				{isHost ? m.story_edit_hint_host() : m.story_edit_hint_member()}
			</p>
		</section>
	{/if}

	{#if inviteUrl}
		<section class="space-y-2" aria-labelledby="invite-title">
			<h3 id="invite-title" class="text-control font-semibold text-ink">
				{m.story_invite_title()}
			</h3>
			<p class="text-sm text-muted">{m.story_invite_hint()}</p>
			<CopyLink url={inviteUrl} id="invite-link" label={m.story_invite_link_label()} />
		</section>
	{/if}

	{#if isActiveHost}
		<section class="space-y-3 border-t border-line pt-6" aria-labelledby="host-title">
			<h3 id="host-title" class="text-control font-semibold text-ink">{m.story_host_title()}</h3>
			{#if turn && turnHolder}
				<SkipTurn
					storyId={story.id}
					turn={turn.number}
					username={turnHolder.username}
					own={turn.userId === session.user?.id}
					{onchange}
					bind:busy={skipping}
				/>
			{/if}
			<EndStory storyId={story.id} {onchange} bind:busy={ending} />
		</section>
	{/if}
</div>
