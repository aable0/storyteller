<script lang="ts">
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import StoryReader from '../../../../components/StoryReader.svelte';

	let { data } = $props();
	const story = $derived(data.story);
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
		<StoryReader {story} />
	</div>
{/if}
