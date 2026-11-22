<script lang="ts">
	import { tick } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { page } from '$app/state';
	import { api, apiUrl } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import CopyLink from '../../../../components/CopyLink.svelte';
	import StoryReader from '../../../../components/StoryReader.svelte';
	import Button from '../../../../components/ui/Button.svelte';
	import PageError from '../../../../components/ui/PageError.svelte';

	let { data } = $props();
	const story = $derived(data.story);

	// The public read link. It's set once by whoever shares first, then
	// every member sees the same one. It's always read from the loaded
	// story, never kept in local state: SvelteKit reuses this component
	// when going from one library story to another, and a local copy
	// would then show the previous story's link.
	const shareUrl = $derived(story?.shareToken ? `${page.url.origin}/read/${story.shareToken}` : '');
	let sharing = $state(false);
	// The share panel opens from its button, so the link isn't the first
	// thing above the book.
	let shareOpen = $state(false);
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
		// The button is replaced by the link: focus moves to it.
		if (result.ok) {
			await tick();
			document.getElementById('share-link')?.focus();
		}
	}
</script>

<svelte:head>
	<title>{pageTitle(story?.title ?? errorMessage(data.errorCode))}</title>
</svelte:head>

{#if !story}
	<PageError code={data.errorCode} backHref="/library" backLabel={m.library_back()} />
{:else}
	<StoryReader
		{story}
		pdfUrl={apiUrl(`/api/stories/${story.id}/pdf`)}
		back={{ href: '/library', label: m.library_back() }}
	>
		{#snippet actions()}
			<Button
				aria-expanded={shareOpen}
				aria-controls="share-panel"
				onclick={() => (shareOpen = !shareOpen)}>{m.library_share_title()}</Button
			>
		{/snippet}
		{#snippet panel()}
			<section
				id="share-panel"
				hidden={!shareOpen}
				class="mb-6 space-y-3 rounded-sheet border border-line bg-raised p-5"
				aria-label={m.library_share_title()}
			>
				{#if shareUrl}
					<p class="text-sm text-muted">{m.library_share_ready()}</p>
					<CopyLink url={shareUrl} id="share-link" label={m.library_share_link_label()} />
				{:else}
					<p class="text-sm text-muted">{m.library_share_hint()}</p>
					<Button variant="primary" busy={sharing} onclick={share}>
						{m.library_share_create()}
					</Button>
				{/if}
				{#if shareErrorCode}
					<p role="alert" class="text-sm text-danger">{errorMessage(shareErrorCode)}</p>
				{/if}
			</section>
		{/snippet}
	</StoryReader>
{/if}
