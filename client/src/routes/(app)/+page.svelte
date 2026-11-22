<script lang="ts">
	import { autoRefresh } from '$lib/autoRefresh.svelte';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { getLocale } from '$lib/paraglide/runtime';
	import { timeAgo } from '$lib/relativeTime';
	import { session } from '$lib/session.svelte';
	import { waitingFor, type StorySummary } from '$lib/stories';
	import { pageTitle } from '$lib/title';
	import Button from '../../components/ui/Button.svelte';
	import EmptyState from '../../components/ui/EmptyState.svelte';
	import Notice from '../../components/ui/Notice.svelte';

	let { data } = $props();

	// Refetch the list when a live update arrives (from any of your
	// stories), every 20 s while the tab is visible, and when coming back
	// to it. Nothing here needs to hold it back.
	autoRefresh(() => false);
	const waiting = $derived(waitingFor(data.stories, session.user?.id).length);

	const me = $derived(session.user?.id);
	// Active stories, the ones waiting for you first. The server sends
	// newest first, and sort() keeps that order within each group.
	const active = $derived(
		(data.stories ?? [])
			.filter((story) => story.status === 'active')
			.sort((a, b) => Number(b.turnHolder?.id === me) - Number(a.turnHolder?.id === me))
	);
	const finishedCount = $derived(
		(data.stories ?? []).filter((story) => story.status === 'finished').length
	);

	// "Alice, Bob and Cem", in the interface language.
	function memberNames(story: StorySummary): string {
		return new Intl.ListFormat(getLocale(), { style: 'long', type: 'conjunction' }).format(
			story.members.map((member) => member.username)
		);
	}
</script>

<svelte:head>
	<title
		>{pageTitle(
			waiting > 0 ? m.title_waiting({ count: waiting, page: m.nav_dashboard() }) : m.nav_dashboard()
		)}</title
	>
</svelte:head>

<div class="mx-auto max-w-3xl">
	<div class="flex flex-wrap items-end justify-between gap-4">
		<div class="min-w-0">
			<h1 class="font-serif text-title font-semibold text-ink">{m.nav_dashboard()}</h1>
			<p class="mt-1 break-words text-muted">
				{m.dashboard_welcome({ username: session.user?.username ?? '' })}
			</p>
		</div>
		<Button variant="primary" href="/stories/new">{m.dashboard_new_story()}</Button>
	</div>

	{#if data.storiesErrorCode}
		<div class="mt-8">
			<Notice tone="error">{errorMessage(data.storiesErrorCode)}</Notice>
		</div>
	{:else if active.length > 0}
		<section class="mt-10" aria-labelledby="in-progress">
			<h2 id="in-progress" class="text-control font-semibold text-muted">
				{m.dashboard_my_stories()}
			</h2>
			<ul class="mt-3 divide-y divide-line border-y border-line">
				{#each active as story (story.id)}
					{@const mine = story.turnHolder?.id === me}
					<li>
						<!-- A sage edge (a shape, not only a colour) and "Your turn"
						     mark the stories waiting for you. The status always has
						     its own line, so every row has the same shape. -->
						<a href="/stories/{story.id}" class="group flex gap-4 py-4 pr-2">
							<span
								aria-hidden="true"
								class="w-1 shrink-0 rounded-full {mine ? 'bg-accent' : 'bg-transparent'}"
							></span>
							<span class="min-w-0 flex-1">
								<span
									class="block break-words font-serif text-lg font-semibold text-ink decoration-accent decoration-2 underline-offset-4 group-hover:underline"
								>
									{story.title}
								</span>
								<span
									class="mt-0.5 block text-sm {mine ? 'font-semibold text-accent' : 'text-muted'}"
								>
									{#if mine}
										{m.dashboard_your_turn()}
									{:else if story.turnHolder}
										{m.dashboard_waiting_for({ username: story.turnHolder.username })}
									{/if}
								</span>
								<span class="mt-1 block break-words text-meta text-muted">
									{memberNames(story)} · {m.dashboard_parts({ count: story.partCount })} · {timeAgo(
										story.lastActivityAt,
										getLocale()
									)}
								</span>
							</span>
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{:else if finishedCount > 0}
		<EmptyState title={m.dashboard_no_active_title()} description={m.dashboard_no_active_hint()}>
			{#snippet action()}
				<Button variant="primary" href="/stories/new">{m.dashboard_new_story()}</Button>
			{/snippet}
		</EmptyState>
	{:else}
		<EmptyState title={m.dashboard_empty_title()} description={m.dashboard_empty_hint()}>
			{#snippet action()}
				<Button variant="primary" href="/stories/new">{m.dashboard_new_story()}</Button>
			{/snippet}
		</EmptyState>
	{/if}

	{#if finishedCount > 0}
		<p class="mt-6">
			<a
				href="/library"
				class="inline-flex min-h-11 items-center gap-1 text-ink underline decoration-accent decoration-2 underline-offset-4"
			>
				{m.dashboard_library_link({ count: finishedCount })}
				<span aria-hidden="true">→</span>
			</a>
		</p>
	{/if}
</div>
