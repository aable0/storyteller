<script lang="ts">
	import { page } from '$app/state';
	import { apiUrl } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import LanguageSwitcher from '../../../components/LanguageSwitcher.svelte';
	import StoryReader from '../../../components/StoryReader.svelte';

	let { data } = $props();
</script>

<svelte:head>
	<title>{pageTitle(data.story?.title ?? errorMessage(data.errorCode))}</title>
</svelte:head>

<div class="min-h-screen text-white">
	<header class="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
		<a href="/" class="text-lg font-bold">{m.app_name()}</a>
		<div class="w-36"><LanguageSwitcher /></div>
	</header>

	<main class="mx-auto w-full max-w-5xl px-4 py-6">
		{#if data.story}
			<StoryReader
				story={data.story}
				pdfUrl={apiUrl(`/api/shared/${encodeURIComponent(page.params.token)}/pdf`)}
			/>
		{:else}
			<p role="alert" class="text-red-400">{errorMessage(data.errorCode)}</p>
		{/if}

		<p class="mt-10 text-center text-sm text-gray-400">
			<a href="/" class="underline hover:text-white">{m.read_cta()}</a>
		</p>
	</main>
</div>
