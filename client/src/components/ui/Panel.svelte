<script lang="ts">
	// A raised surface for something that stands apart from the page,
	// like a form on its own or a menu's content. Use it sparingly: most
	// structure comes from spacing and thin dividers (docs/ui-guide.md).
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	interface Props extends Omit<HTMLAttributes<HTMLElement>, 'class' | 'children'> {
		as?: 'section' | 'div' | 'article';
		children: Snippet;
	}

	let { as = 'section', children, ...rest }: Props = $props();
</script>

<svelte:element this={as} class="rounded-sheet border border-line bg-raised p-5" {...rest}>
	{@render children()}
</svelte:element>
