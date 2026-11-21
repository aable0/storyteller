<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { liveUpdates } from '$lib/liveUpdates.svelte';
	import { m } from '$lib/paraglide/messages';
	import { logout, session } from '$lib/session.svelte';
	import { waitingFor } from '$lib/stories';
	import LanguageSwitcher from '../../components/LanguageSwitcher.svelte';

	let { children, data } = $props();
	let loggingOut = $state(false);

	// One live-update stream for every logged-in page of this tab. The
	// dashboard and the story page refresh when it says something changed
	// (see autoRefresh); it closes when you log out and leave this group.
	liveUpdates();

	// How many stories are waiting for this user's turn, shown on the
	// Dashboard link. The list comes from this group's +layout.ts.
	const waiting = $derived(waitingFor(data.stories, session.user?.id).length);

	// The main sections. `label` is a message function, so it's called
	// when rendering (in the current language).
	const links = [
		{ href: '/', label: m.nav_dashboard },
		{ href: '/library', label: m.nav_library }
	];

	// "/" is only active on the dashboard itself; other links also stay
	// active on their sub-pages (e.g. /library/42 later).
	function isActive(href: string): boolean {
		const path = page.url.pathname;
		return href === '/' ? path === '/' : path === href || path.startsWith(href + '/');
	}

	async function handleLogout() {
		loggingOut = true;
		await logout();
		loggingOut = false;
		await goto('/login');
	}
</script>

<header class="border-b border-gray-800 bg-gray-950 text-white">
	<!-- flex-wrap: on a phone the user area drops to its own row below
	     the navigation instead of squeezing into the corner. -->
	<div class="mx-auto flex max-w-5xl flex-wrap items-center gap-x-6 gap-y-3 px-4 py-3">
		<a href="/" class="text-lg font-bold">{m.app_name()}</a>

		<nav aria-label={m.nav_label()} class="flex gap-1">
			{#each links as link (link.href)}
				{@const active = isActive(link.href)}
				<a
					href={link.href}
					aria-current={active ? 'page' : undefined}
					class="rounded-md px-3 py-1.5 text-sm font-medium {active
						? 'bg-gray-800 text-white'
						: 'text-gray-300 hover:bg-gray-900 hover:text-white'}"
				>
					{link.label()}
					{#if link.href === '/' && waiting > 0}
						<!-- The number is for the eye; screen readers get the sentence. -->
						<span
							aria-hidden="true"
							class="ml-1 inline-block min-w-5 rounded-full bg-blue-600 px-1.5 text-center text-xs font-bold leading-5 text-white"
							>{waiting}</span
						>
						<span class="sr-only">({m.nav_waiting_count({ count: waiting })})</span>
					{/if}
				</a>
			{/each}
		</nav>

		<div class="flex w-full items-center gap-3 sm:ml-auto sm:w-auto">
			<span class="min-w-0 truncate text-sm text-gray-300">
				{m.shell_signed_in_as({ username: session.user?.username ?? '' })}
			</span>
			<LanguageSwitcher />
			<button
				class="btn btn-secondary shrink-0 whitespace-nowrap px-3 py-1.5 text-sm"
				onclick={handleLogout}
				disabled={loggingOut}
			>
				{m.shell_log_out()}
			</button>
		</div>
	</div>
</header>

<main class="mx-auto w-full max-w-5xl px-4 py-8 text-white">
	<!-- A refresh failed because the server couldn't be reached, so the
	     page shows what it loaded last (see the load functions). -->
	{#if data.storiesStale || page.data.stale}
		<p role="status" class="mb-6 rounded-md bg-yellow-950 px-4 py-2 text-sm text-yellow-200">
			{m.refresh_stale()}
		</p>
	{/if}
	{@render children()}
</main>
