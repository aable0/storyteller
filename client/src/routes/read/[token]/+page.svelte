<script lang="ts">
	import { page } from '$app/state';
	import { apiUrl } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { loadSession, session } from '$lib/session.svelte';
	import { pageTitle } from '$lib/title';
	import LanguageSwitcher from '../../../components/LanguageSwitcher.svelte';
	import StoryReader from '../../../components/StoryReader.svelte';
	import PageError from '../../../components/ui/PageError.svelte';

	let { data } = $props();

	// Anyone with the link can read this page, logged in or not. A
	// friend who is logged in gets a way back into the app; nobody waits
	// for that check before seeing the story.
	$effect(() => {
		void loadSession(fetch);
	});
</script>

<svelte:head>
	<title>{pageTitle(data.story?.title ?? errorMessage(data.errorCode))}</title>
</svelte:head>

<header class="border-b border-line">
	<div class="mx-auto flex max-w-5xl items-center gap-2 px-3 py-1.5 sm:gap-4 sm:px-5">
		<a
			href="/"
			class="mr-auto shrink-0 rounded-control px-1 py-2 font-serif text-lg font-semibold text-ink sm:px-2 sm:text-xl"
		>
			{m.app_name()}
		</a>
		{#if session.user}
			<a
				href="/"
				class="flex min-h-11 items-center whitespace-nowrap rounded-control px-2 text-control font-medium text-muted hover:text-ink"
			>
				{m.nav_dashboard()}
			</a>
		{/if}
		<div class="w-32 sm:w-36"><LanguageSwitcher /></div>
	</div>
</header>

<main class="mx-auto w-full max-w-5xl px-5 py-6">
	{#if data.story}
		<StoryReader
			story={data.story}
			pdfUrl={apiUrl(`/api/shared/${encodeURIComponent(page.params.token ?? '')}/pdf`)}
		/>
	{:else}
		<PageError code={data.errorCode} backHref="/" backLabel={m.error_page_home()} />
	{/if}

	<p class="mt-10 text-center">
		<a
			href="/"
			class="inline-flex min-h-11 items-center text-ink underline decoration-accent decoration-2 underline-offset-4"
		>
			{m.read_cta()}
		</a>
	</p>
</main>
