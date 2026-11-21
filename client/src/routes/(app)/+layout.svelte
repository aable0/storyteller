<script lang="ts">
	import { goto } from '$app/navigation';
	import { logout, session } from '$lib/session.svelte';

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
	<a href="/" class="text-lg font-bold">StoryTeller</a>
	<div class="flex items-center gap-4">
		<span class="text-sm text-gray-300">
			Signed in as <strong class="text-white">{session.user?.username}</strong>
		</span>
		<button class="btn btn-blue" onclick={handleLogout} disabled={loggingOut}>Log out</button>
	</div>
</header>

{@render children()}
