<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';

	// The invite link. It lives in (app)/, so a logged-out visitor goes
	// through login or signup first and is sent back here afterwards.
	//
	// Joining happens in onMount, not in a load function: SvelteKit may
	// run load functions early (e.g. when a link is hovered), and joining
	// a story must only happen when the page is really opened.
	let errorCode = $state('');

	onMount(async () => {
		const token = encodeURIComponent(page.params.token ?? '');
		const result = await api<{ storyId: number; alreadyMember: boolean }>(
			`/api/invites/${token}/join`,
			{ method: 'POST' }
		);
		if (!result.ok) {
			errorCode = result.code;
			return;
		}
		// replaceState: the back button shouldn't return to this page.
		await goto(`/stories/${result.data.storyId}`, { replaceState: true });
	});
</script>

<svelte:head>
	<title>{pageTitle(errorCode ? errorMessage(errorCode) : m.join_title())}</title>
</svelte:head>

{#if errorCode}
	<p role="alert" class="text-red-400">{errorMessage(errorCode)}</p>
	<a href="/" class="mt-4 inline-block text-gray-300 underline">{m.story_back()}</a>
{:else}
	<p class="text-gray-300">{m.join_title()}</p>
{/if}
