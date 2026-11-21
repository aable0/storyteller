<script lang="ts">
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import MessageBox from './MessageBox.svelte';
	import SendMessage from './SendMessage.svelte';
</script>

<svelte:head><title>{pageTitle(m.story_mock_title())}</title></svelte:head>

<div class="flex w-full flex-col items-center space-y-4 py-8">
	<h1 class="text-3xl text-white">{m.story_mock_title()}</h1>
	<MessageBox />
	<SendMessage />
</div>
