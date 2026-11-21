<script lang="ts">
	import { session } from '$lib/session.svelte';
</script>

<!-- Placeholder home page. Phase 2 builds the real app shell, Phase 4 the dashboard. -->
<main class="flex flex-col items-center gap-4 p-8 text-white">
	<h1 class="text-4xl">Welcome, {session.user?.username}!</h1>
	<p class="text-gray-300">
		Stories are coming soon. Meanwhile, have a look at the <a href="/tellStory" class="underline"
			>story page mockup</a
		>.
	</p>
</main>
