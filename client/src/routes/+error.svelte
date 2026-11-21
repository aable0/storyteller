<script lang="ts">
	// Shown when a page can't be loaded at all: an unknown address (404),
	// or the server couldn't be reached while checking the login (503,
	// thrown by (app)/+layout.ts with the API error code as the message).
	import { page } from '$app/state';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import LanguageSwitcher from '../components/LanguageSwitcher.svelte';

	// Unknown codes (and SvelteKit's own English messages) fall back to
	// the generic "something went wrong" in errorMessage.
	const message = $derived(
		page.status === 404 ? errorMessage('not_found') : errorMessage(page.error?.message ?? '')
	);
</script>

<svelte:head><title>{pageTitle(message)}</title></svelte:head>

<div class="min-h-screen text-white">
	<header class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
		<a href="/" class="text-lg font-bold">{m.app_name()}</a>
		<LanguageSwitcher />
	</header>

	<main class="mx-auto max-w-xl px-4 py-16 text-center">
		<p role="alert" class="text-lg text-red-300">{message}</p>
		<div class="mt-6 flex flex-wrap justify-center gap-3">
			{#if page.status !== 404}
				<!-- A full reload asks the server again from the start
				     (including who is logged in). -->
				<button class="btn btn-blue" onclick={() => location.reload()}>
					{m.error_page_retry()}
				</button>
			{/if}
			<a href="/" class="btn btn-secondary">{m.error_page_home()}</a>
		</div>
	</main>
</div>
