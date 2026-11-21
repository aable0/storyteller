<script lang="ts">
	// Shown when a page can't be loaded at all: an unknown address (404),
	// or the server couldn't be reached while checking the login (503,
	// thrown by (app)/+layout.ts with the API error code as the message).
	// It sits outside the app's layout (it may show when we don't know
	// who's logged in), so it has its own one-row header.
	import { page } from '$app/state';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import LanguageSwitcher from '../components/LanguageSwitcher.svelte';
	import Button from '../components/ui/Button.svelte';

	const notFound = $derived(page.status === 404);
	const title = $derived(notFound ? m.error_page_not_found_title() : m.error_page_title());
	// Unknown codes (and SvelteKit's own English messages) fall back to
	// the generic "something went wrong" in errorMessage.
	const message = $derived(
		notFound ? m.error_page_not_found() : errorMessage(page.error?.message ?? '')
	);
</script>

<svelte:head><title>{pageTitle(title)}</title></svelte:head>

<header class="border-b border-line">
	<div class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-3 py-1.5 sm:px-5">
		<a href="/" class="rounded-control px-2 py-2 font-serif text-xl font-semibold text-ink">
			{m.app_name()}
		</a>
		<div class="w-36"><LanguageSwitcher /></div>
	</div>
</header>

<main class="mx-auto max-w-5xl px-5 py-16">
	<h1 class="font-serif text-title font-semibold text-ink">{title}</h1>
	<p role="alert" class="mt-3 max-w-prose text-muted">{message}</p>
	<div class="mt-8 flex flex-wrap gap-3">
		{#if !notFound}
			<!-- A full reload asks the server again from the start
			     (including who is logged in). -->
			<Button variant="primary" onclick={() => location.reload()}>
				{m.error_page_retry()}
			</Button>
		{/if}
		<Button href="/" variant={notFound ? 'primary' : 'secondary'}>
			{m.error_page_home()}
		</Button>
	</div>
</main>
