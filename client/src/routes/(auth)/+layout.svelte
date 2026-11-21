<script lang="ts">
	import { page } from '$app/state';
	import { m } from '$lib/paraglide/messages';
	import LanguageSwitcher from '../../components/LanguageSwitcher.svelte';

	let { children } = $props();

	// Someone who opened an invite link while logged out lands here with
	// redirectTo=/join/…: tell them why they need an account.
	const fromInvite = $derived((page.url.searchParams.get('redirectTo') ?? '').startsWith('/join/'));
</script>

<!-- The login and signup pages. The form starts at a fixed height (not
     centred), so it doesn't jump when an error appears below it. -->
<div class="min-h-screen px-5 pb-16">
	<header class="mx-auto flex max-w-sm justify-end pt-4">
		<!-- The language can be changed before logging in, too. -->
		<div class="w-36"><LanguageSwitcher /></div>
	</header>

	<main class="mx-auto max-w-sm pt-[8vh]">
		<p class="font-serif text-4xl font-semibold text-ink">{m.app_name()}</p>
		<p class="mt-2 text-muted">{m.auth_tagline()}</p>
		{#if fromInvite}
			<p class="mt-4 border-l-2 border-accent pl-3 text-sm text-ink">{m.auth_invite_note()}</p>
		{/if}
		<div class="mt-10">
			{@render children()}
		</div>
	</main>
</div>
