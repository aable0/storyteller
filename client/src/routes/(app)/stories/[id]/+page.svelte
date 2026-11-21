<script lang="ts">
	import { untrack } from 'svelte';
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
	import EditParts from './EditParts.svelte';
	import EditRequests from './EditRequests.svelte';
	import Members from './Members.svelte';
	import SkipTurn from './SkipTurn.svelte';
	import WriteTurn, { type TurnDraft } from './WriteTurn.svelte';

	let { data } = $props();

	const story = $derived(data.story);
	const turn = $derived(story?.currentTurn ?? null);
	const turnHolder = $derived(
		turn ? story?.members.find((member) => member.id === turn.userId) : undefined
	);
	const myTurn = $derived(turn !== null && turn.userId === session.user?.id);
	// Blind mode only hides anything while the story is being written.
	const blindActive = $derived(story?.visibility === 'blind' && story.status === 'active');

	// Only the host gets the token, and joining is only possible while
	// the story is active.
	const inviteUrl = $derived(
		story?.inviteToken && story.status === 'active'
			? `${page.url.origin}/join/${story.inviteToken}`
			: ''
	);

	// The host's controls (skip, remove, end) only exist while the story
	// is active.
	const isActiveHost = $derived(story?.status === 'active' && story.host.id === session.user?.id);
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

	// "Edit my parts" mode: only while the story is active and you have a
	// part you can see. It turns itself off (without losing the choice)
	// when that stops being true, e.g. blind mode hides your last part.
	let editMode = $state(false);
	const canEdit = $derived(
		story?.status === 'active' &&
			story.contributions.some((part) => part.author.id === session.user?.id)
	);
	// Requests waiting for the host's answer (the server only sends the
	// host the pending ones).
	const pendingForHost = $derived(isActiveHost ? (story?.editRequests.length ?? 0) : 0);

	let showAuthors = $state(false);
	// Your half-written turn lives here, not in WriteTurn, so it isn't
	// lost if the box closes (the host skipped your turn) before you send.
	let draft = $state<TurnDraft>({ storyId: 0, turn: 0, text: '' });
	let refreshing = $state(false);
	let sending = $state(false);
	let skipping = $state(false);
	let removing = $state(false);
	let editSending = $state(false);
	let deciding = $state(false);

	// Reruns the page's load function to fetch the latest version of the
	// story (after this page's own actions, and the Refresh button).
	async function refresh() {
		refreshing = true;
		try {
			await invalidateAll();
		} finally {
			// Always: `refreshing` holds back auto-refresh, so a failed
			// refresh must not stop it for good.
			refreshing = false;
		}
	}

	// SvelteKit reuses this page when you go from one story to another
	// (e.g. with Back), so what belongs to one story must not carry over:
	// an open "End story" confirmation or "Edit my parts" mode here, and
	// the components' open panels (remove, skip, edit box), which the
	// {#key} below recreates. The busy flags are reset too, in case a
	// send was still running in the story you left.
	let shownStoryId: number | undefined;
	$effect.pre(() => {
		const id = story?.id;
		untrack(() => {
			if (id === undefined || id === shownStoryId) return;
			shownStoryId = id;
			editMode = false;
			confirmingEnd = false;
			endErrorCode = '';
			sending = skipping = removing = editSending = deciding = ending = false;
		});
	});

	// Refetch when a live update arrives, every 20 s while the tab is
	// visible and when coming back to it, but never while a turn, a skip,
	// a removal, an edit, an answer to an edit request or the end of the
	// story is being sent (a live update then waits until it's done). A
	// half-typed turn or edit survives a refresh (see `draft` and
	// EditParts).
	autoRefresh(
		() => sending || skipping || removing || editSending || deciding || ending || refreshing
	);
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
	<!-- Recreated for another story (see shownStoryId above), not on a refresh. -->
	{#key story.id}
		<div class="flex flex-col gap-8 lg:flex-row lg:items-start">
			<div class="min-w-0 flex-1 space-y-6">
				<header>
					<h1 class="break-words text-3xl font-bold">{story.title}</h1>
					<p class="mt-1 text-sm text-gray-400">
						{m.story_hosted_by({ username: story.host.username })} · {m.story_limit({
							limit: limitLabel(story)
						})}
						<!-- Only while active: a finished blind story shows all its text. -->
						{#if blindActive && story.blindWindow}
							· {m.story_visibility_blind({ count: story.blindWindow })}
						{/if}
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

				{#if pendingForHost > 0}
					<!-- The requests are in the sidebar, which a phone shows below
				     the story. -->
					<p class="text-amber-300">
						<a href="#edit-requests" class="hover:underline"
							>{m.story_requests_waiting({ count: pendingForHost })} ↓</a
						>
					</p>
				{/if}

				{#if blindActive}
					<p class="text-sm text-gray-400">
						<span aria-hidden="true">🙈</span>
						{m.story_blind_note()}
					</p>
				{/if}

				<section class="rounded-lg bg-gray-950 p-5 ring-1 ring-gray-800">
					{#if story.hiddenCount > 0}
						<p class="mb-3 text-sm italic text-gray-500">
							<span aria-hidden="true">…</span>
							{m.story_blind_hidden_count({ count: story.hiddenCount })}
						</p>
					{/if}
					{#if story.contributions.length === 0}
						<p class="italic text-gray-400">{m.story_empty()}</p>
					{:else if editMode && canEdit}
						<EditParts {story} onchange={refresh} bind:busy={editSending} />
					{:else}
						<StoryText
							contributions={story.contributions}
							authors={story.authors}
							{showAuthors}
							highlightLast
							showEdited
							proseClass="text-lg leading-relaxed"
						/>
					{/if}
				</section>

				{#if myTurn && turn}
					<WriteTurn {story} turn={turn.number} bind:draft onchange={refresh} bind:busy={sending} />
				{/if}

				{#if story.contributions.length > 0}
					<div class="flex flex-wrap items-center gap-x-6 gap-y-2">
						<!-- The edit list already names every part's author. -->
						{#if !(editMode && canEdit)}
							<label class="flex items-center gap-2 text-sm text-gray-300">
								<input type="checkbox" bind:checked={showAuthors} />
								{m.story_show_authors()}
							</label>
						{/if}
						{#if canEdit}
							<button class="btn btn-secondary text-sm" onclick={() => (editMode = !editMode)}>
								{editMode ? m.story_edit_done() : m.story_edit_toggle()}
							</button>
						{/if}
					</div>
				{/if}
			</div>

			<aside class="space-y-6 lg:w-72">
				<Members {story} canRemove={isActiveHost} onchange={refresh} bind:busy={removing} />

				<EditRequests {story} onchange={refresh} bind:busy={deciding} />

				{#if inviteUrl}
					<section>
						<h2 class="text-lg font-semibold">{m.story_invite_title()}</h2>
						<p class="mt-1 text-sm text-gray-400">{m.story_invite_hint()}</p>
						<CopyLink url={inviteUrl} id="invite-link" label={m.story_invite_link_label()} />
					</section>
				{/if}

				{#if isActiveHost && turn && turnHolder}
					<SkipTurn
						storyId={story.id}
						turn={turn.number}
						username={turnHolder.username}
						own={myTurn}
						onchange={refresh}
						bind:busy={skipping}
					/>
				{/if}

				{#if isActiveHost}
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
	{/key}
{/if}
