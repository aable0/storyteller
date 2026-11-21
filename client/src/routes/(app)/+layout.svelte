<script lang="ts">
	import { goto } from '$app/navigation';
	import { m } from '$lib/paraglide/messages';
	import { logout, session } from '$lib/session.svelte';
	import LanguageSwitcher from '../../components/LanguageSwitcher.svelte';

	let { children } = $props();
	let loggingOut = $state(false);

	async function handleLogout() {
		loggingOut = true;
		await logout();
		loggingOut = false;
		await goto('/login');
	}
</script>

<!-- A minimal header for now; Phase 2 replaces it with the real navigation. -->
<header class="flex items-center justify-between border-b border-gray-800 px-4 py-3 text-white">
	<a href="/" class="text-lg font-bold">{m.app_name()}</a>
	<div class="flex items-center gap-4">
		<span class="text-sm text-gray-300">
			{m.shell_signed_in_as({ username: session.user?.username ?? '' })}
		</span>
		<LanguageSwitcher />
		<button class="btn btn-blue" onclick={handleLogout} disabled={loggingOut}
			>{m.shell_log_out()}</button
		>
	</div>
</header>

{@render children()}
