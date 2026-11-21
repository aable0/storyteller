<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { autoRefresh } from '$lib/autoRefresh.svelte';
	import { api } from '$lib/api';
	import { page } from '$app/state';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { limitLabel } from '$lib/stories';
	import { pageTitle } from '$lib/title';
	import CopyLink from '../../../../components/CopyLink.svelte';
	import StoryText from '../../../../components/StoryText.svelte';
	import SkipTurn from './SkipTurn.svelte';
	import WriteTurn from './WriteTurn.svelte';

	let { data } = $props();

	const story = $derived(data.story);
	const turn = $derived(story?.currentTurn ?? null);
	const turnHolder = $derived(
		turn ? story?.members.find((member) => member.id === turn.userId) : undefined
	);
	const myTurn = $derived(turn !== null && turn.userId === session.user?.id);

	// Only the host gets the token, and joining is only possible while
	// the story is active.
	const inviteUrl = $derived(
		story?.inviteToken && story.status === 'active'
			? `${page.url.origin}/join/${story.inviteToken}`
			: ''
	);

	const canEnd = $derived(story?.status === 'active' && story.host.id === session.user?.id);
	// Ending is permanent, so it takes two clicks: "End story", then
	// "Yes, end it". An inline step instead of confirm(), which looks out
	// of place and blocks the whole page.
	let confirmingEnd = $state(false);
	let ending = $state(false);
	let endErrorCode = $state('');

	async function endStory() {
		if (!story) return;
		ending = true;
		endErrorCode = '';
		const result = await api(`/api/stories/${story.id}/end`, { method: 'POST' });
		ending = false;
		if (!result.ok) {
			endErrorCode = result.code;
			// The story changed since the page loaded (e.g. it was ended in
			// another tab): show its current state.
			if (['story_finished', 'not_host', 'story_not_found'].includes(result.code)) {
				confirmingEnd = false;
				await refresh();
			}
			return;
		}
		confirmingEnd = false;
		await refresh();
	}

	let showAuthors = $state(false);
	let refreshing = $state(false);
	let sending = $state(false);
	let skipping = $state(false);

	// There are no live updates: this reruns the page's load function to
	// fetch the latest version of the story.
	async function refresh() {
		refreshing = true;
		await invalidateAll();
		refreshing = false;
	}

	// Refetch every 20 s while the tab is visible and when coming back to
	// it, but never while a turn, a skip or the end of the story is being
	// sent.
	autoRefresh(() => sending || skipping || ending || refreshing);
</script>

<svelte:head>
	<title
		>{pageTitle(
			story
				? myTurn
					? m.title_your_turn({ title: story.title })
					: story.title
				: errorMessage(data.errorCode)
		)}</title
	>
</svelte:head>

{#if !story}
	<p role="alert" class="text-red-400">{errorMessage(data.errorCode)}</p>
	<a href="/" class="mt-4 inline-block text-gray-300 underline">{m.story_back()}</a>
{:else}
	<div class="flex flex-col gap-8 lg:flex-row lg:items-start">
		<div class="min-w-0 flex-1 space-y-6">
			<header>
				<h1 class="break-words text-3xl font-bold">{story.title}</h1>
				<p class="mt-1 text-sm text-gray-400">
					{m.story_hosted_by({ username: story.host.username })} · {m.story_limit({
						limit: limitLabel(story)
					})}
				</p>
			</header>

			{#if story.status === 'finished'}
				<p class="rounded-md border border-gray-700 bg-gray-900 px-4 py-3">
					{m.story_finished_banner()}
					<a href="/library/{story.id}" class="ml-1 whitespace-nowrap underline">
						{m.story_read_in_library()}
					</a>
				</p>
			{:else if myTurn}
				<!-- A link down to the writing box, which a long story pushes far
				     below the fold on a phone. -->
				<p class="text-lg font-semibold text-blue-300">
					<a href="#turn-text" class="hover:underline">{m.story_your_turn()} ↓</a>
				</p>
			{:else if turn && turnHolder}
				<p class="text-gray-300">
					{m.story_waiting_for({ username: turnHolder.username, number: turn.number })}
				</p>
			{/if}

			<section class="rounded-lg bg-gray-950 p-5 ring-1 ring-gray-800">
				{#if story.contributions.length === 0}
					<p class="italic text-gray-400">{m.story_empty()}</p>
				{:else}
					<StoryText
						contributions={story.contributions}
						{showAuthors}
						highlightLast
						proseClass="text-lg leading-relaxed"
					/>
				{/if}
			</section>

			{#if myTurn && turn}
				<WriteTurn {story} turn={turn.number} onchange={refresh} bind:busy={sending} />
			{/if}

			{#if story.contributions.length > 0}
				<label class="flex items-center gap-2 text-sm text-gray-300">
					<input type="checkbox" bind:checked={showAuthors} />
					{m.story_show_authors()}
				</label>
			{/if}
		</div>

		<aside class="space-y-6 lg:w-72">
			<section>
				<h2 class="text-lg font-semibold">{m.story_members_title()}</h2>
				<ol class="mt-2 space-y-1">
					{#each story.members as member (member.id)}
						{@const writing = turn?.userId === member.id}
						<li
							class="flex flex-wrap items-center gap-x-2 gap-y-1 rounded-md px-3 py-2 {writing
								? 'bg-blue-950 ring-1 ring-blue-700'
								: 'bg-gray-900'}"
						>
							<span class="w-5 shrink-0 text-right text-sm text-gray-500">{member.position}.</span>
							<span class="break-all">{member.username}</span>
							{#if member.id === story.host.id}
								<span class="badge">{m.story_member_host()}</span>
							{/if}
							{#if member.id === session.user?.id}
								<span class="badge">{m.story_member_you()}</span>
							{/if}
							{#if writing}
								<span class="ml-auto shrink-0 text-xs text-blue-300">
									{m.story_member_writing()}
								</span>
							{/if}
						</li>
					{/each}
				</ol>
			</section>

			{#if inviteUrl}
				<section>
					<h2 class="text-lg font-semibold">{m.story_invite_title()}</h2>
					<p class="mt-1 text-sm text-gray-400">{m.story_invite_hint()}</p>
					<CopyLink url={inviteUrl} id="invite-link" label={m.story_invite_link_label()} />
				</section>
			{/if}

			{#if canEnd && turn && turnHolder}
				<SkipTurn
					storyId={story.id}
					turn={turn.number}
					username={turnHolder.username}
					own={myTurn}
					onchange={refresh}
					bind:busy={skipping}
				/>
			{/if}

			{#if canEnd}
				<section>
					{#if confirmingEnd}
						<p class="text-sm text-gray-300">{m.story_end_confirm()}</p>
						<div class="mt-2 flex flex-wrap gap-2">
							<button
								class="btn bg-red-700 text-sm text-white hover:bg-red-800"
								onclick={endStory}
								disabled={ending}
							>
								{m.story_end_yes()}
							</button>
							<button class="btn btn-secondary text-sm" onclick={() => (confirmingEnd = false)}>
								{m.story_end_cancel()}
							</button>
						</div>
					{:else}
						<button class="btn btn-secondary text-sm" onclick={() => (confirmingEnd = true)}>
							{m.story_end_button()}
						</button>
					{/if}
					{#if endErrorCode}
						<p role="alert" class="mt-2 text-sm text-red-400">{errorMessage(endErrorCode)}</p>
					{/if}
				</section>
			{/if}

			<button class="btn btn-secondary text-sm" onclick={refresh} disabled={refreshing}>
				{m.story_refresh()}
			</button>
		</aside>
	</div>
{/if}
