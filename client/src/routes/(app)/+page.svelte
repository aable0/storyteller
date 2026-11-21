<script lang="ts">
	import { autoRefresh } from '$lib/autoRefresh.svelte';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { session } from '$lib/session.svelte';
	import { waitingFor } from '$lib/stories';
	import { pageTitle } from '$lib/title';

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
</script>

<svelte:head>
	<title
		>{pageTitle(
			waiting > 0 ? m.title_waiting({ count: waiting, page: m.nav_dashboard() }) : m.nav_dashboard()
		)}</title
	>
</svelte:head>

<div class="flex flex-wrap items-center justify-between gap-4">
	<div>
		<h1 class="text-3xl font-bold">{m.nav_dashboard()}</h1>
		<p class="mt-2 text-gray-300">
			{m.dashboard_welcome({ username: session.user?.username ?? '' })}
		</p>
	</div>
	<a href="/stories/new" class="btn btn-blue">{m.dashboard_new_story()}</a>
</div>

{#if data.storiesErrorCode}
	<p role="alert" class="mt-8 text-red-400">{errorMessage(data.storiesErrorCode)}</p>
{:else if active.length > 0}
	<section class="mt-8">
		<h2 class="text-xl font-semibold">{m.dashboard_my_stories()}</h2>
		<ul class="mt-3 divide-y divide-gray-800 rounded-lg border border-gray-800">
			{#each active as story (story.id)}
				{@const mine = story.turnHolder?.id === me}
				<li>
					<a
						href="/stories/{story.id}"
						class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 px-4 py-3 hover:bg-gray-900"
					>
						<!-- flex-wrap: on a phone, the status moves under a long
						     title instead of cutting it off. -->
						<span class="min-w-0 break-words font-medium">{story.title}</span>
						{#if mine}
							<span class="shrink-0 rounded bg-blue-600 px-2 py-0.5 text-xs font-bold text-white">
								{m.dashboard_your_turn()}
							</span>
						{:else if story.turnHolder}
							<span class="min-w-0 break-words text-sm text-gray-400">
								{m.dashboard_waiting_for({ username: story.turnHolder.username })}
							</span>
						{/if}
					</a>
				</li>
			{/each}
		</ul>
	</section>
{:else if finishedCount > 0}
	<section class="mt-8 rounded-lg border border-dashed border-gray-700 p-8 text-center">
		<p class="text-lg">{m.dashboard_no_active_title()}</p>
		<p class="mt-2 text-gray-400">{m.dashboard_no_active_hint()}</p>
	</section>
{:else}
	<section class="mt-8 rounded-lg border border-dashed border-gray-700 p-8 text-center">
		<p class="text-lg">{m.dashboard_empty_title()}</p>
		<p class="mt-2 text-gray-400">{m.dashboard_empty_hint()}</p>
	</section>
{/if}

{#if finishedCount > 0}
	<p class="mt-6">
		<a href="/library" class="text-gray-300 underline hover:text-white">
			{m.dashboard_library_link({ count: finishedCount })}
		</a>
	</p>
{/if}
