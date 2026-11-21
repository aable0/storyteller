<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { api, apiUrl } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import CopyLink from '../../../../components/CopyLink.svelte';
	import StoryReader from '../../../../components/StoryReader.svelte';

	let { data } = $props();
	const story = $derived(data.story);

	// The public read link. It's set once by whoever shares first, then
	// every member sees the same one. It's always read from the loaded
	// story, never kept in local state: SvelteKit reuses this component
	// when going from one library story to another, and a local copy
	// would then show the previous story's link.
	const shareUrl = $derived(story?.shareToken ? `${page.url.origin}/read/${story.shareToken}` : '');
	let sharing = $state(false);
	let shareErrorCode = $state('');

	async function share() {
		if (!story) return;
		sharing = true;
		shareErrorCode = '';
		const result = await api<{ shareToken: string }>(`/api/stories/${story.id}/share`, {
			method: 'POST'
		});
		// Reload the story, which now carries the token.
		if (result.ok) await invalidateAll();
		else shareErrorCode = result.code;
		sharing = false;
	}
</script>

<svelte:head>
	<title>{pageTitle(story?.title ?? errorMessage(data.errorCode))}</title>
</svelte:head>

<a href="/library" class="text-sm text-gray-300 underline hover:text-white">
	← {m.library_back()}
</a>

{#if !story}
	<p role="alert" class="mt-6 text-red-400">{errorMessage(data.errorCode)}</p>
{:else}
	<div class="mt-6">
		<StoryReader {story} pdfUrl={apiUrl(`/api/stories/${story.id}/pdf`)} />
	</div>

	<section class="mx-auto mt-10 max-w-2xl">
		<h2 class="text-lg font-semibold">{m.library_share_title()}</h2>
		{#if shareUrl}
			<p class="mt-1 text-sm text-gray-400">{m.library_share_ready()}</p>
			<CopyLink url={shareUrl} id="share-link" label={m.library_share_link_label()} />
		{:else}
			<p class="mt-1 text-sm text-gray-400">{m.library_share_hint()}</p>
			<button class="btn btn-secondary mt-3 text-sm" onclick={share} disabled={sharing}>
				{m.library_share_create()}
			</button>
		{/if}
		{#if shareErrorCode}
			<p role="alert" class="mt-2 text-sm text-red-400">{errorMessage(shareErrorCode)}</p>
		{/if}
	</section>
{/if}
