<script lang="ts">
	// A small label or count, e.g. the number of stories waiting for you.
	// Filled tones are for things that need you; `neutral` is only a tag.
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	interface Props extends Omit<HTMLAttributes<HTMLSpanElement>, 'class' | 'children'> {
		tone?: 'neutral' | 'accent' | 'warning' | 'danger';
		children: Snippet;
	}

	let { tone = 'neutral', children, ...rest }: Props = $props();

	const tones = {
		neutral: 'border border-line text-muted',
		accent: 'bg-accent text-canvas',
		warning: 'bg-warning text-canvas',
		danger: 'bg-danger text-canvas'
	};
</script>

<span
	class="inline-flex min-w-5 items-center justify-center rounded-full px-1.5 text-meta font-semibold tabular-nums {tones[
		tone
	]}"
	{...rest}
>
	{@render children()}
</span>
