<script lang="ts">
	// A one-line (or short) message about the page, with a coloured edge:
	// - `error`: something failed. Announced at once (role="alert").
	// - `warning`: e.g. "this may be out of date". Announced politely (status).
	// - `success`: an action worked. Announced politely (status).
	// - `info`: quiet context, not announced.
	// Errors about one field go in that field instead (TextField's `error`).
	import type { Snippet } from 'svelte';

	interface Props {
		tone?: 'error' | 'warning' | 'success' | 'info';
		children: Snippet;
		/** E.g. a Retry button or a link, at the end. */
		action?: Snippet;
	}

	let { tone = 'info', children, action }: Props = $props();

	const styles = {
		error: 'border-danger text-danger',
		warning: 'border-warning text-warning',
		success: 'border-accent text-accent',
		info: 'border-field text-muted'
	};
	const roles = { error: 'alert', warning: 'status', success: 'status', info: undefined };
</script>

<div
	role={roles[tone]}
	class="flex flex-wrap items-center gap-x-4 gap-y-2 border-l-2 py-1 pl-3 text-sm {styles[tone]}"
>
	<div class="min-w-0 flex-1">{@render children()}</div>
	{#if action}
		<div class="shrink-0">{@render action()}</div>
	{/if}
</div>
