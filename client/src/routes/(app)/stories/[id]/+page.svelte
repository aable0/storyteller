<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { invalidateAll } from '$app/navigation';
	import { autoRefresh } from '$lib/autoRefresh.svelte';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';
	import StoryText from '../../../../components/StoryText.svelte';
	import Button from '../../../../components/ui/Button.svelte';
	import Notice from '../../../../components/ui/Notice.svelte';
	import PageError from '../../../../components/ui/PageError.svelte';
	import Sheet from '../../../../components/ui/Sheet.svelte';
	import ToggleButton from '../../../../components/ui/ToggleButton.svelte';
	import EditParts from './EditParts.svelte';
	import StoryInfo from './StoryInfo.svelte';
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
	const isActiveHost = $derived(story?.status === 'active' && story.host.id === session.user?.id);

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

	// "Story info": a sheet on phones (open or not), a panel that's always
	// shown from `lg` (Tailwind's breakpoint, as in ui/Sheet).
	let infoOpen = $state(false);
	const wide = new MediaQuery('min-width: 1024px');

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
	let ending = $state(false);

	let textSection = $state<HTMLElement>();
	let title = $state<HTMLElement>();

	// The story ended while the page was open (the host's "End story",
	// or a live update): the tools in Story info are gone, so the sheet
	// closes, "Edit my parts" ends, and focus (if it was in what
	// disappeared) goes to the title.
	let lastStatus: string | undefined;
	$effect(() => {
		const status = story?.status;
		untrack(() => {
			const ended = lastStatus === 'active' && status === 'finished';
			lastStatus = status;
			if (!ended) return;
			infoOpen = false;
			editMode = false;
			void tick().then(() => {
				const active = document.activeElement;
				if (active === null || active === document.body || active.closest('#story-info')) {
					title?.focus();
				}
			});
		});
	});

	// Reruns the page's load function to fetch the latest version of the
	// story (after this page's own actions).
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

	function toggleEditMode() {
		editMode = !editMode;
		// The list replaces the story on the page: close the sheet so it
		// can be seen (EditParts moves focus to its "Done editing" bar).
		infoOpen = false;
		if (!editMode) void focusText();
	}

	async function focusText() {
		await tick();
		textSection?.focus();
	}

	// The "N edit requests are waiting" notice: the requests are in Story
	// info, which is a closed sheet on a phone and always shown on a wide
	// screen.
	async function showRequests() {
		if (!wide.current) {
			infoOpen = true;
			return;
		}
		await tick();
		const requests = document.getElementById('edit-requests');
		requests?.scrollIntoView({ block: 'nearest' });
		requests?.focus();
	}

	// SvelteKit reuses this page when you go from one story to another
	// (e.g. with Back), so what belongs to one story must not carry over:
	// "Edit my parts" mode and the Story info sheet here, and the
	// components' open panels (remove, skip, end, edit box), which the
	// {#key} below recreates. The busy flags are reset too, in case a
	// send was still running in the story you left.
	let shownStoryId: number | undefined;
	$effect.pre(() => {
		const id = story?.id;
		untrack(() => {
			if (id === undefined || id === shownStoryId) return;
			shownStoryId = id;
			lastStatus = undefined;
			editMode = false;
			infoOpen = false;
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
	<PageError code={data.errorCode} backHref="/" backLabel={m.story_back()} />
{:else}
	<!-- Recreated for another story (see shownStoryId above), not on a refresh. -->
	{#key story.id}
		<div class="lg:grid lg:grid-cols-[minmax(0,1fr)_20rem] lg:items-start lg:gap-12">
			<div class="mx-auto min-w-0 max-w-prose lg:mx-0">
				<header class="space-y-3">
					<!-- Where the story stands, and the two buttons that change
					     the view. "Story info" only on phones: from lg it's the
					     panel beside the story. -->
					<div class="flex items-center gap-2">
						<p
							class="min-w-0 flex-1 text-control {myTurn
								? 'font-semibold text-accent'
								: 'text-muted'}"
						>
							{#if story.status === 'finished'}
								{m.story_finished_banner()}
							{:else if myTurn && turn}
								{m.story_turn_yours({ number: turn.number })}
							{:else if turn && turnHolder}
								{m.story_waiting_for({ username: turnHolder.username, number: turn.number })}
							{/if}
						</p>
						{#if story.contributions.length > 0}
							<ToggleButton label={m.story_show_authors()} bind:pressed={showAuthors}>
								<span aria-hidden="true" class="font-serif text-lg leading-none"
									>A<sup class="font-sans text-[0.6em] font-semibold">12</sup></span
								>
							</ToggleButton>
						{/if}
						<div class="lg:hidden">
							<Button
								onclick={() => (infoOpen = true)}
								aria-expanded={infoOpen}
								aria-controls="story-info">{m.story_info()}</Button
							>
						</div>
					</div>

					{#if pendingForHost > 0}
						<button
							type="button"
							onclick={showRequests}
							class="flex min-h-11 w-full items-center gap-2 rounded-control text-left text-sm font-semibold text-warning hover:underline"
						>
							<span class="min-w-0 flex-1"
								>{m.story_requests_waiting({ count: pendingForHost })}</span
							>
							<span aria-hidden="true">→</span>
						</button>
					{/if}

					<h1
						bind:this={title}
						tabindex="-1"
						class="break-words font-serif text-title font-semibold text-ink focus:outline-none"
					>
						{story.title}
					</h1>
				</header>

				<div class="mt-4 space-y-3">
					{#if story.status === 'finished'}
						<Notice tone="info">
							<a
								href="/library/{story.id}"
								class="inline-flex min-h-11 items-center text-ink underline decoration-accent decoration-2 underline-offset-4"
								>{m.story_read_in_library()} <span aria-hidden="true">&nbsp;→</span></a
							>
						</Notice>
					{:else if !myTurn && turn}
						<p class="text-sm text-muted">{m.story_waiting_note()}</p>
					{/if}
					{#if blindActive}
						<Notice tone="info">
							<span aria-hidden="true">🙈</span>
							{m.story_blind_note()}
						</Notice>
					{/if}
				</div>

				<section
					bind:this={textSection}
					id="story-text"
					tabindex="-1"
					aria-label={m.story_text_label()}
					class="mt-6 focus:outline-none"
				>
					{#if story.hiddenCount > 0}
						<p class="mb-4 text-sm italic text-muted">
							<span aria-hidden="true">…</span>
							{m.story_blind_hidden_count({ count: story.hiddenCount })}
						</p>
					{/if}
					{#if story.contributions.length === 0}
						<p class="font-serif text-story italic text-muted">{m.story_empty()}</p>
					{:else if editMode && canEdit}
						<EditParts
							{story}
							{showAuthors}
							onchange={refresh}
							ondone={toggleEditMode}
							bind:busy={editSending}
						/>
					{:else}
						<StoryText
							contributions={story.contributions}
							authors={story.authors}
							{showAuthors}
							highlightLast
							showEdited
							proseClass="text-story text-ink"
						/>
					{/if}
				</section>

				<!-- Hidden while editing your parts, to leave the screen to the
				     list; the half-written turn stays in `draft`. -->
				{#if myTurn && turn && !(editMode && canEdit)}
					<WriteTurn {story} turn={turn.number} bind:draft onchange={refresh} bind:busy={sending} />
				{/if}
			</div>

			<Sheet id="story-info" title={m.story_info()} closeLabel={m.ui_close()} bind:open={infoOpen}>
				<StoryInfo
					{story}
					{editMode}
					{canEdit}
					ontoggleedit={toggleEditMode}
					onchange={refresh}
					bind:removing
					bind:deciding
					bind:skipping
					bind:ending
				/>
			</Sheet>
		</div>
	{/key}
{/if}
