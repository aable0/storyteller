<script lang="ts">
	// A link shown in a read-only box (it selects itself when focused, to
	// copy by hand) with a Copy button. Used for invite and share links.
	// The result is announced: "Copied", or, when the browser won't let
	// us copy, a note to copy it by hand, with the link selected.
	import { m } from '$lib/paraglide/messages';
	import Button from './ui/Button.svelte';
	import TextField from './ui/TextField.svelte';

	interface Props {
		url: string;
		/** The input's id. */
		id: string;
		/** The box's label, for screen readers (the section names it on screen). */
		label: string;
	}

	let { url, id, label }: Props = $props();
	let result = $state<'' | 'copied' | 'failed'>('');
	let timer: ReturnType<typeof setTimeout> | undefined;

	async function copy() {
		clearTimeout(timer);
		try {
			await navigator.clipboard.writeText(url);
			result = 'copied';
			timer = setTimeout(() => (result = ''), 2000);
		} catch {
			// No clipboard access (an old browser, or permission refused).
			result = 'failed';
			const input = document.getElementById(id) as HTMLInputElement | null;
			input?.focus();
			input?.select();
		}
	}
</script>

<div class="space-y-2">
	<TextField
		{id}
		{label}
		labelHidden
		readonly
		value={url}
		onfocus={(event) => event.currentTarget.select()}
	/>
	<div class="flex flex-wrap items-center gap-x-4 gap-y-2">
		<Button onclick={copy}>{m.copy_link_copy()}</Button>
		<!-- Always in the page, so the change is announced. -->
		<p role="status" class="text-sm {result === 'failed' ? 'text-warning' : 'text-accent'}">
			{#if result === 'copied'}
				{m.copy_link_copied()}
			{:else if result === 'failed'}
				{m.copy_link_failed()}
			{/if}
		</p>
	</div>
</div>
