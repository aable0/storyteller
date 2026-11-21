<script lang="ts">
	import LanguageSwitcher from '../../components/LanguageSwitcher.svelte';

	let { children } = $props();
</script>

<!-- The language can be changed before logging in, too. -->
<div class="fixed right-4 top-4">
	<LanguageSwitcher />
</div>

{@render children()}
