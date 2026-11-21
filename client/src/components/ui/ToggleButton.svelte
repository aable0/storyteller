<script lang="ts">
	// A button that stays pressed or not (`aria-pressed`), e.g. the ¹²
	// "Show who wrote what" toggle. Usually an icon: `label` is then its
	// name for screen readers and its tooltip.
	import type { Snippet } from 'svelte';

	interface Props {
		/** What it turns on, e.g. "Show who wrote what". */
		label: string;
		/** Whether it's on (bindable). */
		pressed?: boolean;
		children: Snippet;
	}

	let { label, pressed = $bindable(false), children }: Props = $props();
</script>

<button
	type="button"
	aria-pressed={pressed}
	aria-label={label}
	title={label}
	onclick={() => (pressed = !pressed)}
	class="inline-flex min-h-11 min-w-11 items-center justify-center rounded-control border px-2 text-control font-semibold transition-colors motion-reduce:transition-none {pressed
		? 'border-field bg-hover text-ink'
		: 'border-transparent text-muted hover:bg-hover hover:text-ink'}"
>
	{@render children()}
</button>
