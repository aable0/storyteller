<script lang="ts">
	// What a list shows when there's nothing in it yet: what will appear
	// here, and (through `action`) how to add the first one.
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		description?: string;
		action?: Snippet;
	}

	let { title, description = '', action }: Props = $props();
</script>

<div class="flex flex-col items-start gap-3 py-10">
	<p class="font-serif text-xl font-semibold text-ink">{title}</p>
	{#if description}
		<p class="max-w-prose text-muted">{description}</p>
	{/if}
	{#if action}
		<div class="mt-2">{@render action()}</div>
	{/if}
</div>
