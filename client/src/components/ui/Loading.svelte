<script lang="ts">
	// "Loading…" with a small spinner, for a part of a page that's still
	// waiting for data. The spinner stands still for people who asked for
	// less motion; the text says the same thing.
	import { m } from '$lib/paraglide/messages';

	interface Props {
		/** Defaults to "Loading…". */
		label?: string;
	}

	let { label }: Props = $props();
</script>

<p role="status" class="flex items-center gap-2 text-sm text-muted">
	<span
		aria-hidden="true"
		class="inline-block h-4 w-4 animate-spin rounded-full border-2 border-field border-t-ink motion-reduce:animate-none"
	></span>
	{label ?? m.ui_loading()}
</p>
