<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { liveUpdates } from '$lib/liveUpdates.svelte';
	import { m } from '$lib/paraglide/messages';
	import { forgetPush, syncPush } from '$lib/push';
	import { logout, session } from '$lib/session.svelte';
	import { waitingFor } from '$lib/stories';
	import AccountMenu from '../../components/AccountMenu.svelte';
	import Badge from '../../components/ui/Badge.svelte';
	import Button from '../../components/ui/Button.svelte';
	import Notice from '../../components/ui/Notice.svelte';

	let { children, data } = $props();

	// One live-update stream for every logged-in page of this tab. The
	// dashboard and the story page refresh when it says something changed
	// (see autoRefresh); it closes when you log out and leave this group.
	liveUpdates();

	// Push notifications: re-send this device's subscription once per
	// load, so the server has its current language (see $lib/push.ts).
	let pushSynced = false;
	$effect(() => {
		const id = session.user?.id;
		if (id === undefined || pushSynced) return;
		pushSynced = true;
		void syncPush(id);
	});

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
	// active on their sub-pages (e.g. /library/42).
	function isActive(href: string): boolean {
		const path = page.url.pathname;
		return href === '/' ? path === '/' : path === href || path.startsWith(href + '/');
	}

	// "Try again" on the out-of-date notice: the pages also retry by
	// themselves (every 20 s and on returning to the tab).
	let retrying = $state(false);
	async function retry() {
		retrying = true;
		try {
			await invalidateAll();
		} finally {
			retrying = false;
		}
	}

	async function handleLogout() {
		// While still logged in: this device stops notifying the account.
		await forgetPush();
		await logout();
		await goto('/login');
	}
</script>

<!-- The first thing Tab reaches: jumps past the header to the page. -->
<a
	href="#main"
	class="sr-only z-50 rounded-control bg-ink px-4 py-2 text-control font-semibold text-canvas focus:not-sr-only focus:fixed focus:left-4 focus:top-3"
>
	{m.shell_skip_to_content()}
</a>

<!-- One row on every screen. Who you are, the language and Log out live
     in the account menu, so the row fits on a phone in Turkish too. -->
<header class="border-b border-line">
	<div class="mx-auto flex max-w-5xl items-center gap-0.5 px-3 sm:gap-4 sm:px-5">
		<a
			href="/"
			class="mr-auto shrink-0 rounded-control px-1 py-2 font-serif text-lg font-semibold text-ink sm:px-2 sm:text-xl"
		>
			{m.app_name()}
		</a>

		<nav aria-label={m.nav_label()} class="flex items-center">
			{#each links as link (link.href)}
				{@const active = isActive(link.href)}
				<a
					href={link.href}
					aria-current={active ? 'page' : undefined}
					class="flex min-h-11 items-center gap-1.5 whitespace-nowrap rounded-control px-2 text-control font-medium sm:px-3 {active
						? 'text-ink underline decoration-accent decoration-2 underline-offset-[10px]'
						: 'text-muted hover:text-ink'}"
				>
					{link.label()}
					{#if link.href === '/' && waiting > 0}
						<!-- The number is for the eye; screen readers get the sentence. -->
						<Badge tone="accent" aria-hidden="true">{waiting}</Badge>
						<span class="sr-only">({m.nav_waiting_count({ count: waiting })})</span>
					{/if}
				</a>
			{/each}
		</nav>

		<AccountMenu username={session.user?.username ?? ''} onlogout={handleLogout} />
	</div>
</header>

<main id="main" tabindex="-1" class="mx-auto w-full max-w-5xl px-5 py-8 focus:outline-none">
	<!-- A refresh failed because the server couldn't be reached, so the
	     page shows what it loaded last (see the load functions). -->
	{#if data.storiesStale || page.data.stale}
		<div class="mb-6">
			<Notice tone="warning">
				{m.refresh_stale()}
				{#snippet action()}
					<Button variant="ghost" busy={retrying} onclick={retry}>{m.error_page_retry()}</Button>
				{/snippet}
			</Notice>
		</div>
	{/if}
	{@render children()}
</main>
