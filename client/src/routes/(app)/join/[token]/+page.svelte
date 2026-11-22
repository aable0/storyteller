<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api } from '$lib/api';
	import { errorMessage } from '$lib/errors';
	import { m } from '$lib/paraglide/messages';
	import { pageTitle } from '$lib/title';
	import Loading from '../../../../components/ui/Loading.svelte';
	import PageError from '../../../../components/ui/PageError.svelte';

	// The invite link. It lives in (app)/, so a logged-out visitor goes
	// through login or signup first and is sent back here afterwards.
	//
	// Joining happens in an effect, not in a load function: SvelteKit may
	// run load functions early (e.g. when a link is hovered), and joining
	// a story must only happen when the page is really opened. An effect
	// (unlike onMount) also runs again if SvelteKit reuses this page for
	// another invite link (/join/A → /join/B).
	let errorCode = $state('');

	$effect(() => {
		const token = page.params.token ?? '';
		errorCode = '';
		void join(token);
	});

	async function join(token: string) {
		const result = await api<{ storyId: number; alreadyMember: boolean }>(
			`/api/invites/${encodeURIComponent(token)}/join`,
			{ method: 'POST' }
		);
		// Another invite link was opened meanwhile: that one wins.
		if (page.params.token !== token) return;
		if (!result.ok) {
			errorCode = result.code;
			return;
		}
		// replaceState: the back button shouldn't return to this page.
		await goto(`/stories/${result.data.storyId}`, { replaceState: true });
	}
</script>

<svelte:head>
	<title>{pageTitle(errorCode ? errorMessage(errorCode) : m.join_title())}</title>
</svelte:head>

{#if errorCode}
	<PageError
		code={errorCode}
		title={m.join_failed_title()}
		backHref="/"
		backLabel={m.story_back()}
		onretry={() => join(page.params.token ?? '')}
	/>
{:else}
	<div class="py-8">
		<Loading label={m.join_title()} />
	</div>
{/if}
